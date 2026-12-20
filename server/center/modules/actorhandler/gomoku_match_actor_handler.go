package actorhandler

import (
	"simplegoactor/server/center/modules/gomokumatch"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/singleton"
)

// RegisterGomokuMatchActorHandlers 注册 Center 节点 GomokuMatchActor 全部消息处理器
func RegisterGomokuMatchActorHandlers() {
	actorManager := singleton.Get[*actor.ActorManager]()
	matchService := singleton.Get[*gomokumatch.GomokuMatchService]()

	// ==================== 玩家请求 ====================

	// 功能：（CenterRpc -> MatchActor）玩家加入五子棋全局匹配队列
	actor.ProtoRequestSpawn(actorManager, matchService.HandleMatchStart)

	// 功能：（CenterRpc -> MatchActor）玩家主动或断线取消五子棋匹配
	actor.ProtoRequestSpawn(actorManager, matchService.HandleMatchCancel)

	// ==================== 非玩家请求 ====================

	// 功能：（Lifecycle -> MatchActor）优雅停服关闭匹配队列单例 Actor
	actor.ProtoRequest(actorManager, matchService.HandleMatchShutdown)
}
