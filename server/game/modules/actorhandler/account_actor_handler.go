package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/account"
	accountactor "simplegoactor/server/game/modules/account/actor"
)

// AccountActorHandler Game 节点 AccountActor 消息注册器（实现 di.ActorHandler）
type AccountActorHandler struct {
	accountService *account.AccountService `inject:""`
}

// RegisterActorHandlers 注册 AccountActor 全部消息处理器
func (accountActorHandler *AccountActorHandler) RegisterActorHandlers() {
	builder := actor.Serve[accountactor.AccountActorID, *accountactor.AccountActorState]()

	// ==================== 玩家请求 ====================

	// 功能：（Game.SessionActor -> Game.AccountActor）账号登录并执行 MongoDB 原子占位（同服重入时在邮箱内直接触发互踢）
	actor.ProtoRequestSpawnWithFlag[*rpcpb.AccountLoginAsk, *rpcpb.AccountLoginAnswer](builder, accountActorHandler.accountService.HandleAccountLogin)

	// 功能：（Game.SessionActor -> Game.AccountActor）分发路由到 AccountActor 的客户端业务请求（SectorList / PlayerLogin）
	actor.ProtoRequest[*rpcpb.AccountClientMsgAsk, *rpcpb.AccountClientMsgAnswer](builder, accountActorHandler.accountService.HandleAccountClientMsg)

	// ==================== 非玩家请求 ====================

	// 功能：（Game.AccountService.NotifyAccountLogin / Game.GameRpcImpl.KickAccount -> Game.AccountActor）执行同服或跨服账号互踢
	actor.ProtoRequest[*rpcpb.AccountKickAsk, *rpcpb.AccountKickAnswer](builder, accountActorHandler.accountService.HandleAccountKick)

	// 功能：（Game.SessionActor.OnClose -> Game.AccountActor）会话断开后登出角色并释放账号占位
	actor.ProtoRequest[*rpcpb.AccountSessionClosedAsk, *rpcpb.AccountSessionClosedAnswer](builder, accountActorHandler.accountService.HandleAccountSessionClosed)

	// 功能：（Game.AccountService.Stop -> Game.AccountActor）停服先刷盘玩家再释放账号占位
	actor.ProtoRequest[*rpcpb.AccountShutdownAsk, *rpcpb.AccountShutdownAnswer](builder, accountActorHandler.accountService.HandleAccountShutdown)
}
