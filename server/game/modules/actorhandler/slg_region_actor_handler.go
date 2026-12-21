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

	//功能：（Game.SlgWorldCoordActor -> Game.SlgRegionActor）订阅或退订本块 AOI 桶并返回可见对象与光轨快照。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionSubscribeViewportAsk, *rpcpb.SlgRegionSubscribeViewportAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleSubscribeRegionViewport)

	//功能：（Game.SlgWorldCoordActor -> Game.SlgRegionActor）查询本块内单个静态实体详细信息。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionObjDetailAsk, *rpcpb.SlgRegionObjDetailAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleQueryRegionObjDetail)

	//功能：（Game.SlgWorldCoordActor -> Game.SlgRegionActor）搜索本块内匹配类型与等级的最近实体。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionSearchNearestAsk, *rpcpb.SlgRegionSearchNearestAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleSearchNearestRegionObj)

	//功能：（Game.SlgWorldCoordActor / Game.SlgRallyActor -> Game.SlgRegionActor）在本块生成新出征部队并同步穿格行军光轨。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionSpawnTroopAsk, *rpcpb.SlgRegionSpawnTroopAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleSpawnRegionTroop)

	//功能：（Game.SlgWorldCoordActor -> Game.SlgRegionActor）处理本块内自由行军改道或战中换目标走位指令。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionRedirectTroopAsk, *rpcpb.SlgRegionRedirectTroopAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleRedirectRegionTroop)

	//功能：（Game.SlgWorldCoordActor -> Game.SlgRegionActor）缩短本块内行军部队剩余行军耗时。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionSpeedupTroopAsk, *rpcpb.SlgRegionSpeedupTroopAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleSpeedupRegionTroop)

	//功能：（Game.SlgWorldCoordActor -> Game.SlgRegionActor）召回本块内单支行军、采集或参战部队返城。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionRecallTroopAsk, *rpcpb.SlgRegionRecallTroopAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleRecallRegionTroop)

	//功能：（Game.SlgWorldCoordActor -> Game.SlgRegionActor）校验占地并在本块放置联盟领地旗帜或要塞。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionPlaceFlagAsk, *rpcpb.SlgRegionPlaceFlagAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandlePlaceRegionAllianceFlag)

	/***************非玩家请求***************/

	//功能：（Game.SlgRegionService.Start -> Game.SlgRegionActor）启动恢复单块 100×100 Region 持久实体并补刷资源矿点与野怪。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionInitAsk, *rpcpb.SlgRegionInitAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleInitRegion)

	//功能：（Game.SlgWorldCoordActor -> Game.SlgRegionActor）在目标块内占格建城并广播 AOI。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionPlaceCityAsk, *rpcpb.SlgRegionPlaceCityAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandlePlaceRegionCity)

	//功能：（Game.SlgWorldCoordActor -> Game.SlgRegionActor）从本块摘除指定静态实体并持久化删除。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionRemoveObjAsk, *rpcpb.SlgRegionRemoveObjAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleRemoveRegionObj)

	//功能：（Game.SlgWorldCoordActor -> Game.SlgRegionActor）设置或解除主城跨服免战虚影状态。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionSetShadowAsk, *rpcpb.SlgRegionSetShadowAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleSetRegionCityShadow)

	//功能：（Game.SlgWorldCoordActor -> Game.SlgRegionActor）同步主城等级、战力、联盟标签与护盾燃烧元数据。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionSyncCityMetaAsk, *rpcpb.SlgRegionSyncCityMetaAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleSyncRegionCityMeta)

	//功能：（Game.SlgRegionActor -> Game.SlgRegionActor）接收相邻块异步单向交接的跨界行军部队。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionTroopHandoverAsk, *rpcpb.SlgRegionTroopHandoverAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleHandoverRegionTroop)

	//功能：（Game.SlgRegionActor -> Game.SlgRegionActor）同步或移除穿过本块 AOI 桶的维度二行军光轨。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionLineSyncAsk, *rpcpb.SlgRegionLineSyncAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleSyncRegionMarchLine)

	//功能：（Game.SlgBattleActor -> Game.SlgRegionActor）向战局周边九宫格 AOI 观察者广播 1Hz 战斗帧。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionBroadcastBattleAsk, *rpcpb.SlgRegionBroadcastBattleAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleBroadcastRegionBattleFrame)

	//功能：（Game.SlgBattleActor -> Game.SlgRegionActor）接收战毕结果并结算实体归属、城池燃烧与部队返城。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionBattleFinishedAsk, *rpcpb.SlgRegionBattleFinishedAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleSettleRegionBattleResult)

	//功能：（Game.SlgWorldCoordActor -> Game.SlgRegionActor）汇总本块战略节点、联盟疆域与交火热点信息。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionQueryStrategicsAsk, *rpcpb.SlgRegionQueryStrategicsAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleQueryRegionStrategics)

	//功能：（Game.SlgWorldCoordActor -> Game.SlgRegionActor）统计指定玩家在本块内的在外部队数量。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionCountPlayerTroopsAsk, *rpcpb.SlgRegionCountPlayerTroopsAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleCountRegionPlayerTroops)

	//功能：（Game.SlgWorldCoordActor -> Game.SlgRegionActor）强制召回并瞬归指定玩家在本块内的全部部队。
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionRecallAllOfPlayerAsk, *rpcpb.SlgRegionRecallAllOfPlayerAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleRecallAllRegionPlayerTroops)

	//功能：（Game.SlgRegionService 2Hz 定时器 -> Game.SlgRegionActor）驱动本块全部行军部队移动、采集结算与接战判定。
	actor.ProtoRequest[*rpcpb.SlgRegionTickAsk, *rpcpb.SlgRegionTickAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleTickRegionTroops)

	//功能：（Game.SlgRegionService.Stop -> Game.SlgRegionActor）优雅停服时落盘脏数据并关闭 SlgRegionActor。
	actor.ProtoRequest[*rpcpb.SlgRegionShutdownAsk, *rpcpb.SlgRegionShutdownAnswer](regionBuilder, slgRegionActorHandler.slgRegionService.HandleShutdownRegion)
}
