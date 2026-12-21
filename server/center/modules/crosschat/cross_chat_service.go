package crosschat

import (
	"encoding/json"

	chatactor "simplegoactor/server/center/modules/crosschat/actor"
	"simplegoactor/server/center/modules/crosschat/manager"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
跨服战区与跨服联盟聊天领域对外唯一服务入口
*/
type CrossChatService struct {
	actorManager     *actor.ActorManager       `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	crossChatManager *manager.CrossChatManager `inject:""` //在 CrossChatActor 内维护跨服聊天记录与全服广播转发
}

/*
功能: Name 返回服务名称
*/
func (crossChatService *CrossChatService) Name() string { return "CrossChatService" }

/*
功能: Init 初始化服务
*/
func (crossChatService *CrossChatService) Init() error { return nil }

/*
功能: Start 启动服务
*/
func (crossChatService *CrossChatService) Start() error { return nil }

/*
功能: Stop 优雅关闭跨服聊天 Actor
*/
func (crossChatService *CrossChatService) Stop() error {
	return actor.FinalizeProtoWith[chatactor.CrossChatActorID](crossChatService.actorManager, &rpcpb.CenterCrossChatShutdownAsk{})
}

/*
功能: HandleCrossChatOp Actor 邮箱回调：处理跨服聊天请求
*/
func (crossChatService *CrossChatService) HandleCrossChatOp(chatActor *chatactor.CrossChatActor, ask *rpcpb.CenterCrossChatOpAsk) (*rpcpb.CenterCrossChatOpAnswer, error) {
	return crossChatService.crossChatManager.HandleCrossChatOp(chatActor, ask)
}

/*
功能: HandleCrossChatShutdown Actor 邮箱回调：优雅关闭跨服聊天 Actor
*/
func (crossChatService *CrossChatService) HandleCrossChatShutdown(chatActor *chatactor.CrossChatActor) (*rpcpb.CenterCrossChatShutdownAnswer, error) {
	return crossChatService.crossChatManager.HandleCrossChatShutdown(chatActor)
}

/*
功能: Send 发送跨服战区或跨服联盟聊天消息
*/
func (crossChatService *CrossChatService) Send(req *rpcpb.CenterCrossChatSendAsk) (*rpcpb.CenterCrossChatSendAnswer, error) {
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
	ans, err := actor.CallProtoWith[*rpcpb.CenterCrossChatOpAnswer](crossChatService.actorManager, chatactor.CrossChatActorID{}, &rpcpb.CenterCrossChatOpAsk{
		OpType:  manager.CrossChatOpSend,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.CenterCrossChatSendAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterCrossChatSendAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayload()}, nil
}

/*
功能: History 查询跨服战区或联盟聊天历史记录
*/
func (crossChatService *CrossChatService) History(req *rpcpb.CenterCrossChatHistoryAsk) (*rpcpb.CenterCrossChatHistoryAnswer, error) {
	payload, _ := json.Marshal(map[string]any{
		"channel":    req.GetChannel(),
		"allianceId": req.GetAllianceId(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.CenterCrossChatOpAnswer](crossChatService.actorManager, chatactor.CrossChatActorID{}, &rpcpb.CenterCrossChatOpAsk{
		OpType:  manager.CrossChatOpHistory,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.CenterCrossChatHistoryAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.CenterCrossChatHistoryAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayload()}, nil
}
