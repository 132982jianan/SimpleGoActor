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

	//功能：（Game.SlgRegionActor -> Game.SlgBattleActor）战中切换锁定敌方目标或拉扯风筝走位。
	actor.ProtoRequestSpawn[*rpcpb.SlgBattleRedirectAsk, *rpcpb.SlgBattleRedirectAnswer](battleBuilder, slgBattleActorHandler.slgBattleService.HandleRedirectBattleUnit)

	//功能：（Game.SlgRegionActor -> Game.SlgBattleActor）触发指定参战部队提前脱战撤军并结算追击伤。
	actor.ProtoRequestSpawn[*rpcpb.SlgBattleRetreatAsk, *rpcpb.SlgBattleRetreatAnswer](battleBuilder, slgBattleActorHandler.slgBattleService.HandleRetreatBattleUnit)

	/***************非玩家请求***************/

	//功能：（Game.SlgRegionActor -> Game.SlgBattleActor）创建新战局并触发第 0 拍开战被动技能。
	actor.ProtoRequestSpawn[*rpcpb.SlgBattleCreateAsk, *rpcpb.SlgBattleCreateAnswer](battleBuilder, slgBattleActorHandler.slgBattleService.HandleCreateBattleInstance)

	//功能：（Game.SlgRegionActor -> Game.SlgBattleActor）向进行中的实时战局增援入团新部队。
	actor.ProtoRequestSpawn[*rpcpb.SlgBattleReinforceAsk, *rpcpb.SlgBattleReinforceAnswer](battleBuilder, slgBattleActorHandler.slgBattleService.HandleReinforceBattleUnit)

	//功能：（Game.SlgBattleService 500ms 定时器 -> Game.SlgBattleActor）驱动 2Hz 空间追击移动与逢偶拍 1Hz 权威回合结算。
	actor.ProtoRequestSpawn[*rpcpb.SlgBattleHalfTickAsk, *rpcpb.SlgBattleHalfTickAnswer](battleBuilder, slgBattleActorHandler.slgBattleService.HandleTickBattleHalfStep)

	//功能：（Game.SlgBattleService -> Game.SlgBattleActor）强制中止进行中的战局并安全脱战回写。
	actor.ProtoRequestSpawn[*rpcpb.SlgBattleForceEndStopAsk, *rpcpb.SlgBattleForceEndStopAnswer](battleBuilder, slgBattleActorHandler.slgBattleService.HandleForceEndBattle)

	//功能：（Game.SlgBattleService.Stop -> Game.SlgBattleActor）优雅停服时强制脱战结算并关闭 SlgBattleActor。
	actor.ProtoRequest[*rpcpb.SlgBattleShutdownAsk, *rpcpb.SlgBattleShutdownAnswer](battleBuilder, slgBattleActorHandler.slgBattleService.HandleShutdownBattleInstance)
}
