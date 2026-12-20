package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/account"
	accountactor "simplegoactor/server/game/modules/account/actor"
)

// RegisterAccountActorHandlers 注册 Game 节点 AccountActor 全部消息处理器
func RegisterAccountActorHandlers() {
	actorManager := singleton.Get[*actor.ActorManager]()
	accountService := singleton.Get[*account.AccountService]()
	builder := actor.Serve[accountactor.AccountActorID, *accountactor.AccountActorState](actorManager)

	// ==================== 玩家请求 ====================

	// 功能：（Game.SessionActor -> Game.AccountActor）账号登录并执行 MongoDB 原子占位
	actor.ProtoSpawn[*rpcpb.AccountLoginAsk, *rpcpb.AccountLoginAnswer](builder, accountService.HandleAccountLogin)

	// 功能：（Game.SessionActor -> Game.AccountActor）分发路由到 AccountActor 的客户端业务请求（SectorList / PlayerLogin）
	actor.ProtoRequest[*rpcpb.AccountClientMsgAsk, *rpcpb.AccountClientMsgAnswer](builder, accountService.HandleAccountClientMsg)

	// ==================== 非玩家请求 ====================

	// 功能：（Game.AccountService.NotifyAccountLogin / Game.GameRpcImpl.KickAccount -> Game.AccountActor）执行同服或跨服账号互踢
	actor.ProtoRequest[*rpcpb.AccountKickAsk, *rpcpb.AccountKickAnswer](builder, accountService.HandleAccountKick)

	// 功能：（Game.SessionActor.OnClose -> Game.AccountActor）会话断开后登出角色并释放账号占位
	actor.ProtoRequest[*rpcpb.AccountSessionClosedAsk, *rpcpb.AccountSessionClosedAnswer](builder, accountService.HandleAccountSessionClosed)

	// 功能：（Game.AccountService.Stop -> Game.AccountActor）停服先刷盘玩家再释放账号占位
	actor.ProtoRequest[*rpcpb.AccountShutdownAsk, *rpcpb.AccountShutdownAnswer](builder, accountService.HandleAccountShutdown)
}
