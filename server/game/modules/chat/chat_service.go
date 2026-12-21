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
	appConfig    *config.AppConfig    `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	actorManager *actor.ActorManager  `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	chatManager  *manager.ChatManager `inject:""` //在 ServerChatActor 内维护本服世界聊天历史与在线广播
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
	return actor.FinalizeProtoWith[chatactor.ServerChatActorID](chatService.actorManager, &rpcpb.ServerChatShutdownAsk{})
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
func (chatService *ChatService) HandleSendWorldChat(chatActor *chatactor.ServerChatActor, ask *rpcpb.ServerChatSendAsk) (*rpcpb.ServerChatSendAnswer, error) {
	return chatService.chatManager.HandleSendWorldChat(chatActor, ask)
}

/*
功能: HandleQueryWorldChatHistory Actor 邮箱回调：查询本服世界聊天历史
*/
func (chatService *ChatService) HandleQueryWorldChatHistory(chatActor *chatactor.ServerChatActor, ask *rpcpb.ServerChatHistoryAsk) (*rpcpb.ServerChatHistoryAnswer, error) {
	return chatService.chatManager.HandleQueryWorldChatHistory(chatActor, ask)
}

/*
功能: HandleShutdownWorldChat 优雅停服时关闭本服世界聊天 ServerChatActor
*/
func (chatService *ChatService) HandleShutdownWorldChat(chatActor *chatactor.ServerChatActor, _ *rpcpb.ServerChatShutdownAsk) (*rpcpb.ServerChatShutdownAnswer, error) {
	return chatService.chatManager.HandleShutdownWorldChat(chatActor)
}

/*
功能: History 拉取聊天历史（世界频道查本服，联盟/跨服频道查 Center）
*/
func (chatService *ChatService) History(channel clientpb.ChatChannel, allianceID int64) *clientpb.ChatHistoryResp {
	if channel == clientpb.ChatChannel_CHAT_CHANNEL_ALLIANCE {
		if allianceID <= 0 {
			return &clientpb.ChatHistoryResp{Code: clientpb.ErrorCode_CHAT_CHANNEL_FORBIDDEN, Channel: channel}
		}
		ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.CrossChatHistory, &rpcpb.CenterCrossChatHistoryAsk{
			Channel:    int32(channel),
			AllianceId: allianceID,
		})
		if err != nil || ans == nil {
			return &clientpb.ChatHistoryResp{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE, Channel: channel}
		}
		var resp clientpb.ChatHistoryResp
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &resp)
		return &resp
	}
	if channel == clientpb.ChatChannel_CHAT_CHANNEL_CROSS {
		ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.CrossChatHistory, &rpcpb.CenterCrossChatHistoryAsk{
			Channel: int32(channel),
		})
		if err != nil || ans == nil {
			return &clientpb.ChatHistoryResp{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE, Channel: channel}
		}
		var resp clientpb.ChatHistoryResp
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &resp)
		return &resp
	}

	ans, err := actor.CallProtoWith[*rpcpb.ServerChatHistoryAnswer](
		chatService.actorManager,
		chatService.actorID(),
		&rpcpb.ServerChatHistoryAsk{},
	)
	if err != nil || ans == nil {
		return &clientpb.ChatHistoryResp{Code: clientpb.ErrorCode_ERROR_CODE_UNKNOWN, Channel: channel}
	}
	var resp clientpb.ChatHistoryResp
	_ = proto.Unmarshal(ans.GetPayloadRaw(), &resp)
	return &resp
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
	if channel == clientpb.ChatChannel_CHAT_CHANNEL_ALLIANCE {
		if allianceID <= 0 {
			return &clientpb.ChatSendResp{Code: clientpb.ErrorCode_CHAT_CHANNEL_FORBIDDEN}
		}
		var memberIDs []int64
		if info, err := rpc.CallAlliance(senderSector, rpcpb.AllianceRpcServiceClient.GetPlayerAlliance, &rpcpb.AllianceRpcGetPlayerAllianceAsk{
			SectorId: senderSector,
			PlayerId: senderID,
		}); err == nil && info != nil {
			memberIDs = info.GetMemberIds()
		}
		ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.CrossChatSend, &rpcpb.CenterCrossChatSendAsk{
			Channel:         int32(channel),
			AllianceId:      allianceID,
			SenderId:        senderID,
			SenderName:      senderName,
			SenderSector:    senderSector,
			AllianceTag:     allianceTag,
			Content:         content,
			TargetMemberIds: memberIDs,
		})
		if err != nil || ans == nil {
			return &clientpb.ChatSendResp{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE}
		}
		if ans.GetErrorCode() != 0 {
			return &clientpb.ChatSendResp{Code: clientpb.ErrorCode(ans.GetErrorCode())}
		}
		var msg clientpb.ChatMessage
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &msg)
		return &clientpb.ChatSendResp{Code: clientpb.ErrorCode_ERROR_CODE_OK, Message: &msg}
	}
	if channel == clientpb.ChatChannel_CHAT_CHANNEL_CROSS {
		ans, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.CrossChatSend, &rpcpb.CenterCrossChatSendAsk{
			Channel:      int32(channel),
			SenderId:     senderID,
			SenderName:   senderName,
			SenderSector: senderSector,
			AllianceTag:  allianceTag,
			Content:      content,
		})
		if err != nil || ans == nil {
			return &clientpb.ChatSendResp{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE}
		}
		if ans.GetErrorCode() != 0 {
			return &clientpb.ChatSendResp{Code: clientpb.ErrorCode(ans.GetErrorCode())}
		}
		var msg clientpb.ChatMessage
		_ = proto.Unmarshal(ans.GetPayloadRaw(), &msg)
		return &clientpb.ChatSendResp{Code: clientpb.ErrorCode_ERROR_CODE_OK, Message: &msg}
	}

	ans, err := actor.CallProtoWith[*rpcpb.ServerChatSendAnswer](
		chatService.actorManager,
		chatService.actorID(),
		&rpcpb.ServerChatSendAsk{
			SenderId:     senderID,
			SenderName:   senderName,
			SenderSector: senderSector,
			AllianceTag:  allianceTag,
			Content:      content,
		},
	)
	if err != nil || ans == nil || !ans.GetOk() {
		return &clientpb.ChatSendResp{Code: clientpb.ErrorCode_CHAT_CONTENT_INVALID}
	}
	var msg clientpb.ChatMessage
	_ = proto.Unmarshal(ans.GetPayloadRaw(), &msg)
	return &clientpb.ChatSendResp{Code: clientpb.ErrorCode_ERROR_CODE_OK, Message: &msg}
}
