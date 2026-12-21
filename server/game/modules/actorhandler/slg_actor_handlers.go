package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/chat"
	chatactor "simplegoactor/server/game/modules/chat/actor"
	"simplegoactor/server/game/modules/rank"
	rankactor "simplegoactor/server/game/modules/rank/actor"
	"simplegoactor/server/game/modules/slgbattle"
	battleactor "simplegoactor/server/game/modules/slgbattle/actor"
	"simplegoactor/server/game/modules/slgrally"
	rallyactor "simplegoactor/server/game/modules/slgrally/actor"
	"simplegoactor/server/game/modules/slgregion"
	regionactor "simplegoactor/server/game/modules/slgregion/actor"
	"simplegoactor/server/game/modules/slgworld"
	worldactor "simplegoactor/server/game/modules/slgworld/actor"
)

/*
Game 节点内 SLG 大地图（WorldCoord / 36 Region / Rally / Battle）与本服 Rank/Chat 全部 Actor 注册器
*/
type SlgActorHandlers struct {
	actorManager     *actor.ActorManager         `inject:""` //向 Actor 引擎挂载各类大地图与本服单例 Actor 消息处理器
	slgWorldService  *slgworld.SlgWorldService   `inject:""` //处理 SlgWorldCoordActor 建城、摘城、迁城、视口与宏观 Tick
	slgRegionService *slgregion.SlgRegionService `inject:""` //处理 36 块 SlgRegionActor 初始化、行军移动、AOI 与战毕回写
	slgRallyService  *slgrally.SlgRallyService   `inject:""` //处理 SlgRallyActor 集结创建、加入、倒计时发车与解散退兵
	slgBattleService *slgbattle.SlgBattleService `inject:""` //处理 SlgBattleActor 2Hz 空间追击与 1Hz 技能实时战斗
	rankService      *rank.RankService           `inject:""` //处理 ServerRankActor 本服内存跳表排行更新、查询与刷盘
	chatService      *chat.ChatService           `inject:""` //处理 ServerChatActor 本服世界聊天历史拉取与广播
}

/*
功能: RegisterActorHandlers 统一注册 Game 节点大地图与本服功能模块全部 Actor 协议处理器
*/
func (slgActorHandlers *SlgActorHandlers) RegisterActorHandlers() {
	slgActorHandlers.registerWorldCoordActorHandlers()
	slgActorHandlers.registerRegionActorHandlers()
	slgActorHandlers.registerRallyActorHandlers()
	slgActorHandlers.registerBattleActorHandlers()
	slgActorHandlers.registerRankActorHandlers()
	slgActorHandlers.registerChatActorHandlers()
}

/*
功能: registerWorldCoordActorHandlers 注册全局大地图协调者 SlgWorldCoordActor 的建城、迁城与调度消息
*/
func (slgActorHandlers *SlgActorHandlers) registerWorldCoordActorHandlers() {
	worldBuilder := actor.ServeWith[worldactor.SlgWorldCoordActorID, *worldactor.SlgWorldCoordActorState](slgActorHandlers.actorManager)
	// 功能: 协调落城并分配空地坐标
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldEnsureCityAsk, *rpcpb.SlgWorldEnsureCityAnswer](worldBuilder, slgActorHandlers.slgWorldService.HandleEnsureCity)
	// 功能: 迁服或清除主城时摘除大地图城池索引
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldRemoveCityAsk, *rpcpb.SlgWorldRemoveCityAnswer](worldBuilder, slgActorHandlers.slgWorldService.HandleRemoveCity)
	// 功能: 跨服进出 KvK 时设置或解除主城跨服虚影保护
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldSetShadowAsk, *rpcpb.SlgWorldSetShadowAnswer](worldBuilder, slgActorHandlers.slgWorldService.HandleSetShadow)
	// 功能: 处理玩家定城/随机迁城并更新坐标路由索引
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldRelocateCityAsk, *rpcpb.SlgWorldRelocateCityAnswer](worldBuilder, slgActorHandlers.slgWorldService.HandleRelocateCity)
	// 功能: 同步玩家主城等级、战力、联盟与护盾元数据至所在 Region
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldSyncCityMetaAsk, *rpcpb.SlgWorldSyncCityMetaAnswer](worldBuilder, slgActorHandlers.slgWorldService.HandleSyncCityMeta)
	// 功能: 分发大地图视口订阅、搜索、战略建筑查询与全服部队召回指令
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldDispatchCmdAsk, *rpcpb.SlgWorldDispatchCmdAnswer](worldBuilder, slgActorHandlers.slgWorldService.HandleDispatchCmd)
	// 功能: 定时执行大地图宏观巡检与战略点刷新 Tick
	actor.ProtoRequestSpawn[*rpcpb.SlgWorldMacroTickAsk, *rpcpb.SlgWorldMacroTickAnswer](
		worldBuilder,
		func(slgWorldCoordActor *worldactor.SlgWorldCoordActor, _ *rpcpb.SlgWorldMacroTickAsk) (*rpcpb.SlgWorldMacroTickAnswer, error) {
			return slgActorHandlers.slgWorldService.HandleMacroTick(slgWorldCoordActor)
		},
	)
	// 功能: 优雅停服时关闭 SlgWorldCoordActor
	actor.ProtoRequest[*rpcpb.SlgWorldShutdownAsk, *rpcpb.SlgWorldShutdownAnswer](
		worldBuilder,
		func(slgWorldCoordActor *worldactor.SlgWorldCoordActor, _ *rpcpb.SlgWorldShutdownAsk) (*rpcpb.SlgWorldShutdownAnswer, error) {
			return slgActorHandlers.slgWorldService.HandleWorldShutdown(slgWorldCoordActor)
		},
	)
}

/*
功能: registerRegionActorHandlers 注册 6×6 并行空间分块 SlgRegionActor 的初始化、行军与心跳消息
*/
func (slgActorHandlers *SlgActorHandlers) registerRegionActorHandlers() {
	regionBuilder := actor.ServeWith[regionactor.SlgRegionActorID, *regionactor.SlgRegionActorState](slgActorHandlers.actorManager)
	// 功能: 启动恢复单块 100×100 Region 持久实体并补刷资源矿点与野怪
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionInitAsk, *rpcpb.SlgRegionInitAnswer](regionBuilder, slgActorHandlers.slgRegionService.HandleRegionInit)
	// 功能: 串行处理 Region 内建城、出征、跨块交接、AOI 订阅与战毕回写
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionOpAsk, *rpcpb.SlgRegionOpAnswer](regionBuilder, slgActorHandlers.slgRegionService.HandleRegionOp)
	// 功能: 2Hz 驱动本块全部行军部队移动、采集结算与接战判定
	actor.ProtoRequest[*rpcpb.SlgRegionTickAsk, *rpcpb.SlgRegionTickAnswer](regionBuilder, slgActorHandlers.slgRegionService.HandleRegionTick)
	// 功能: 优雅停服时落盘脏数据并关闭 SlgRegionActor
	actor.ProtoRequest[*rpcpb.SlgRegionShutdownAsk, *rpcpb.SlgRegionShutdownAnswer](
		regionBuilder,
		func(slgRegionActor *regionactor.SlgRegionActor, _ *rpcpb.SlgRegionShutdownAsk) (*rpcpb.SlgRegionShutdownAnswer, error) {
			return slgActorHandlers.slgRegionService.HandleRegionShutdown(slgRegionActor)
		},
	)
}

/*
功能: registerRallyActorHandlers 注册联盟集结独立仲裁者 SlgRallyActor 的操作与停服消息
*/
func (slgActorHandlers *SlgActorHandlers) registerRallyActorHandlers() {
	rallyBuilder := actor.ServeWith[rallyactor.SlgRallyActorID, *rallyactor.SlgRallyActorState](slgActorHandlers.actorManager)
	// 功能: 串行处理集结创建、加入、抵达、踢人解散与到期发车
	actor.ProtoRequestSpawn[*rpcpb.SlgRallyOpAsk, *rpcpb.SlgRallyOpAnswer](rallyBuilder, slgActorHandlers.slgRallyService.HandleRallyOp)
	// 功能: 优雅停服时安全退还集结成员兵力并关闭 SlgRallyActor
	actor.ProtoRequest[*rpcpb.SlgRallyShutdownAsk, *rpcpb.SlgRallyShutdownAnswer](
		rallyBuilder,
		func(slgRallyActor *rallyactor.SlgRallyActor, _ *rpcpb.SlgRallyShutdownAsk) (*rpcpb.SlgRallyShutdownAnswer, error) {
			return slgActorHandlers.slgRallyService.HandleRallyShutdown(slgRallyActor)
		},
	)
}

/*
功能: registerBattleActorHandlers 注册实时团战引擎 SlgBattleActor 的战斗操作与停服消息
*/
func (slgActorHandlers *SlgActorHandlers) registerBattleActorHandlers() {
	battleBuilder := actor.ServeWith[battleactor.SlgBattleActorID, *battleactor.SlgBattleActorState](slgActorHandlers.actorManager)
	// 功能: 串行处理开战、增援入团、撤军、换目标拉扯与 2Hz/1Hz 战局节拍
	actor.ProtoRequestSpawn[*rpcpb.SlgBattleOpAsk, *rpcpb.SlgBattleOpAnswer](battleBuilder, slgActorHandlers.slgBattleService.HandleBattleOp)
	// 功能: 优雅停服时强制脱战结算并关闭 SlgBattleActor
	actor.ProtoRequest[*rpcpb.SlgBattleShutdownAsk, *rpcpb.SlgBattleShutdownAnswer](
		battleBuilder,
		func(slgBattleActor *battleactor.SlgBattleActor, _ *rpcpb.SlgBattleShutdownAsk) (*rpcpb.SlgBattleShutdownAnswer, error) {
			return slgActorHandlers.slgBattleService.HandleBattleShutdown(slgBattleActor)
		},
	)
}

/*
功能: registerRankActorHandlers 注册本服内存跳表排行 ServerRankActor 的操作与停服消息
*/
func (slgActorHandlers *SlgActorHandlers) registerRankActorHandlers() {
	rankBuilder := actor.ServeWith[rankactor.ServerRankActorID, *rankactor.ServerRankActorState](slgActorHandlers.actorManager)
	// 功能: 串行处理本服战力、击杀与联盟战力跳表榜的更新、查询、摘除与刷盘
	actor.ProtoRequestSpawn[*rpcpb.ServerRankOpAsk, *rpcpb.ServerRankOpAnswer](rankBuilder, slgActorHandlers.rankService.HandleServerRankOp)
	// 功能: 优雅停服时持久化本服排行榜快照并关闭 ServerRankActor
	actor.ProtoRequest[*rpcpb.ServerRankShutdownAsk, *rpcpb.ServerRankShutdownAnswer](
		rankBuilder,
		func(serverRankActor *rankactor.ServerRankActor, _ *rpcpb.ServerRankShutdownAsk) (*rpcpb.ServerRankShutdownAnswer, error) {
			return slgActorHandlers.rankService.HandleServerRankShutdown(serverRankActor)
		},
	)
}

/*
功能: registerChatActorHandlers 注册本服世界聊天 ServerChatActor 的操作与停服消息
*/
func (slgActorHandlers *SlgActorHandlers) registerChatActorHandlers() {
	chatBuilder := actor.ServeWith[chatactor.ServerChatActorID, *chatactor.ServerChatActorState](slgActorHandlers.actorManager)
	// 功能: 串行处理本服世界聊天发言、历史记录查询与在线全服广播
	actor.ProtoRequestSpawn[*rpcpb.ServerChatOpAsk, *rpcpb.ServerChatOpAnswer](chatBuilder, slgActorHandlers.chatService.HandleServerChatOp)
	// 功能: 优雅停服时关闭本服世界聊天 ServerChatActor
	actor.ProtoRequest[*rpcpb.ServerChatShutdownAsk, *rpcpb.ServerChatShutdownAnswer](
		chatBuilder,
		func(serverChatActor *chatactor.ServerChatActor, _ *rpcpb.ServerChatShutdownAsk) (*rpcpb.ServerChatShutdownAnswer, error) {
			return slgActorHandlers.chatService.HandleServerChatShutdown(serverChatActor)
		},
	)
}
