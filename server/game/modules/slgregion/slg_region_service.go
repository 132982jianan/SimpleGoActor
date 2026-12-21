package slgregion

import (
	"encoding/json"
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	battlemgr "simplegoactor/server/game/modules/slgbattle/manager"
	rallymgr "simplegoactor/server/game/modules/slgrally/manager"
	regionactor "simplegoactor/server/game/modules/slgregion/actor"
	"simplegoactor/server/game/modules/slgregion/manager"
	worldmodel "simplegoactor/server/game/modules/slgworld/model"
)

/*
36 块并行大地图空间分块领域对外唯一服务入口，同时实现 battlemgr.BattleRegionCallback 与 rallymgr.RallyLaunchCallback 接口
*/
type SlgRegionService struct {
	appConfig        *config.AppConfig         `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	actorManager     *actor.ActorManager       `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	idService        *id.IDService             `inject:""` //生成全局唯一的玩家、联盟、邮件、部队、战局等雪花 ID
	slgRegionManager *manager.SlgRegionManager `inject:""` //在 SlgRegionActor 内管理地块实体、双维度 AOI 与 14 种行军

	stopCh chan struct{} //通知后台常驻协程优雅退出的关闭信号通道
}

/*
功能: Name 返回当前生命周期服务名称用于日志与停服追踪
*/
func (slgRegionService *SlgRegionService) Name() string { return "SlgRegionService" }

/*
功能: Order 返回当前服务在 Lifecycle 中的启动优先级顺序
*/
func (slgRegionService *SlgRegionService) Order() int { return di.OrderSlgRegion }

/*
功能: Init 初始化当前服务的运行期内部数据结构与前置状态
*/
func (slgRegionService *SlgRegionService) Init() error {
	slgRegionService.stopCh = make(chan struct{})
	return nil
}

/*
功能: serverID 获取当前游戏服生效业务服号（常规服 1~5，KvK 战场服 1001）
*/
func (slgRegionService *SlgRegionService) serverID() int32 {
	return slgRegionService.appConfig.Node.EffectiveServerID()
}

/*
功能: Start 并行拉起 6×6 = 36 个 SlgRegionActor（从本服库恢复或补刷生态带实体），并启动 2Hz 行军与 30s 脏盘定时器
*/
func (slgRegionService *SlgRegionService) Start() error {
	serverID := slgRegionService.serverID()
	for rx := int32(0); rx < worldmodel.DefaultRegionGrid; rx++ {
		for ry := int32(0); ry < worldmodel.DefaultRegionGrid; ry++ {
			_, _ = actor.CallProtoWith[*rpcpb.SlgRegionInitAnswer](
				slgRegionService.actorManager,
				regionactor.SlgRegionActorID{ServerID: serverID, RX: rx, RY: ry},
				&rpcpb.SlgRegionInitAsk{Rx: rx, Ry: ry},
			)
		}
	}
	slog.Info("initialized 36 parallel SLG RegionActors", "serverId", serverID, "mode", slgRegionService.appConfig.Node.ServerMode)

	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		tickCount := 0
		for {
			select {
			case <-slgRegionService.stopCh:
				return
			case <-ticker.C:
				tickCount++
				flushDB := tickCount%60 == 0
				actor.BroadcastProtoWith[regionactor.SlgRegionActorID](slgRegionService.actorManager, &rpcpb.SlgRegionTickAsk{
					NowMs:   clock.NowMillis(),
					FlushDb: flushDB,
				})
			}
		}
	}()
	return nil
}

/*
功能: Stop 停服时全量刷盘并优雅关闭全部 36 个 RegionActor
*/
func (slgRegionService *SlgRegionService) Stop() error {
	if slgRegionService.stopCh != nil {
		select {
		case <-slgRegionService.stopCh:
		default:
			close(slgRegionService.stopCh)
		}
	}
	return actor.FinalizeProtoWith[regionactor.SlgRegionActorID](slgRegionService.actorManager, &rpcpb.SlgRegionShutdownAsk{})
}

/*
功能: PostBroadcastBattleFrame 实现 battlemgr.BattleRegionCallback：异步将 1Hz 战斗帧广播至 Region 观察者
*/
func (slgRegionService *SlgRegionService) PostBroadcastBattleFrame(rx, ry int32, frame *clientpb.SlgBattleFramePush) {
	frameRaw, _ := proto.Marshal(frame)
	_ = slgRegionService.actorManager.PostProto(
		regionactor.SlgRegionActorID{ServerID: slgRegionService.serverID(), RX: rx, RY: ry},
		&rpcpb.SlgRegionBroadcastBattleAsk{FrameRaw: frameRaw},
	)
}

/*
功能: PostBattleFinished 实现 battlemgr.BattleRegionCallback：异步将战毕结果回写至 Region
*/
func (slgRegionService *SlgRegionService) PostBattleFinished(rx, ry int32, result battlemgr.BattleFinishResult) {
	resultJSON, _ := json.Marshal(result)
	_ = slgRegionService.actorManager.PostProto(
		regionactor.SlgRegionActorID{ServerID: slgRegionService.serverID(), RX: rx, RY: ry},
		&rpcpb.SlgRegionBattleFinishedAsk{ResultJson: resultJSON},
	)
}

/*
功能: PostLaunchRallyArmy 实现 rallymgr.RallyLaunchCallback：集结到期发车在起点 Region 生成集结大军
*/
func (slgRegionService *SlgRegionService) PostLaunchRallyArmy(launch rallymgr.RallyLaunchPayload) {
	troopID, _ := slgRegionService.idService.NextTroopID()
	troopDoc := manager.BuildTroopForRallyLaunch(launch, troopID)
	troopJSON, _ := json.Marshal(troopDoc)
	_ = slgRegionService.actorManager.PostProto(
		regionactor.SlgRegionActorID{ServerID: slgRegionService.serverID(), RX: troopDoc.RegionX, RY: troopDoc.RegionY},
		&rpcpb.SlgRegionSpawnTroopAsk{TroopJson: troopJSON},
	)
}

// ==================== ActorHandler 路由回调 ====================

/*
功能: HandleInitRegion 初始化单个 100×100 Region，恢复持久化实体并按生态带补刷野怪矿点
*/
func (slgRegionService *SlgRegionService) HandleInitRegion(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionInitAsk) (*rpcpb.SlgRegionInitAnswer, error) {
	return slgRegionService.slgRegionManager.HandleInitRegion(slgRegionActor, ask)
}

/*
功能: HandlePlaceRegionCity 在目标 Region 占格建城并广播 AOI
*/
func (slgRegionService *SlgRegionService) HandlePlaceRegionCity(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionPlaceCityAsk) (*rpcpb.SlgRegionPlaceCityAnswer, error) {
	return slgRegionService.slgRegionManager.HandlePlaceRegionCity(slgRegionActor, ask)
}

/*
功能: HandleRemoveRegionObj 从 Region 摘除指定静态对象并持久化删除
*/
func (slgRegionService *SlgRegionService) HandleRemoveRegionObj(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionRemoveObjAsk) (*rpcpb.SlgRegionRemoveObjAnswer, error) {
	return slgRegionService.slgRegionManager.HandleRemoveRegionObj(slgRegionActor, ask)
}

/*
功能: HandleSetRegionCityShadow 设置或解除本块内主城跨服免战虚影状态
*/
func (slgRegionService *SlgRegionService) HandleSetRegionCityShadow(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionSetShadowAsk) (*rpcpb.SlgRegionSetShadowAnswer, error) {
	return slgRegionService.slgRegionManager.HandleSetRegionCityShadow(slgRegionActor, ask)
}

/*
功能: HandleSyncRegionCityMeta 同步本块内主城等级、战力、联盟标签与护盾燃烧状态
*/
func (slgRegionService *SlgRegionService) HandleSyncRegionCityMeta(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionSyncCityMetaAsk) (*rpcpb.SlgRegionSyncCityMetaAnswer, error) {
	return slgRegionService.slgRegionManager.HandleSyncRegionCityMeta(slgRegionActor, ask)
}

/*
功能: HandleSubscribeRegionViewport 订阅或退订本块 AOI 桶并返回可见对象与行军光轨快照
*/
func (slgRegionService *SlgRegionService) HandleSubscribeRegionViewport(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionSubscribeViewportAsk) (*rpcpb.SlgRegionSubscribeViewportAnswer, error) {
	return slgRegionService.slgRegionManager.HandleSubscribeRegionViewport(slgRegionActor, ask)
}

/*
功能: HandleQueryRegionObjDetail 查询本块内单个静态实体详细信息
*/
func (slgRegionService *SlgRegionService) HandleQueryRegionObjDetail(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionObjDetailAsk) (*rpcpb.SlgRegionObjDetailAnswer, error) {
	return slgRegionService.slgRegionManager.HandleQueryRegionObjDetail(slgRegionActor, ask)
}

/*
功能: HandleSearchNearestRegionObj 搜索本块内符合类型与等级条件的最近实体
*/
func (slgRegionService *SlgRegionService) HandleSearchNearestRegionObj(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionSearchNearestAsk) (*rpcpb.SlgRegionSearchNearestAnswer, error) {
	return slgRegionService.slgRegionManager.HandleSearchNearestRegionObj(slgRegionActor, ask)
}

/*
功能: HandleSpawnRegionTroop 在本块落位新出征部队并同步穿格行军光轨
*/
func (slgRegionService *SlgRegionService) HandleSpawnRegionTroop(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionSpawnTroopAsk) (*rpcpb.SlgRegionSpawnTroopAnswer, error) {
	return slgRegionService.slgRegionManager.HandleSpawnRegionTroop(slgRegionActor, ask)
}

/*
功能: HandleHandoverRegionTroop 接收相邻 Region 异步单向交接的跨界行军部队
*/
func (slgRegionService *SlgRegionService) HandleHandoverRegionTroop(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionTroopHandoverAsk) (*rpcpb.SlgRegionTroopHandoverAnswer, error) {
	return slgRegionService.slgRegionManager.HandleHandoverRegionTroop(slgRegionActor, ask)
}

/*
功能: HandleSyncRegionMarchLine 同步或移除穿过本块 AOI 桶的维度二行军光轨
*/
func (slgRegionService *SlgRegionService) HandleSyncRegionMarchLine(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionLineSyncAsk) (*rpcpb.SlgRegionLineSyncAnswer, error) {
	return slgRegionService.slgRegionManager.HandleSyncRegionMarchLine(slgRegionActor, ask)
}

/*
功能: HandleRedirectRegionTroop 处理本块内行军部队改道或战中换目标走位指令
*/
func (slgRegionService *SlgRegionService) HandleRedirectRegionTroop(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionRedirectTroopAsk) (*rpcpb.SlgRegionRedirectTroopAnswer, error) {
	return slgRegionService.slgRegionManager.HandleRedirectRegionTroop(slgRegionActor, ask)
}

/*
功能: HandleSpeedupRegionTroop 缩短本块内行军部队的剩余行军耗时
*/
func (slgRegionService *SlgRegionService) HandleSpeedupRegionTroop(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionSpeedupTroopAsk) (*rpcpb.SlgRegionSpeedupTroopAnswer, error) {
	return slgRegionService.slgRegionManager.HandleSpeedupRegionTroop(slgRegionActor, ask)
}

/*
功能: HandleRecallRegionTroop 召回本块内单支行军/采集/参战部队返城
*/
func (slgRegionService *SlgRegionService) HandleRecallRegionTroop(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionRecallTroopAsk) (*rpcpb.SlgRegionRecallTroopAnswer, error) {
	return slgRegionService.slgRegionManager.HandleRecallRegionTroop(slgRegionActor, ask)
}

/*
功能: HandleBroadcastRegionBattleFrame 向战局周边九宫格 AOI 观察者广播 1Hz 战斗帧
*/
func (slgRegionService *SlgRegionService) HandleBroadcastRegionBattleFrame(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionBroadcastBattleAsk) (*rpcpb.SlgRegionBroadcastBattleAnswer, error) {
	return slgRegionService.slgRegionManager.HandleBroadcastRegionBattleFrame(slgRegionActor, ask)
}

/*
功能: HandleSettleRegionBattleResult 接收 SlgBattleActor 战毕回写并结算实体归属与部队返城
*/
func (slgRegionService *SlgRegionService) HandleSettleRegionBattleResult(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionBattleFinishedAsk) (*rpcpb.SlgRegionBattleFinishedAnswer, error) {
	return slgRegionService.slgRegionManager.HandleSettleRegionBattleResult(slgRegionActor, ask)
}

/*
功能: HandlePlaceRegionAllianceFlag 校验占地并在本块放置联盟领地旗帜或要塞
*/
func (slgRegionService *SlgRegionService) HandlePlaceRegionAllianceFlag(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionPlaceFlagAsk) (*rpcpb.SlgRegionPlaceFlagAnswer, error) {
	return slgRegionService.slgRegionManager.HandlePlaceRegionAllianceFlag(slgRegionActor, ask)
}

/*
功能: HandleQueryRegionStrategics 汇总本块战略据点、联盟疆域与交火热点信息
*/
func (slgRegionService *SlgRegionService) HandleQueryRegionStrategics(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionQueryStrategicsAsk) (*rpcpb.SlgRegionQueryStrategicsAnswer, error) {
	return slgRegionService.slgRegionManager.HandleQueryRegionStrategics(slgRegionActor, ask)
}

/*
功能: HandleCountRegionPlayerTroops 统计指定玩家在本块内的在外部队数量
*/
func (slgRegionService *SlgRegionService) HandleCountRegionPlayerTroops(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionCountPlayerTroopsAsk) (*rpcpb.SlgRegionCountPlayerTroopsAnswer, error) {
	return slgRegionService.slgRegionManager.HandleCountRegionPlayerTroops(slgRegionActor, ask)
}

/*
功能: HandleRecallAllRegionPlayerTroops 强制召回并瞬归指定玩家在本块内的全部部队
*/
func (slgRegionService *SlgRegionService) HandleRecallAllRegionPlayerTroops(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionRecallAllOfPlayerAsk) (*rpcpb.SlgRegionRecallAllOfPlayerAnswer, error) {
	return slgRegionService.slgRegionManager.HandleRecallAllRegionPlayerTroops(slgRegionActor, ask)
}

/*
功能: HandleTickRegionTroops 2Hz 驱动当前 Region 内行军部队移动、穿格同步、采集与接战判定
*/
func (slgRegionService *SlgRegionService) HandleTickRegionTroops(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionTickAsk) (*rpcpb.SlgRegionTickAnswer, error) {
	return slgRegionService.slgRegionManager.HandleTickRegionTroops(slgRegionActor, ask)
}

/*
功能: HandleShutdownRegion 优雅停服时落盘当前 Region 全部实体与部队并关闭 SlgRegionActor
*/
func (slgRegionService *SlgRegionService) HandleShutdownRegion(slgRegionActor *regionactor.SlgRegionActor, _ *rpcpb.SlgRegionShutdownAsk) (*rpcpb.SlgRegionShutdownAnswer, error) {
	return slgRegionService.slgRegionManager.HandleShutdownRegion(slgRegionActor)
}
