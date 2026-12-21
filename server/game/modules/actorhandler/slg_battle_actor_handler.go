package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/slgbattle"
	battleactor "simplegoactor/server/game/modules/slgbattle/actor"
)

/*
Game 节点实时团战引擎 SlgBattleActor 消息注册器（实现 di.ActorHandler）
*/
type SlgBattleActorHandler struct {
	actorManager     *actor.ActorManager         `inject:""` //向 Actor 引擎挂载 SlgBattleActor 邮箱消息处理器
	slgBattleService *slgbattle.SlgBattleService `inject:""` //处理实时团战开战、增援入团、拉扯换目标、撤军与 2Hz/1Hz 战斗结算
}

/*
功能: RegisterActorHandlers 注册 SlgBattleActor 全部邮箱消息处理器
*/
func (slgBattleActorHandler *SlgBattleActorHandler) RegisterActorHandlers() {
	battleBuilder := actor.ServeWith[battleactor.SlgBattleActorID, *battleactor.SlgBattleActorState](slgBattleActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.SlgRegionActor / Game.PlayerActor -> Game.SlgBattleActor）串行处理开战、增援入团、撤军、换目标拉扯与 2Hz/1Hz 战局节拍。
	actor.ProtoRequestSpawn[*rpcpb.SlgBattleOpAsk, *rpcpb.SlgBattleOpAnswer](battleBuilder, slgBattleActorHandler.slgBattleService.HandleBattleOp)

	/***************非玩家请求***************/

	//功能：（Game.SlgBattleService.Stop -> Game.SlgBattleActor）优雅停服时强制脱战结算并关闭 SlgBattleActor。
	actor.ProtoRequest[*rpcpb.SlgBattleShutdownAsk, *rpcpb.SlgBattleShutdownAnswer](battleBuilder, slgBattleActorHandler.slgBattleService.HandleBattleShutdown)
}
