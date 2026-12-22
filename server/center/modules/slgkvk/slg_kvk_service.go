package slgkvk

import (
	"time"

	"google.golang.org/protobuf/proto"

	kvkactor "simplegoactor/server/center/modules/slgkvk/actor"
	"simplegoactor/server/center/modules/slgkvk/manager"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
Center KvK 赛程协调领域对外唯一服务入口
*/
type SlgKvkService struct {
	slgKvkManager *manager.SlgKvkManager `inject:""` //在 SlgKvkSupervisorActor 内推进 KvK 赛季状态机与发奖结算

	stopCh chan struct{} //通知后台常驻协程优雅退出的关闭信号通道
}

/*
功能: Name 返回服务名称
*/
func (slgKvkService *SlgKvkService) Name() string { return "SlgKvkService" }

/*
功能: Init 初始化服务停止信号
*/
func (slgKvkService *SlgKvkService) Init() error {
	slgKvkService.stopCh = make(chan struct{})
	return nil
}

/*
功能: Start 启动 2 秒周期逻辑时钟驱动循环（自动推进到期阶段）
*/
func (slgKvkService *SlgKvkService) Start() error {
	// 1. 启动后台常驻协程按 2 秒周期向 KvK 协调者 Actor 投递时钟驱动脉冲
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		// 2. 监听停服信号安全退出或定时触发赛程阶段到期检查
		for {
			select {
			case <-slgKvkService.stopCh:
				return
			case <-ticker.C:
				_ = actor.PostProto(kvkactor.SlgKvkSupervisorActorID{}, &rpcpb.KvkActorTickAsk{})
			}
		}
	}()
	return nil
}

/*
功能: Stop 优雅停止 KvK 定时驱动并落盘状态
*/
func (slgKvkService *SlgKvkService) Stop() error {
	if slgKvkService.stopCh != nil {
		select {
		case <-slgKvkService.stopCh:
		default:
			close(slgKvkService.stopCh)
		}
	}
	return actor.FinalizeProto[kvkactor.SlgKvkSupervisorActorID](&rpcpb.CenterKvkShutdownAsk{})
}

/*
功能: HandleQueryKvkSeasonInfo Actor 邮箱回调：查询 KvK 赛季信息
*/
func (slgKvkService *SlgKvkService) HandleQueryKvkSeasonInfo(kvkActor *kvkactor.SlgKvkSupervisorActor, ask *rpcpb.KvkActorGetInfoAsk) (*rpcpb.KvkActorGetInfoAnswer, error) {
	return slgKvkService.slgKvkManager.HandleQueryKvkSeasonInfo(kvkActor, ask)
}

/*
功能: HandleAdvanceKvkPhase Actor 邮箱回调：GM 推进或切换 KvK 赛季阶段
*/
func (slgKvkService *SlgKvkService) HandleAdvanceKvkPhase(kvkActor *kvkactor.SlgKvkSupervisorActor, ask *rpcpb.KvkActorAdvanceAsk) (*rpcpb.KvkActorAdvanceAnswer, error) {
	return slgKvkService.slgKvkManager.HandleAdvanceKvkPhase(kvkActor, ask)
}

/*
功能: HandleTickKvkSchedule Actor 邮箱回调：2 秒周期逻辑时钟驱动赛程切换
*/
func (slgKvkService *SlgKvkService) HandleTickKvkSchedule(kvkActor *kvkactor.SlgKvkSupervisorActor, ask *rpcpb.KvkActorTickAsk) (*rpcpb.KvkActorTickAnswer, error) {
	return slgKvkService.slgKvkManager.HandleTickKvkSchedule(kvkActor, ask)
}

/*
功能: HandleShutdownKvkSupervisor Actor 邮箱回调：停服持久化并关闭 KvK 协调者 Actor
*/
func (slgKvkService *SlgKvkService) HandleShutdownKvkSupervisor(kvkActor *kvkactor.SlgKvkSupervisorActor, _ *rpcpb.CenterKvkShutdownAsk) (*rpcpb.CenterKvkShutdownAnswer, error) {
	return slgKvkService.slgKvkManager.HandleShutdownKvkSupervisor(kvkActor)
}

/*
功能: HandleGetInfo 查询当前 KvK 赛季状态与阵营积分
*/
func (slgKvkService *SlgKvkService) HandleGetInfo(playerID int64) (*rpcpb.CenterKvkGetInfoAnswer, error) {
	// 1. 向 KvK 协调者 Actor 查询当前赛季状态与个人积分快照
	ans, err := actor.CallProto[*rpcpb.KvkActorGetInfoAnswer](
		kvkactor.SlgKvkSupervisorActorID{},
		&rpcpb.KvkActorGetInfoAsk{PlayerId: playerID},
	)
	if err != nil || ans == nil {
		return &rpcpb.CenterKvkGetInfoAnswer{}, err
	}

	// 2. 反序列化客户端载荷并组装跨服 RPC 响应返回
	var info clientpb.SlgKvkInfoResp
	_ = proto.Unmarshal(ans.GetPayloadRaw(), &info)
	return &rpcpb.CenterKvkGetInfoAnswer{
		SeasonId:        info.GetSeasonId(),
		SeasonName:      info.GetSeasonName(),
		Phase:           info.GetPhase(),
		PhaseEndTimeMs:  info.GetPhaseEndTimeMs(),
		KvkServerId:     info.GetKvkServerId(),
		MyKvkScore:      info.GetMyKvkScore(),
		SectorScoresRaw: ans.GetPayloadRaw(),
	}, nil
}

/*
功能: HandleAdminAdvancePhase GM 手动推进 KvK 阶段
*/
func (slgKvkService *SlgKvkService) HandleAdminAdvancePhase(targetPhase int32) (*rpcpb.CenterKvkAdminAdvanceAnswer, error) {
	// 1. 向 KvK 协调者 Actor 投递阶段推进指令
	ans, err := actor.CallProto[*rpcpb.KvkActorAdvanceAnswer](
		kvkactor.SlgKvkSupervisorActorID{},
		&rpcpb.KvkActorAdvanceAsk{TargetPhase: targetPhase},
	)
	if err != nil || ans == nil {
		return &rpcpb.CenterKvkAdminAdvanceAnswer{Ok: false}, err
	}

	// 2. 封装切换后的阶段信息与提示文案返回
	return &rpcpb.CenterKvkAdminAdvanceAnswer{
		Ok:             ans.GetOk(),
		Phase:          ans.GetPhase(),
		PhaseEndTimeMs: ans.GetPhaseEndTimeMs(),
		Message:        ans.GetMessage(),
	}, nil
}
