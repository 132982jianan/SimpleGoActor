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
36 块并行大地图空间分块领域对外唯一服务入口 同时实现 battlemgr.BattleRegionCallback 与 rallymgr.RallyLaunchCallback 接口，由 common/di 自动注入！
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
	sid := slgRegionService.serverID()
	for rx := int32(0); rx < worldmodel.DefaultRegionGrid; rx++ {
		for ry := int32(0); ry < worldmodel.DefaultRegionGrid; ry++ {
			_, _ = actor.CallProtoWith[*rpcpb.SlgRegionInitAnswer](
				slgRegionService.actorManager,
				regionactor.SlgRegionActorID{ServerID: sid, RX: rx, RY: ry},
				&rpcpb.SlgRegionInitAsk{Rx: rx, Ry: ry},
			)
		}
	}
	slog.Info("initialized 36 parallel SLG RegionActors", "serverId", sid, "mode", slgRegionService.appConfig.Node.ServerMode)

	go func() {
		ticker := time.NewTicker(500 * time.Millisecond) // 2Hz
		defer ticker.Stop()
		tickCount := 0
		for {
			select {
			case <-slgRegionService.stopCh:
				return
			case <-ticker.C:
				tickCount++
				flushDB := tickCount%60 == 0 // 每 30 秒执行一次脏标批量写库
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
功能: CallRegion 向指定 Region 同步调用（仅允许遵循 DAG：SlgWorldCoordActor -> SlgRegionActor）
*/
func (slgRegionService *SlgRegionService) CallRegion(rx, ry int32, opType int32, payload any) (*rpcpb.SlgRegionOpAnswer, error) {
	var raw []byte
	if payload != nil {
		if b, ok := payload.([]byte); ok {
			raw = b
		} else {
			raw, _ = json.Marshal(payload)
		}
	}
	return actor.CallProtoWith[*rpcpb.SlgRegionOpAnswer](
		slgRegionService.actorManager,
		regionactor.SlgRegionActorID{ServerID: slgRegionService.serverID(), RX: rx, RY: ry},
		&rpcpb.SlgRegionOpAsk{OpType: opType, Payload: raw},
	)
}

/*
功能: PostRegion 向指定 Region 非阻塞异步投递
*/
func (slgRegionService *SlgRegionService) PostRegion(rx, ry int32, opType int32, payload any) {
	var raw []byte
	if payload != nil {
		if b, ok := payload.([]byte); ok {
			raw = b
		} else {
			raw, _ = json.Marshal(payload)
		}
	}
	_ = slgRegionService.actorManager.PostProto(
		regionactor.SlgRegionActorID{ServerID: slgRegionService.serverID(), RX: rx, RY: ry},
		&rpcpb.SlgRegionOpAsk{OpType: opType, Payload: raw},
	)
}

/*
功能: PostBroadcastBattleFrame 实现 battlemgr.BattleRegionCallback：异步将 1Hz 战斗帧广播至 Region 观察者
*/
func (slgRegionService *SlgRegionService) PostBroadcastBattleFrame(rx, ry int32, frame *clientpb.SlgBattleFramePush) {
	raw, _ := proto.Marshal(frame)
	slgRegionService.PostRegion(rx, ry, manager.RegionOpBroadcastBattle, raw)
}

/*
功能: PostBattleFinished 实现 battlemgr.BattleRegionCallback：异步将战毕结果回写至 Region
*/
func (slgRegionService *SlgRegionService) PostBattleFinished(rx, ry int32, result battlemgr.BattleFinishResult) {
	slgRegionService.PostRegion(rx, ry, manager.RegionOpBattleFinished, result)
}

/*
功能: PostLaunchRallyArmy 实现 rallymgr.RallyLaunchCallback：集结到期发车在起点 Region 生成集结大军
*/
func (slgRegionService *SlgRegionService) PostLaunchRallyArmy(launch rallymgr.RallyLaunchPayload) {
	troopID, _ := slgRegionService.idService.NextTroopID()
	tr := manager.BuildTroopForRallyLaunch(launch, troopID)
	slgRegionService.PostRegion(tr.RegionX, tr.RegionY, manager.RegionOpSpawnTroop, tr)
}

// ==================== ActorHandler 路由回调 ====================

/*
功能: HandleRegionInit 初始化单个 100×100 Region，恢复持久化实体并按生态带补刷野怪矿点
*/
func (slgRegionService *SlgRegionService) HandleRegionInit(a *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionInitAsk) (*rpcpb.SlgRegionInitAnswer, error) {
	return slgRegionService.slgRegionManager.HandleRegionInit(a, ask)
}

/*
功能: HandleRegionOp 在 SlgRegionActor 邮箱内串行处理建城、出征、跨块交接、AOI 与战毕回写
*/
func (slgRegionService *SlgRegionService) HandleRegionOp(a *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionOpAsk) (*rpcpb.SlgRegionOpAnswer, error) {
	return slgRegionService.slgRegionManager.HandleRegionOp(a, ask)
}

/*
功能: HandleRegionTick 2Hz 驱动当前 Region 内行军部队移动、穿格同步、采集与接战判定
*/
func (slgRegionService *SlgRegionService) HandleRegionTick(a *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionTickAsk) (*rpcpb.SlgRegionTickAnswer, error) {
	return slgRegionService.slgRegionManager.HandleRegionTick(a, ask)
}

/*
功能: HandleRegionShutdown 优雅停服时落盘当前 Region 全部实体与部队并关闭 SlgRegionActor
*/
func (slgRegionService *SlgRegionService) HandleRegionShutdown(slgRegionActor *regionactor.SlgRegionActor, _ *rpcpb.SlgRegionShutdownAsk) (*rpcpb.SlgRegionShutdownAnswer, error) {
	return slgRegionService.slgRegionManager.HandleRegionShutdown(slgRegionActor)
}
