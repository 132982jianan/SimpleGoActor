package chat

import (
	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	chatactor "simplegoactor/server/game/modules/chat/actor"
	"simplegoactor/server/game/modules/chat/manager"
)

/*
本服世界聊天与联盟/跨服聊天代理唯一服务入口
*/
type ChatService struct {
	appConfig   *config.AppConfig    `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	chatManager *manager.ChatManager `inject:""` //在 ServerChatActor 内维护本服世界聊天历史与在线广播
}

/*
功能: Name 返回当前生命周期服务名称用于日志与停服追踪
*/
func (chatService *ChatService) Name() string { return "ChatService" }

/*
功能: Init 初始化当前服务的运行期内部数据结构与前置状态
*/
func (chatService *ChatService) Init() error { return nil }

/*
功能: Start 启动当前服务的后台协程、监听端口或定时任务
*/
func (chatService *ChatService) Start() error { return nil }

/*
功能: Stop 优雅停止当前服务并释放网络连接、定时任务与 Actor 资源
*/
func (chatService *ChatService) Stop() error {
	return actor.FinalizeProto[chatactor.ServerChatActorID](&rpcpb.ServerChatShutdownAsk{})
}

/*
功能: actorID 构造当前服务在单服内对应的单例 ActorID 路由键
*/
func (chatService *ChatService) actorID() chatactor.ServerChatActorID {
	return chatactor.ServerChatActorID{ServerID: chatService.appConfig.Node.EffectiveServerID()}
}

/*
功能: HandleSendWorldChat Actor 邮箱回调：发送本服世界聊天消息
*/
func (chatService *ChatService) HandleSendWorldChat(serverChatActor *chatactor.ServerChatActor, serverChatSendAsk *rpcpb.ServerChatSendAsk) (*rpcpb.ServerChatSendAnswer, error) {
	return chatService.chatManager.HandleSendWorldChat(serverChatActor, serverChatSendAsk)
}

/*
功能: HandleQueryWorldChatHistory Actor 邮箱回调：查询本服世界聊天历史
*/
func (chatService *ChatService) HandleQueryWorldChatHistory(serverChatActor *chatactor.ServerChatActor, serverChatHistoryAsk *rpcpb.ServerChatHistoryAsk) (*rpcpb.ServerChatHistoryAnswer, error) {
	return chatService.chatManager.HandleQueryWorldChatHistory(serverChatActor, serverChatHistoryAsk)
}

/*
功能: HandleShutdownWorldChat 优雅停服时关闭本服世界聊天 ServerChatActor
*/
func (chatService *ChatService) HandleShutdownWorldChat(serverChatActor *chatactor.ServerChatActor, _ *rpcpb.ServerChatShutdownAsk) (*rpcpb.ServerChatShutdownAnswer, error) {
	return chatService.chatManager.HandleShutdownWorldChat(serverChatActor)
}

/*
功能: History 拉取聊天历史（世界频道查本服，联盟/跨服频道查 Center）
*/
func (chatService *ChatService) History(channel clientpb.ChatChannel, allianceID int64) *clientpb.ChatHistoryResp {
	// 1. 联盟频道先校验归属，再跨服向 Center 查询联盟聊天历史
	if channel == clientpb.ChatChannel_CHAT_CHANNEL_ALLIANCE {
		if allianceID <= 0 {
			return &clientpb.ChatHistoryResp{Code: clientpb.ErrorCode_CHAT_CHANNEL_FORBIDDEN, Channel: channel}
		}
		centerCrossChatHistoryAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.CrossChatHistory, &rpcpb.CenterCrossChatHistoryAsk{
			Channel:    int32(channel),
			AllianceId: allianceID,
		})
		if err != nil || centerCrossChatHistoryAnswer == nil {
			return &clientpb.ChatHistoryResp{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE, Channel: channel}
		}
		var chatHistoryResp clientpb.ChatHistoryResp
		_ = proto.Unmarshal(centerCrossChatHistoryAnswer.GetPayloadRaw(), &chatHistoryResp)
		return &chatHistoryResp
	}
	// 2. 跨服频道直接向 Center 查询跨服战区聊天历史
	if channel == clientpb.ChatChannel_CHAT_CHANNEL_CROSS {
		centerCrossChatHistoryAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.CrossChatHistory, &rpcpb.CenterCrossChatHistoryAsk{
			Channel: int32(channel),
		})
		if err != nil || centerCrossChatHistoryAnswer == nil {
			return &clientpb.ChatHistoryResp{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE, Channel: channel}
		}
		var chatHistoryResp clientpb.ChatHistoryResp
		_ = proto.Unmarshal(centerCrossChatHistoryAnswer.GetPayloadRaw(), &chatHistoryResp)
		return &chatHistoryResp
	}

	// 3. 世界频道调用本服 ServerChatActor 维护的内存历史记录
	return chatService.CallServerChatActorHistory(channel)
}

/*
功能: CallServerChatActorHistory 同步调用本服 ServerChatActor 查询世界频道聊天历史
*/
func (chatService *ChatService) CallServerChatActorHistory(channel clientpb.ChatChannel) *clientpb.ChatHistoryResp {
	serverChatHistoryAnswer, err := actor.CallProto[*rpcpb.ServerChatHistoryAnswer](
		chatService.actorID(),
		&rpcpb.ServerChatHistoryAsk{},
	)
	if err != nil || serverChatHistoryAnswer == nil {
		return &clientpb.ChatHistoryResp{Code: clientpb.ErrorCode_ERROR_CODE_UNKNOWN, Channel: channel}
	}
	var chatHistoryResp clientpb.ChatHistoryResp
	_ = proto.Unmarshal(serverChatHistoryAnswer.GetPayloadRaw(), &chatHistoryResp)
	return &chatHistoryResp
}

/*
功能: Send 发送聊天消息（世界频道本服广播；联盟频道查成员列表经 Center 跨服广播；跨服战区经 Center 全服广播）
*/
func (chatService *ChatService) Send(
	channel clientpb.ChatChannel,
	senderID int64,
	senderName string,
	senderSector int32,
	allianceID int64,
	allianceTag string,
	content string,
) *clientpb.ChatSendResp {
	// 1. 联盟频道：校验归属、向联盟服拉取成员名单后交由 Center 跨服广播
	if channel == clientpb.ChatChannel_CHAT_CHANNEL_ALLIANCE {
		if allianceID <= 0 {
			return &clientpb.ChatSendResp{Code: clientpb.ErrorCode_CHAT_CHANNEL_FORBIDDEN}
		}
		var memberIDs []int64
		if playerAllianceAnswer, err := rpc.CallAlliance(senderSector, rpcpb.AllianceRpcServiceClient.GetPlayerAlliance, &rpcpb.AllianceRpcGetPlayerAllianceAsk{
			SectorId: senderSector,
			PlayerId: senderID,
		}); err == nil && playerAllianceAnswer != nil {
			memberIDs = playerAllianceAnswer.GetMemberIds()
		}
		centerCrossChatSendAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.CrossChatSend, &rpcpb.CenterCrossChatSendAsk{
			Channel:         int32(channel),
			AllianceId:      allianceID,
			SenderId:        senderID,
			SenderName:      senderName,
			SenderSector:    senderSector,
			AllianceTag:     allianceTag,
			Content:         content,
			TargetMemberIds: memberIDs,
		})
		if err != nil || centerCrossChatSendAnswer == nil {
			return &clientpb.ChatSendResp{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE}
		}
		if centerCrossChatSendAnswer.GetErrorCode() != 0 {
			return &clientpb.ChatSendResp{Code: clientpb.ErrorCode(centerCrossChatSendAnswer.GetErrorCode())}
		}
		var chatMessage clientpb.ChatMessage
		_ = proto.Unmarshal(centerCrossChatSendAnswer.GetPayloadRaw(), &chatMessage)
		return &clientpb.ChatSendResp{Code: clientpb.ErrorCode_ERROR_CODE_OK, Message: &chatMessage}
	}
	// 2. 跨服频道：通过 Center 在全服战区内广播消息
	if channel == clientpb.ChatChannel_CHAT_CHANNEL_CROSS {
		centerCrossChatSendAnswer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.CrossChatSend, &rpcpb.CenterCrossChatSendAsk{
			Channel:      int32(channel),
			SenderId:     senderID,
			SenderName:   senderName,
			SenderSector: senderSector,
			AllianceTag:  allianceTag,
			Content:      content,
		})
		if err != nil || centerCrossChatSendAnswer == nil {
			return &clientpb.ChatSendResp{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE}
		}
		if centerCrossChatSendAnswer.GetErrorCode() != 0 {
			return &clientpb.ChatSendResp{Code: clientpb.ErrorCode(centerCrossChatSendAnswer.GetErrorCode())}
		}
		var chatMessage clientpb.ChatMessage
		_ = proto.Unmarshal(centerCrossChatSendAnswer.GetPayloadRaw(), &chatMessage)
		return &clientpb.ChatSendResp{Code: clientpb.ErrorCode_ERROR_CODE_OK, Message: &chatMessage}
	}

	// 3. 世界频道：调用本服 ServerChatActor 写入历史并在本服在线玩家间广播
	return chatService.CallServerChatActorSend(senderID, senderName, senderSector, allianceTag, content)
}

/*
功能: CallServerChatActorSend 同步调用本服 ServerChatActor 发送世界频道消息并广播在线玩家
*/
func (chatService *ChatService) CallServerChatActorSend(
	senderID int64,
	senderName string,
	senderSector int32,
	allianceTag string,
	content string,
) *clientpb.ChatSendResp {
	serverChatSendAnswer, err := actor.CallProto[*rpcpb.ServerChatSendAnswer](
		chatService.actorID(),
		&rpcpb.ServerChatSendAsk{
			SenderId:     senderID,
			SenderName:   senderName,
			SenderSector: senderSector,
			AllianceTag:  allianceTag,
			Content:      content,
		},
	)
	if err != nil || serverChatSendAnswer == nil || !serverChatSendAnswer.GetOk() {
		return &clientpb.ChatSendResp{Code: clientpb.ErrorCode_CHAT_CONTENT_INVALID}
	}
	var chatMessage clientpb.ChatMessage
	_ = proto.Unmarshal(serverChatSendAnswer.GetPayloadRaw(), &chatMessage)
	return &clientpb.ChatSendResp{Code: clientpb.ErrorCode_ERROR_CODE_OK, Message: &chatMessage}
}
