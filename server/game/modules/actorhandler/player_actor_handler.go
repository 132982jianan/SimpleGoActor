package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
Game 节点 PlayerActor 消息注册器（实现 di.ActorHandler）
*/
type PlayerActorHandler struct {
	actorManager  *actor.ActorManager   `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	playerService *player.PlayerService `inject:""` //调度 PlayerActor 回发客户端消息、更新数据与持久化主档
}

/*
功能: RegisterActorHandlers 注册 PlayerActor 全部邮箱消息处理器
*/
func (playerActorHandler *PlayerActorHandler) RegisterActorHandlers() {
	builder := actor.ServeWith[playeractor.PlayerActorID, *playeractor.PlayerActorState](playerActorHandler.actorManager)

	// ==================== 玩家请求 ====================

	// 功能：（AccountActor -> PlayerActor）角色上线读档/建档、大地图落城与快照推送
	actor.ProtoRequestSpawn[*rpcpb.PlayerOnlineAsk, *rpcpb.PlayerOnlineAnswer](builder, playerActorHandler.playerService.HandlePlayerOnline)

	// 功能：（SessionActor -> PlayerActor）分发全部路由到 PlayerActor 的 SLG/背包/联盟/邮件/排行/聊天业务请求
	actor.ProtoRequest[*rpcpb.PlayerClientMsgAsk, *rpcpb.PlayerClientMsgAnswer](builder, playerActorHandler.playerService.HandlePlayerClientMsg)

	// ==================== 非玩家请求 ====================

	// 功能：（AccountActor -> PlayerActor）玩家断线或被踢下线时刷盘并关闭 PlayerActor
	actor.ProtoRequest[*rpcpb.PlayerOfflineAsk, *rpcpb.PlayerOfflineAnswer](builder, playerActorHandler.playerService.HandlePlayerOffline)

	// 功能：（PlayerService 5 分钟定时 -> PlayerActor）检查脏标记持久化 MongoDB
	actor.ProtoRequest[*rpcpb.PlayerSaveTickAsk, *rpcpb.PlayerSaveTickAnswer](
		builder,
		func(a *playeractor.PlayerActor, _ *rpcpb.PlayerSaveTickAsk) (*rpcpb.PlayerSaveTickAnswer, error) {
			return playerActorHandler.playerService.HandlePlayerSaveTick(a)
		},
	)

	// 功能：（PlayerService 1 秒定时 -> PlayerActor）驱动内城建造/研究/训兵/治疗队列完工结算
	actor.ProtoRequest[*rpcpb.PlayerQueueTickAsk, *rpcpb.PlayerQueueTickAnswer](builder, playerActorHandler.playerService.HandlePlayerQueueTick)

	// 功能：（GameRpcImpl / 内部 -> PlayerActor）向玩家会话下行推送原始协议载荷
	actor.ProtoRequest[*rpcpb.PlayerPushRawAsk, *rpcpb.PlayerPushRawAnswer](builder, playerActorHandler.playerService.HandlePlayerPushRaw)

	// 功能：（Alliance -> GameRpcImpl -> PlayerActor）独立联盟服主动推送（帮助减时/科技升级/入盟踢出）
	actor.ProtoRequest[*rpcpb.PlayerAllianceNotifyInternalAsk, *rpcpb.PlayerAllianceNotifyInternalAnswer](builder, playerActorHandler.playerService.HandlePlayerAllianceNotify)

	// 功能：（SlgRegionActor -> PlayerActor）大地图部队归城兵力与采集打野资源入账（严禁逆向同步调用）
	actor.ProtoRequest[*rpcpb.PlayerMarchReturnAsk, *rpcpb.PlayerMarchReturnAnswer](builder, playerActorHandler.playerService.HandlePlayerMarchReturn)

	// 功能：（SlgRegionActor -> PlayerActor）主城遭攻城扣墙血与掠夺仓库保护计算
	actor.ProtoRequest[*rpcpb.PlayerCityAttackedAsk, *rpcpb.PlayerCityAttackedAnswer](builder, playerActorHandler.playerService.HandlePlayerCityAttacked)

	// 功能：（Center -> GameRpcImpl -> PlayerActor）KvK 赛终强制返乡触发
	actor.ProtoRequest[*rpcpb.PlayerForceReturnKvkAsk, *rpcpb.PlayerForceReturnKvkAnswer](builder, playerActorHandler.playerService.HandlePlayerForceReturnKvk)

	// 功能：（Portal GM -> GameRpcImpl -> PlayerActor）GM 实时发放资源/道具/兵力/体力
	actor.ProtoRequest[*rpcpb.PlayerGmGrantInternalAsk, *rpcpb.PlayerGmGrantInternalAnswer](builder, playerActorHandler.playerService.HandlePlayerGmGrant)

	// 功能：（PlayerService.Stop -> PlayerActor）优雅停服强制刷盘并关闭 PlayerActor
	actor.ProtoRequest[*rpcpb.PlayerShutdownAsk, *rpcpb.PlayerShutdownAnswer](
		builder,
		func(a *playeractor.PlayerActor, _ *rpcpb.PlayerShutdownAsk) (*rpcpb.PlayerShutdownAnswer, error) {
			return playerActorHandler.playerService.HandlePlayerShutdown(a)
		},
	)
}
