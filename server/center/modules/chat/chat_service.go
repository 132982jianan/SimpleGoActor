package chat

import (
	"encoding/json"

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
	actorManager *actor.ActorManager  `inject:""` //用于按 ActorID 调度、投递或注册 ChatActor 邮箱消息
	chatManager  *manager.ChatManager `inject:""` //在 ChatActor 内维护跨服聊天历史与全服广播转发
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
	return actor.FinalizeProtoWith[chatactor.ChatActorID](chatService.actorManager, &rpcpb.CenterCrossChatShutdownAsk{})
}

/*
功能: HandleChatOp Actor 邮箱回调：处理跨服聊天发送与历史查询请求
*/
func (chatService *ChatService) HandleChatOp(chatActor *chatactor.ChatActor, ask *rpcpb.CenterCrossChatOpAsk) (*rpcpb.CenterCrossChatOpAnswer, error) {
	return chatService.chatManager.HandleChatOp(chatActor, ask)
}

/*
功能: HandleChatShutdown Actor 邮箱回调：优雅关闭聊天 ChatActor
*/
func (chatService *ChatService) HandleChatShutdown(chatActor *chatactor.ChatActor, _ *rpcpb.CenterCrossChatShutdownAsk) (*rpcpb.CenterCrossChatShutdownAnswer, error) {
	return chatService.chatManager.HandleChatShutdown(chatActor)
}

/*
功能: HandleSend 发送跨服战区或跨服联盟聊天消息
*/
func (chatService *ChatService) HandleSend(req *rpcpb.CenterCrossChatSendAsk) (*rpcpb.CenterCrossChatSendAnswer, error) {
	// 1. 组装聊天消息参数载荷
	payload, _ := json.Marshal(map[string]any{
		"channel":         req.GetChannel(),
		"allianceId":      req.GetAllianceId(),
		"senderId":        req.GetSenderId(),
		"senderName":      req.GetSenderName(),
		"senderSector":    req.GetSenderSector(),
		"allianceTag":     req.GetAllianceTag(),
		"content":         req.GetContent(),
		"targetMemberIds": req.GetTargetMemberIds(),
	})

	// 2. 投递至 ChatActor 邮箱串行写入历史并广播全服
	ans, err := actor.CallProtoWith[*rpcpb.CenterCrossChatOpAnswer](chatService.actorManager, chatactor.ChatActorID{}, &rpcpb.CenterCrossChatOpAsk{
		OpType:  manager.ChatOpSend,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.CenterCrossChatSendAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterCrossChatSendAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayload()}, nil
}

/*
功能: HandleHistory 查询跨服战区或联盟聊天历史记录
*/
func (chatService *ChatService) HandleHistory(req *rpcpb.CenterCrossChatHistoryAsk) (*rpcpb.CenterCrossChatHistoryAnswer, error) {
	// 1. 组装频道查询参数并调用 ChatActor 读取历史缓存
	payload, _ := json.Marshal(map[string]any{
		"channel":    req.GetChannel(),
		"allianceId": req.GetAllianceId(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.CenterCrossChatOpAnswer](chatService.actorManager, chatactor.ChatActorID{}, &rpcpb.CenterCrossChatOpAsk{
		OpType:  manager.ChatOpHistory,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.CenterCrossChatHistoryAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterCrossChatHistoryAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayload()}, nil
}
