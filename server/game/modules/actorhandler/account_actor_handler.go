package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/account"
	accountactor "simplegoactor/server/game/modules/account/actor"
)

/*
Game 节点 AccountActor 消息注册器（实现 di.ActorHandler）
*/
type AccountActorHandler struct {
	actorManager   *actor.ActorManager     `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	accountService *account.AccountService `inject:""` //在 AccountActor 邮箱内串行处理账号登录认证与跨服顶号
}

/*
功能: RegisterActorHandlers 注册 AccountActor 全部邮箱消息处理器
*/
func (accountActorHandler *AccountActorHandler) RegisterActorHandlers() {
	builder := actor.ServeWith[accountactor.AccountActorID, *accountactor.AccountActorState](accountActorHandler.actorManager)

	// ==================== 玩家请求 ====================

	// 功能：（SessionActor -> AccountActor）直连角色登录/创角/切服票据接管与 MongoDB 原子互踢
	actor.ProtoRequestSpawn[*rpcpb.AccountLoginInternalAsk, *rpcpb.AccountLoginInternalAnswer](builder, accountActorHandler.accountService.HandleAccountLogin)

	// ==================== 非玩家请求 ====================

	// 功能：（GameRpcImpl.KickAccount -> AccountActor）执行跨服账号互踢
	actor.ProtoRequest[*rpcpb.AccountKickInternalAsk, *rpcpb.AccountKickInternalAnswer](builder, accountActorHandler.accountService.HandleAccountKick)

	// 功能：（SessionActor.OnClose -> AccountActor）会话断开后安全下线玩家并释放占位
	actor.ProtoRequest[*rpcpb.AccountSessionClosedAsk, *rpcpb.AccountSessionClosedAnswer](builder, accountActorHandler.accountService.HandleSessionClosed)

	// 功能：（AccountService.Stop -> AccountActor）停服刷盘玩家并释放占位
	actor.ProtoRequest[*rpcpb.AccountShutdownAsk, *rpcpb.AccountShutdownAnswer](
		builder,
		func(a *accountactor.AccountActor, _ *rpcpb.AccountShutdownAsk) (*rpcpb.AccountShutdownAnswer, error) {
			return accountActorHandler.accountService.HandleAccountShutdown(a)
		},
	)
}
