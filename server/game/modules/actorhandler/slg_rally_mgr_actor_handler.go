package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/slgrallymgr"
	rallymgractor "simplegoactor/server/game/modules/slgrallymgr/actor"
)

/*
Game 节点联盟集结索引管理 SlgRallyMgrActor 消息注册器（实现 di.ActorHandler）
*/
type SlgRallyMgrActorHandler struct {
	slgRallyMgrService *slgrallymgr.SlgRallyMgrService `inject:""` //在 SlgRallyMgrActor 内串行无锁维护单联盟活跃集结索引
}

/*
功能: RegisterActorHandlers 注册 SlgRallyMgrActor 全部邮箱消息处理器
*/
func (slgRallyMgrActorHandler *SlgRallyMgrActorHandler) RegisterActorHandlers() {
	rallyMgrBuilder := actor.Serve[rallymgractor.SlgRallyMgrActorID, *rallymgractor.SlgRallyMgrActorState]()

	/***************玩家请求***************/

	//功能：（Game.PlayerActor -> Game.SlgRallyMgrActor）查询指定联盟当前登记的全部活跃集结 ID 列表（不拉起空闲 Actor）。
	actor.ProtoRequest[*rpcpb.SlgRallyMgrListAsk, *rpcpb.SlgRallyMgrListAnswer](rallyMgrBuilder, slgRallyMgrActorHandler.slgRallyMgrService.HandleListAllianceRallies)

	/***************非玩家请求***************/

	//功能：（Game.SlgRallyService -> Game.SlgRallyMgrActor）向联盟集结索引登记新创建的活跃集结 ID。
	actor.ProtoRequestSpawn[*rpcpb.SlgRallyMgrRegisterAsk, *rpcpb.SlgRallyMgrRegisterAnswer](rallyMgrBuilder, slgRallyMgrActorHandler.slgRallyMgrService.HandleRegisterRally)

	//功能：（Game.SlgRallyActor / Game.SlgRallyService -> Game.SlgRallyMgrActor）移除已发车、解散或关闭的集结 ID。
	actor.ProtoRequest[*rpcpb.SlgRallyMgrUnregisterAsk, *rpcpb.SlgRallyMgrUnregisterAnswer](rallyMgrBuilder, slgRallyMgrActorHandler.slgRallyMgrService.HandleUnregisterRally)

	//功能：（Game.SlgRallyMgrService.Stop -> Game.SlgRallyMgrActor）优雅停服关闭 SlgRallyMgrActor。
	actor.ProtoRequest[*rpcpb.SlgRallyMgrShutdownAsk, *rpcpb.SlgRallyMgrShutdownAnswer](rallyMgrBuilder, slgRallyMgrActorHandler.slgRallyMgrService.HandleShutdownRallyMgr)
}
