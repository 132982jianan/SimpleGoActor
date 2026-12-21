package slgbattle

import (
	"encoding/json"
	"time"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/rpcpb"
	battleactor "simplegoactor/server/game/modules/slgbattle/actor"
	"simplegoactor/server/game/modules/slgbattle/manager"
	battlemodel "simplegoactor/server/game/modules/slgbattle/model"
)

/*
独立 1Hz 大地图实时战斗领域对外唯一服务入口
*/
type SlgBattleService struct {
	actorManager     *actor.ActorManager       `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	slgBattleManager *manager.SlgBattleManager `inject:""` //在 SlgBattleActor 内执行 2Hz 追击射程与 1Hz 技能结算逻辑

	stopCh chan struct{} //通知后台常驻协程优雅退出的关闭信号通道
}

/*
功能: Name 返回当前生命周期服务名称用于日志与停服追踪
*/
func (slgBattleService *SlgBattleService) Name() string { return "SlgBattleService" }

/*
功能: Order 返回当前服务在 Lifecycle 中的启动优先级顺序
*/
func (slgBattleService *SlgBattleService) Order() int { return di.OrderSlgBattle }

/*
功能: Init 初始化当前服务的运行期内部数据结构与前置状态
*/
func (slgBattleService *SlgBattleService) Init() error {
	slgBattleService.stopCh = make(chan struct{})
	return nil
}

/*
功能: Start 启动 2Hz (500ms) 全局战斗节拍广播器（每 500ms 空间追击、逢偶拍 1000ms 技能回合结算）
*/
func (slgBattleService *SlgBattleService) Start() error {
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-slgBattleService.stopCh:
				return
			case <-ticker.C:
				actor.BroadcastProtoWith[battleactor.SlgBattleActorID](slgBattleService.actorManager, &rpcpb.SlgBattleHalfTickAsk{})
			}
		}
	}()
	return nil
}

/*
功能: Stop 停服时优先通知全部活跃战局安全脱战回写 SlgMapActor（OrderSlgBattle > OrderSlgWorld，确保先停战斗再刷地图）
*/
func (slgBattleService *SlgBattleService) Stop() error {
	if slgBattleService.stopCh != nil {
		select {
		case <-slgBattleService.stopCh:
		default:
			close(slgBattleService.stopCh)
		}
	}
	return actor.FinalizeProtoWith[battleactor.SlgBattleActorID](slgBattleService.actorManager, &rpcpb.SlgBattleShutdownAsk{})
}

/*
功能: ActiveBattleCount 返回当前活跃实时战斗场数
*/
func (slgBattleService *SlgBattleService) ActiveBattleCount() int32 {
	return int32(actor.ActiveCountWith[battleactor.SlgBattleActorID](slgBattleService.actorManager))
}

/*
功能: PostStartBattle 异步开启一场新实时战斗（由 Region 严格 PostProto 调用，绝不阻塞 Region）
*/
func (slgBattleService *SlgBattleService) PostStartBattle(payload manager.BattleCreatePayload) {
	raw, _ := json.Marshal(payload)
	_ = slgBattleService.actorManager.PostProto(
		battleactor.SlgBattleActorID{BattleID: payload.BattleID},
		&rpcpb.SlgBattleCreateAsk{PayloadJson: raw},
	)
}

/*
功能: PostReinforceBattle 异步将增援/围殴部队加入进行中的实时战斗
*/
func (slgBattleService *SlgBattleService) PostReinforceBattle(battleID int64, participant *battlemodel.BattleParticipant) {
	raw, _ := json.Marshal(participant)
	_ = slgBattleService.actorManager.PostProto(
		battleactor.SlgBattleActorID{BattleID: battleID},
		&rpcpb.SlgBattleReinforceAsk{ParticipantJson: raw},
	)
}

/*
功能: HandleCreateBattleInstance Actor 邮箱回调：创建新战局
*/
func (slgBattleService *SlgBattleService) HandleCreateBattleInstance(slgBattleActor *battleactor.SlgBattleActor, ask *rpcpb.SlgBattleCreateAsk) (*rpcpb.SlgBattleCreateAnswer, error) {
	return slgBattleService.slgBattleManager.HandleCreateBattleInstance(slgBattleActor, ask)
}

/*
功能: HandleReinforceBattleUnit Actor 邮箱回调：增援入团新部队
*/
func (slgBattleService *SlgBattleService) HandleReinforceBattleUnit(slgBattleActor *battleactor.SlgBattleActor, ask *rpcpb.SlgBattleReinforceAsk) (*rpcpb.SlgBattleReinforceAnswer, error) {
	return slgBattleService.slgBattleManager.HandleReinforceBattleUnit(slgBattleActor, ask)
}

/*
功能: HandleRedirectBattleUnit Actor 邮箱回调：战中换目标或拉扯走位
*/
func (slgBattleService *SlgBattleService) HandleRedirectBattleUnit(slgBattleActor *battleactor.SlgBattleActor, ask *rpcpb.SlgBattleRedirectAsk) (*rpcpb.SlgBattleRedirectAnswer, error) {
	return slgBattleService.slgBattleManager.HandleRedirectBattleUnit(slgBattleActor, ask)
}

/*
功能: HandleRetreatBattleUnit Actor 邮箱回调：部队脱战撤军
*/
func (slgBattleService *SlgBattleService) HandleRetreatBattleUnit(slgBattleActor *battleactor.SlgBattleActor, ask *rpcpb.SlgBattleRetreatAsk) (*rpcpb.SlgBattleRetreatAnswer, error) {
	return slgBattleService.slgBattleManager.HandleRetreatBattleUnit(slgBattleActor, ask)
}

/*
功能: HandleTickBattleHalfStep Actor 邮箱回调：2Hz 空间追击 + 1Hz 权威回合结算
*/
func (slgBattleService *SlgBattleService) HandleTickBattleHalfStep(slgBattleActor *battleactor.SlgBattleActor, ask *rpcpb.SlgBattleHalfTickAsk) (*rpcpb.SlgBattleHalfTickAnswer, error) {
	return slgBattleService.slgBattleManager.HandleTickBattleHalfStep(slgBattleActor, ask)
}

/*
功能: HandleForceEndBattle Actor 邮箱回调：强制脱战中止战局
*/
func (slgBattleService *SlgBattleService) HandleForceEndBattle(slgBattleActor *battleactor.SlgBattleActor, ask *rpcpb.SlgBattleForceEndStopAsk) (*rpcpb.SlgBattleForceEndStopAnswer, error) {
	return slgBattleService.slgBattleManager.HandleForceEndBattle(slgBattleActor, ask)
}

/*
功能: HandleShutdownBattleInstance 优雅停服时强制结算并关闭进行中的 SlgBattleActor
*/
func (slgBattleService *SlgBattleService) HandleShutdownBattleInstance(slgBattleActor *battleactor.SlgBattleActor, _ *rpcpb.SlgBattleShutdownAsk) (*rpcpb.SlgBattleShutdownAnswer, error) {
	return slgBattleService.slgBattleManager.HandleShutdownBattleInstance(slgBattleActor)
}
