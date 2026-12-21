package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/slgregion"
	regionactor "simplegoactor/server/game/modules/slgregion/actor"
)

/*
Game 节点 6×6 大地图空间分块 SlgRegionActor 消息注册器（实现 di.ActorHandler）
*/
type SlgRegionActorHandler struct {
	actorManager     *actor.ActorManager         `inject:""` //向 Actor 引擎挂载 SlgRegionActor 邮箱消息处理器
	slgRegionService *slgregion.SlgRegionService `inject:""` //处理 36 块大地图区域实体维护、2Hz 行军、AOI 推送与跨块交接
}

/*
功能: RegisterActorHandlers 注册 SlgRegionActor 全部邮箱消息处理器
*/
func (slgRegionActorHandler *SlgRegionActorHandler) RegisterActorHandlers() {
	regionBuilder := actor.ServeWith[regionactor.SlgRegionActorID, *regionactor.SlgRegionActorState](slgRegionActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.PlayerActor / Game.SlgWorldCoordActor / Game.SlgRallyActor -> Game.SlgRegionActor）串行处理区域内视口订阅、出征、改道、召回、建旗、跨块交接与战毕回写。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionOpAsk, *rpcpb.SlgRegionOpAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleRegionOp)

	/***************非玩家请求***************/

	//功能：（Game.SlgRegionService.Start -> Game.SlgRegionActor）启动恢复单块 100×100 Region 持久实体并补刷资源矿点与野怪。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionInitAsk, *rpcpb.SlgRegionInitAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleRegionInit)

	//功能：（Game.SlgRegionService 2Hz 定时器 -> Game.SlgRegionActor）驱动本块全部行军部队移动、采集结算与接战判定。
	actor.ProtoRequest[*rpcpb.SlgRegionTickAsk, *rpcpb.SlgRegionTickAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleRegionTick)

	//功能：（Game.SlgRegionService.Stop -> Game.SlgRegionActor）优雅停服时落盘脏数据并关闭 SlgRegionActor。
	actor.ProtoRequest[*rpcpb.SlgRegionShutdownAsk, *rpcpb.SlgRegionShutdownAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleRegionShutdown)
}
