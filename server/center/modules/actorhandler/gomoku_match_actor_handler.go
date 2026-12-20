package actorhandler

import (
	"simplegoactor/server/center/modules/gomokumatch"
	matchactor "simplegoactor/server/center/modules/gomokumatch/actor"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

// GomokuMatchActorHandler Center 节点 GomokuMatchActor 消息注册器（实现 di.ActorHandler）
type GomokuMatchActorHandler struct {
	matchService *gomokumatch.GomokuMatchService `inject:""`
}

// RegisterActorHandlers 注册 GomokuMatchActor 全部消息处理器
func (gomokuMatchActorHandler *GomokuMatchActorHandler) RegisterActorHandlers() {
	builder := actor.Serve[matchactor.GomokuMatchActorID, *matchactor.GomokuMatchActorState]()

	// ==================== 玩家请求 ====================

	// 功能：（Center.CenterRpcImpl.GomokuMatchStart -> Center.GomokuMatchActor）玩家加入五子棋全局匹配队列
	actor.ProtoRequestSpawn[*rpcpb.CenterGomokuMatchStartAsk, *rpcpb.CenterGomokuMatchStartAnswer](builder, gomokuMatchActorHandler.matchService.HandleMatchStart)

	// 功能：（Center.CenterRpcImpl.GomokuMatchCancel -> Center.GomokuMatchActor）玩家主动或断线取消五子棋匹配
	actor.ProtoRequestSpawn[*rpcpb.CenterGomokuMatchCancelAsk, *rpcpb.CenterGomokuMatchCancelAnswer](builder, gomokuMatchActorHandler.matchService.HandleMatchCancel)

	// ==================== 非玩家请求 ====================

	// 功能：（Center.GomokuMatchService.Stop -> Center.GomokuMatchActor）优雅停服关闭匹配队列单例 Actor
	actor.ProtoRequest[*rpcpb.CenterActorShutdownAsk, *rpcpb.CenterActorShutdownAnswer](builder, gomokuMatchActorHandler.matchService.HandleMatchShutdown)
}
