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
	playerBuilder := actor.ServeWith[playeractor.PlayerActorID, *playeractor.PlayerActorState](playerActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.AccountActor -> Game.PlayerActor）角色上线读档/建档、大地图落城与登录快照推送。
	actor.ProtoRequestSpawn[*rpcpb.PlayerOnlineAsk, *rpcpb.PlayerOnlineAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerOnline)

	//功能：（Game.SessionActor -> Game.PlayerActor）分发全部路由到 PlayerActor 的 SLG/背包/联盟/邮件/排行/聊天客户端业务请求。
	actor.ProtoRequest[*rpcpb.PlayerClientMsgAsk, *rpcpb.PlayerClientMsgAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerClientMsg)

	/***************非玩家请求***************/

	//功能：（Game.AccountActor -> Game.PlayerActor）玩家断线或被踢下线时刷盘并关闭 PlayerActor。
	actor.ProtoRequest[*rpcpb.PlayerOfflineAsk, *rpcpb.PlayerOfflineAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerOffline)

	//功能：（Game.PlayerService 5 分钟定时 -> Game.PlayerActor）检查脏标记持久化玩家档案至 MongoDB。
	actor.ProtoRequest[*rpcpb.PlayerSaveTickAsk, *rpcpb.PlayerSaveTickAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerSaveTick)

	//功能：（Game.PlayerService 1 秒定时 -> Game.PlayerActor）驱动内城建造、科研、训兵与治疗队列完工结算。
	actor.ProtoRequest[*rpcpb.PlayerQueueTickAsk, *rpcpb.PlayerQueueTickAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerQueueTick)

	//功能：（Game.GameRpcImpl / 内部模块 -> Game.PlayerActor）向玩家在线会话下行推送原始协议载荷。
	actor.ProtoRequest[*rpcpb.PlayerPushRawAsk, *rpcpb.PlayerPushRawAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerPushRaw)

	//功能：（Alliance -> Game.GameRpcImpl -> Game.PlayerActor）接收独立联盟服主动推送（帮助减时、科技升级、入盟踢出）。
	actor.ProtoRequest[*rpcpb.PlayerAllianceNotifyInternalAsk, *rpcpb.PlayerAllianceNotifyInternalAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerAllianceNotify)

	//功能：（Game.SlgMapActor -> Game.PlayerActor）大地图部队归城兵力与采集打野资源入账（单向异步回写）。
	actor.ProtoRequest[*rpcpb.PlayerMarchReturnAsk, *rpcpb.PlayerMarchReturnAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerMarchReturn)

	//功能：（Game.SlgMapActor -> Game.PlayerActor）主城遭攻城扣减城墙耐久与仓库保护掠夺计算。
	actor.ProtoRequest[*rpcpb.PlayerCityAttackedAsk, *rpcpb.PlayerCityAttackedAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerCityAttacked)

	//功能：（Game.SlgMapActor -> Game.PlayerActor）城防归零被攻破打飞后同步新坐标、重置满城防并投递系统邮件。
	actor.ProtoRequest[*rpcpb.PlayerCityForcedRelocateAsk, *rpcpb.PlayerCityForcedRelocateAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerCityForcedRelocate)

	//功能：（Center -> Game.GameRpcImpl -> Game.PlayerActor）KvK 赛终触发在线玩家强制返乡。
	actor.ProtoRequest[*rpcpb.PlayerForceReturnKvkAsk, *rpcpb.PlayerForceReturnKvkAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerForceReturnKvk)

	//功能：（Portal.GmManager -> Game.GameRpcImpl -> Game.PlayerActor）GM 实时发放资源、道具、兵力与体力。
	actor.ProtoRequest[*rpcpb.PlayerGmGrantInternalAsk, *rpcpb.PlayerGmGrantInternalAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerGmGrant)

	//功能：（Game.PlayerService.Stop -> Game.PlayerActor）优雅停服强制刷盘并关闭 PlayerActor。
	actor.ProtoRequest[*rpcpb.PlayerShutdownAsk, *rpcpb.PlayerShutdownAnswer](playerBuilder, playerActorHandler.playerService.HandlePlayerShutdown)
}
