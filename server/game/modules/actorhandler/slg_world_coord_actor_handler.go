package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/slgworld"
	worldactor "simplegoactor/server/game/modules/slgworld/actor"
)

/*
Game 节点全局大地图协调者 SlgWorldCoordActor 消息注册器（实现 di.ActorHandler）
*/
type SlgWorldCoordActorHandler struct {
	actorManager    *actor.ActorManager       `inject:""` //向 Actor 引擎挂载 SlgWorldCoordActor 邮箱消息处理器
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理主城坐标分配、摘城、迁城、虚影状态与宏观巡检
}

/*
功能: RegisterActorHandlers 注册 SlgWorldCoordActor 全部邮箱消息处理器
*/
func (slgWorldCoordActorHandler *SlgWorldCoordActorHandler) RegisterActorHandlers() {
	worldBuilder := actor.ServeWith[worldactor.SlgWorldCoordActorID, *worldactor.SlgWorldCoordActorState](slgWorldCoordActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.PlayerActor -> Game.SlgWorldCoordActor）处理玩家定点迁城或随机迁城并更新全服主城坐标索引。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldRelocateCityAsk, *rpcpb.SlgWorldRelocateCityAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleRelocateWorldCity)

	//功能：（Game.PlayerActor -> Game.SlgWorldCoordActor）分发玩家大地图视口订阅与 AOI 初始快照拉取。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldViewportSubscribeAsk, *rpcpb.SlgWorldViewportSubscribeAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleSubscribeWorldViewport)

	//功能：（Game.PlayerActor -> Game.SlgWorldCoordActor）跨 Region 定位并查询单个大地图静态对象详情。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldObjDetailAsk, *rpcpb.SlgWorldObjDetailAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleQueryWorldObjDetail)

	//功能：（Game.PlayerActor -> Game.SlgWorldCoordActor）全图 36 块 Region 搜索指定类型与等级的最近目标。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldMapSearchAsk, *rpcpb.SlgWorldMapSearchAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleSearchNearestWorldObj)

	//功能：（Game.PlayerActor -> Game.SlgWorldCoordActor）按出征坐标路由并落位部队至对应 SlgRegionActor。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldSpawnTroopAsk, *rpcpb.SlgWorldSpawnTroopAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleSpawnWorldTroop)

	//功能：（Game.PlayerActor -> Game.SlgWorldCoordActor）向所在 Region 转发自由行军改道或战中换目标指令。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldRedirectTroopAsk, *rpcpb.SlgWorldRedirectTroopAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleRedirectWorldTroop)

	//功能：（Game.PlayerActor -> Game.SlgWorldCoordActor）向所在 Region 转发部队行军加速道具效果。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldSpeedupTroopAsk, *rpcpb.SlgWorldSpeedupTroopAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleSpeedupWorldTroop)

	//功能：（Game.PlayerActor -> Game.SlgWorldCoordActor）向所在 Region 转发单支部队中途召回返城指令。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldRecallTroopAsk, *rpcpb.SlgWorldRecallTroopAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleRecallWorldTroop)

	//功能：（Game.PlayerActor -> Game.SlgWorldCoordActor）汇总全服王座、关隘与圣坛等战略奇观占领信息。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldWonderInfoAsk, *rpcpb.SlgWorldWonderInfoAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleQueryWorldWonderInfo)

	//功能：（Game.PlayerActor -> Game.SlgWorldCoordActor）在目标 Region 校验占地并放置联盟领地旗帜或要塞。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldPlaceFlagAsk, *rpcpb.SlgWorldPlaceFlagAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandlePlaceWorldAllianceFlag)

	/***************非玩家请求***************/

	//功能：（Game.PlayerActor 登录/接档 -> Game.SlgWorldCoordActor）协调玩家大地图落城并分配空地坐标。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldEnsureCityAsk, *rpcpb.SlgWorldEnsureCityAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleEnsureWorldCity)

	//功能：（Game.SlgTransferManager -> Game.SlgWorldCoordActor）永久迁服或撤离 KvK 战场时摘除大地图城池索引。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldRemoveCityAsk, *rpcpb.SlgWorldRemoveCityAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleRemoveWorldCity)

	//功能：（Game.SlgTransferManager / GameRpcImpl -> Game.SlgWorldCoordActor）跨服进出 KvK 时设置或解除原服主城虚影保护状态。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldSetShadowAsk, *rpcpb.SlgWorldSetShadowAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleSetWorldCityShadow)

	//功能：（Game.PlayerActor / Game.SlgCityManager -> Game.SlgWorldCoordActor）同步玩家主城等级、战力、联盟与护盾元数据至所在 Region。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldSyncCityMetaAsk, *rpcpb.SlgWorldSyncCityMetaAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleSyncWorldCityMeta)

	//功能：（Game.SlgTransferManager -> Game.SlgWorldCoordActor）汇总统计指定玩家在全图 36 块 Region 中的在外部队总数。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldCountTroopsAsk, *rpcpb.SlgWorldCountTroopsAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleCountPlayerWorldTroops)

	//功能：（Game.SlgTransferManager -> Game.SlgWorldCoordActor）强制召回指定玩家在全图 36 块 Region 中的全部部队。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldRecallAllTroopsAsk, *rpcpb.SlgWorldRecallAllTroopsAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleRecallAllPlayerTroops)

	//功能：（Game.SlgWorldService 定时驱动 -> Game.SlgWorldCoordActor）定时执行大地图宏观巡检并向远景沙盘层玩家推送态势。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldMacroTickAsk, *rpcpb.SlgWorldMacroTickAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleTickWorldMacroMap)

	//功能：（Game.SlgWorldService.Stop -> Game.SlgWorldCoordActor）优雅停服时关闭全局大地图协调者 SlgWorldCoordActor。
	actor.ProtoRequest[*rpcpb.SlgWorldShutdownAsk, *rpcpb.SlgWorldShutdownAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleShutdownWorldCoord)
}
