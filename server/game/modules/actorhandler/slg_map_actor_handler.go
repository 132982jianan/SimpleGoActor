package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/slgworld"
	mapactor "simplegoactor/server/game/modules/slgworld/actor"
)

/*
Game 节点单服大地图唯一权威 SlgMapActor 消息注册器（实现 di.ActorHandler）
*/
type SlgMapActorHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //调度单张 600×600 大地图实体、主城、2Hz 行军与 30×30 内存九宫格 AOI
}

/*
功能: RegisterActorHandlers 注册 SlgMapActor 全部邮箱消息处理器
*/
func (slgMapActorHandler *SlgMapActorHandler) RegisterActorHandlers() {
	mapBuilder := actor.Serve[mapactor.SlgMapActorID, *mapactor.SlgMapActorState]()

	/***************玩家请求***************/

	//功能：（Game.PlayerActor -> Game.SlgMapActor）更新玩家视口 30×30 AOI 订阅并推送可见实体、部队与行军光轨快照。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapViewportSubscribeAsk, *rpcpb.SlgMapViewportSubscribeAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleSubscribeMapViewport)

	//功能：（Game.PlayerActor -> Game.SlgMapActor）O(1) 查询全图任意静态实体实时详情与采集进度。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapObjDetailAsk, *rpcpb.SlgMapObjDetailAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleQueryMapObjDetail)

	//功能：（Game.PlayerActor -> Game.SlgMapActor）全图搜索指定类型与等级的最近野外目标。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapSearchNearestAsk, *rpcpb.SlgMapSearchNearestAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleSearchNearestMapObj)

	//功能：（Game.PlayerActor -> Game.SlgMapActor）执行随机、定点或新手主城迁城并原子刷新大地图占位。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapRelocateCityAsk, *rpcpb.SlgMapRelocateCityAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleRelocateMapCity)

	//功能：（Game.PlayerActor / Game.SlgRallyActor -> Game.SlgMapActor）在大地图落位新出征部队并光栅化同步行军光轨。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapSpawnTroopAsk, *rpcpb.SlgMapSpawnTroopAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleSpawnMapTroop)

	//功能：（Game.PlayerActor -> Game.SlgMapActor）处理自由行军改道或战中切换目标/走位指令。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapRedirectTroopAsk, *rpcpb.SlgMapRedirectTroopAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleRedirectMapTroop)

	//功能：（Game.PlayerActor -> Game.SlgMapActor）缩短行军部队剩余行程耗时。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapSpeedupTroopAsk, *rpcpb.SlgMapSpeedupTroopAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleSpeedupMapTroop)

	//功能：（Game.PlayerActor / Game.SlgRallyActor -> Game.SlgMapActor）召回单支行军、采集、扎营或参战部队返城。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapRecallTroopAsk, *rpcpb.SlgMapRecallTroopAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleRecallMapTroop)

	//功能：（Game.SlgRallyActor -> Game.SlgMapActor）集结房间确认驰援成员抵达汇合后，从大地图摘除已入城的集结援军部队。
	actor.ProtoRequest[*rpcpb.SlgMapConsumeRallyTroopAsk, *rpcpb.SlgMapConsumeRallyTroopAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleConsumeMapRallyTroop)

	//功能：（Game.PlayerActor -> Game.SlgMapActor）汇总全服王座、关隘与圣坛占领归属信息。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapWonderInfoAsk, *rpcpb.SlgMapWonderInfoAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleQueryMapWonderInfo)

	//功能：（Game.PlayerActor -> Game.SlgMapActor）校验占地并在大地图放置联盟领地旗帜或要塞。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapPlaceFlagAsk, *rpcpb.SlgMapPlaceFlagAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandlePlaceMapAllianceFlag)

	/***************非玩家请求***************/

	//功能：（Game.SlgWorldService.Start -> Game.SlgMapActor）启动恢复全图持久实体与部队并按生态区补刷野外配额。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapInitAsk, *rpcpb.SlgMapInitAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleInitMap)

	//功能：（Game.PlayerActor / Game.SlgTransfer -> Game.SlgMapActor）幂等确保玩家拥有唯一主城（防孤儿与双城）。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapEnsureCityAsk, *rpcpb.SlgMapEnsureCityAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleEnsureMapCity)

	//功能：（Game.SlgTransfer -> Game.SlgMapActor）迁服或返乡时校验无外出行军并摘除主城。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapRemoveCityAsk, *rpcpb.SlgMapRemoveCityAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleRemoveMapCity)

	//功能：（Game.SlgTransfer / GameRpcImpl -> Game.SlgMapActor）设置或解除主城跨服免战虚影状态。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapSetShadowAsk, *rpcpb.SlgMapSetShadowAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleSetMapCityShadow)

	//功能：（Game.PlayerActor -> Game.SlgMapActor）同步主城等级、战力、联盟标签、护盾与城墙燃烧状态。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapSyncCityMetaAsk, *rpcpb.SlgMapSyncCityMetaAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleSyncMapCityMeta)

	//功能：（Game.SlgTransfer -> Game.SlgMapActor）统计指定玩家当前全图在外部队总数。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapCountPlayerTroopsAsk, *rpcpb.SlgMapCountPlayerTroopsAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleCountMapPlayerTroops)

	//功能：（Game.SlgTransfer -> Game.SlgMapActor）强制瞬归指定玩家全图全部在外部队。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapRecallAllOfPlayerAsk, *rpcpb.SlgMapRecallAllOfPlayerAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleRecallAllMapPlayerTroops)

	//功能：（Game.SlgBattleActor -> Game.SlgMapActor）向战场周边九宫格 AOI 观察者广播 1Hz 战斗帧。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapBroadcastBattleAsk, *rpcpb.SlgMapBroadcastBattleAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleBroadcastMapBattleFrame)

	//功能：（Game.SlgBattleActor -> Game.SlgMapActor）结算战毕结果、城防归零强制打飞及部队返城。
	actor.ProtoRequestSpawn[*rpcpb.SlgMapBattleFinishedAsk, *rpcpb.SlgMapBattleFinishedAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleSettleMapBattleResult)

	//功能：（Game.SlgWorldService 2Hz 定时器 -> Game.SlgMapActor）驱动全图行军推进、采集结算、时间片补刷与 30s 脏盘落库。
	actor.ProtoRequest[*rpcpb.SlgMapTickAsk, *rpcpb.SlgMapTickAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleTickMapTroops)

	//功能：（Game.SlgWorldService 3 秒定时器 -> Game.SlgMapActor）定时向 LOD3 观察者刷新全服战略宏观沙盘。
	actor.ProtoRequest[*rpcpb.SlgMapMacroTickAsk, *rpcpb.SlgMapMacroTickAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleTickMapMacro)

	//功能：（Game.SlgWorldService.Stop -> Game.SlgMapActor）优雅停服时全量刷盘并关闭 SlgMapActor。
	actor.ProtoRequest[*rpcpb.SlgMapShutdownAsk, *rpcpb.SlgMapShutdownAnswer](mapBuilder, slgMapActorHandler.slgWorldService.HandleShutdownMap)
}
