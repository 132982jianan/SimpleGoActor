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
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldRelocateCityAsk, *rpcpb.SlgWorldRelocateCityAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleRelocateCity)

	//功能：（Game.PlayerActor -> Game.SlgWorldCoordActor）分发大地图视口订阅、实体搜索、奇观状态查询与全服部队召回指令。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldDispatchCmdAsk, *rpcpb.SlgWorldDispatchCmdAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleDispatchCmd)

	/***************非玩家请求***************/

	//功能：（Game.PlayerActor 登录/接档 -> Game.SlgWorldCoordActor）协调玩家大地图落城并分配空地坐标。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldEnsureCityAsk, *rpcpb.SlgWorldEnsureCityAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleEnsureCity)

	//功能：（Game.SlgTransferManager -> Game.SlgWorldCoordActor）永久迁服或撤离 KvK 战场时摘除大地图城池索引。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldRemoveCityAsk, *rpcpb.SlgWorldRemoveCityAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleRemoveCity)

	//功能：（Game.SlgTransferManager / GameRpcImpl -> Game.SlgWorldCoordActor）跨服进出 KvK 时设置或解除原服主城虚影保护状态。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldSetShadowAsk, *rpcpb.SlgWorldSetShadowAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleSetShadow)

	//功能：（Game.PlayerActor / Game.SlgCityManager -> Game.SlgWorldCoordActor）同步玩家主城等级、战力、联盟与护盾元数据至所在 Region。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldSyncCityMetaAsk, *rpcpb.SlgWorldSyncCityMetaAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleSyncCityMeta)

	//功能：（Game.SlgWorldService 定时驱动 -> Game.SlgWorldCoordActor）定时执行大地图宏观巡检与战略点周期刷新。
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldMacroTickAsk, *rpcpb.SlgWorldMacroTickAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleMacroTick)

	//功能：（Game.SlgWorldService.Stop -> Game.SlgWorldCoordActor）优雅停服时关闭全局大地图协调者 SlgWorldCoordActor。
	actor.ProtoRequest[*rpcpb.SlgWorldShutdownAsk, *rpcpb.SlgWorldShutdownAnswer](worldBuilder, slgWorldCoordActorHandler.slgWorldService.HandleWorldShutdown)
}
