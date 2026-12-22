package chat

import (
	chatactor "simplegoactor/server/center/modules/chat/actor"
	"simplegoactor/server/center/modules/chat/manager"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
Center 节点聊天领域对外唯一服务入口（处理跨服战区与跨服联盟聊天）
*/
type ChatService struct {
	chatManager *manager.ChatManager `inject:""` //在 ChatActor 内维护跨服聊天历史与全服广播转发
}

/*
功能: Name 返回服务名称
*/
func (chatService *ChatService) Name() string { return "CenterChatService" }

/*
功能: Init 初始化服务
*/
func (chatService *ChatService) Init() error { return nil }

/*
功能: Start 启动服务
*/
func (chatService *ChatService) Start() error { return nil }

/*
功能: Stop 优雅关闭聊天 ChatActor
*/
func (chatService *ChatService) Stop() error {
	return actor.FinalizeProto[chatactor.ChatActorID](&rpcpb.CenterCrossChatShutdownAsk{})
}

/*
功能: HandleBroadcastCrossChat Actor 邮箱回调：发送跨服战区或跨服联盟聊天消息
*/
func (chatService *ChatService) HandleBroadcastCrossChat(chatActor *chatactor.ChatActor, ask *rpcpb.ChatActorSendAsk) (*rpcpb.ChatActorSendAnswer, error) {
	return chatService.chatManager.HandleBroadcastCrossChat(chatActor, ask)
}

/*
功能: HandleQueryCrossChatHistory Actor 邮箱回调：查询跨服战区或跨服联盟聊天历史
*/
func (chatService *ChatService) HandleQueryCrossChatHistory(chatActor *chatactor.ChatActor, ask *rpcpb.ChatActorHistoryAsk) (*rpcpb.ChatActorHistoryAnswer, error) {
	return chatService.chatManager.HandleQueryCrossChatHistory(chatActor, ask)
}

/*
功能: HandleShutdownCrossChat Actor 邮箱回调：优雅关闭聊天 ChatActor
*/
func (chatService *ChatService) HandleShutdownCrossChat(chatActor *chatactor.ChatActor, _ *rpcpb.CenterCrossChatShutdownAsk) (*rpcpb.CenterCrossChatShutdownAnswer, error) {
	return chatService.chatManager.HandleShutdownCrossChat(chatActor)
}

/*
功能: HandleSend 发送跨服战区或跨服联盟聊天消息
*/
func (chatService *ChatService) HandleSend(req *rpcpb.CenterCrossChatSendAsk) (*rpcpb.CenterCrossChatSendAnswer, error) {
	// 1. 将跨服战区或跨服联盟聊天请求投递至 ChatActor 串行处理
	ans, err := actor.CallProto[*rpcpb.ChatActorSendAnswer](
		chatactor.ChatActorID{},
		&rpcpb.ChatActorSendAsk{
			Channel:         req.GetChannel(),
			AllianceId:      req.GetAllianceId(),
			SenderId:        req.GetSenderId(),
			SenderName:      req.GetSenderName(),
			SenderSector:    req.GetSenderSector(),
			AllianceTag:     req.GetAllianceTag(),
			Content:         req.GetContent(),
			TargetMemberIds: req.GetTargetMemberIds(),
		},
	)

	// 2. 校验处理结果并返回客户端响应载荷
	if err != nil || ans == nil {
		return &rpcpb.CenterCrossChatSendAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterCrossChatSendAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayloadRaw()}, nil
}

/*
功能: HandleHistory 查询跨服战区或联盟聊天历史记录
*/
func (chatService *ChatService) HandleHistory(req *rpcpb.CenterCrossChatHistoryAsk) (*rpcpb.CenterCrossChatHistoryAnswer, error) {
	ans, err := actor.CallProto[*rpcpb.ChatActorHistoryAnswer](
		chatactor.ChatActorID{},
		&rpcpb.ChatActorHistoryAsk{
			Channel:    req.GetChannel(),
			AllianceId: req.GetAllianceId(),
		},
	)
	if err != nil || ans == nil {
		return &rpcpb.CenterCrossChatHistoryAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterCrossChatHistoryAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayloadRaw()}, nil
}
