package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/account"
)

// RegisterAccountActorHandlers 注册 Game 节点 AccountActor 全部消息处理器
func RegisterAccountActorHandlers() {
	actorManager := singleton.Get[*actor.ActorManager]()
	accountService := singleton.Get[*account.AccountService]()

	// ==================== 玩家请求 ====================

	// 功能：（SessionActor -> AccountActor）账号登录并执行 MongoDB 原子占位
	actor.ProtoSpawn(actorManager, accountService.HandleAccountLogin)

	// 功能：（SessionActor -> AccountActor）分发路由到 AccountActor 的客户端业务请求（SectorList / PlayerLogin）
	actor.ProtoRequest(actorManager, accountService.HandleAccountClientMsg)

	// ==================== 非玩家请求 ====================

	// 功能：（AccountService / GameRpc -> AccountActor）执行同服或跨服账号互踢
	actor.ProtoRequest(actorManager, accountService.HandleAccountKick)

	// 功能：（SessionActor -> AccountActor）会话断开后登出角色并释放账号占位
	actor.ProtoRequest(actorManager, accountService.HandleAccountSessionClosed)

	// 功能：（Lifecycle -> AccountActor）停服先刷盘玩家再释放账号占位
	actor.ProtoRequest(actorManager, accountService.HandleAccountShutdown)
}
