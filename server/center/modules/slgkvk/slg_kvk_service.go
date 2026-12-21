package slgkvk

import (
	"encoding/json"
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
	actorManager  *actor.ActorManager    `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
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
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-slgKvkService.stopCh:
				return
			case <-ticker.C:
				_ = slgKvkService.actorManager.PostProto(kvkactor.SlgKvkSupervisorActorID{}, &rpcpb.CenterKvkOpAsk{
					OpType: manager.KvkOpTick,
				})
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
	return actor.FinalizeProtoWith[kvkactor.SlgKvkSupervisorActorID](slgKvkService.actorManager, &rpcpb.CenterKvkShutdownAsk{})
}

/*
功能: HandleKvkOp Actor 邮箱回调：处理 KvK 赛程查询、阶段推进与定时驱动
*/
func (slgKvkService *SlgKvkService) HandleKvkOp(kvkActor *kvkactor.SlgKvkSupervisorActor, ask *rpcpb.CenterKvkOpAsk) (*rpcpb.CenterKvkOpAnswer, error) {
	return slgKvkService.slgKvkManager.HandleKvkOp(kvkActor, ask)
}

/*
功能: HandleKvkShutdown Actor 邮箱回调：停服持久化并关闭 KvK 协调者 Actor
*/
func (slgKvkService *SlgKvkService) HandleKvkShutdown(kvkActor *kvkactor.SlgKvkSupervisorActor, _ *rpcpb.CenterKvkShutdownAsk) (*rpcpb.CenterKvkShutdownAnswer, error) {
	return slgKvkService.slgKvkManager.HandleKvkShutdown(kvkActor)
}

/*
功能: HandleGetInfo 查询当前 KvK 赛季状态与阵营积分
*/
func (slgKvkService *SlgKvkService) HandleGetInfo(playerID int64) (*rpcpb.CenterKvkGetInfoAnswer, error) {
	payload, _ := json.Marshal(map[string]any{"playerId": playerID})
	ans, err := actor.CallProtoWith[*rpcpb.CenterKvkOpAnswer](slgKvkService.actorManager, kvkactor.SlgKvkSupervisorActorID{}, &rpcpb.CenterKvkOpAsk{
		OpType:  manager.KvkOpGetInfo,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.CenterKvkGetInfoAnswer{}, err
	}
	var info clientpb.SlgKvkInfoResp
	_ = proto.Unmarshal(ans.GetPayload(), &info)
	return &rpcpb.CenterKvkGetInfoAnswer{
		SeasonId:        info.GetSeasonId(),
		SeasonName:      info.GetSeasonName(),
		Phase:           info.GetPhase(),
		PhaseEndTimeMs:  info.GetPhaseEndTimeMs(),
		KvkServerId:     info.GetKvkServerId(),
		MyKvkScore:      info.GetMyKvkScore(),
		SectorScoresRaw: ans.GetPayload(),
	}, nil
}

/*
功能: HandleAdminAdvancePhase GM 手动推进 KvK 阶段
*/
func (slgKvkService *SlgKvkService) HandleAdminAdvancePhase(targetPhase int32) (*rpcpb.CenterKvkAdminAdvanceAnswer, error) {
	payload, _ := json.Marshal(map[string]any{"targetPhase": targetPhase})
	ans, err := actor.CallProtoWith[*rpcpb.CenterKvkOpAnswer](slgKvkService.actorManager, kvkactor.SlgKvkSupervisorActorID{}, &rpcpb.CenterKvkOpAsk{
		OpType:  manager.KvkOpAdvance,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.CenterKvkAdminAdvanceAnswer{Ok: false}, err
	}
	var out struct {
		Phase          int32  `json:"phase"`
		PhaseEndTimeMs int64  `json:"phaseEndTimeMs"`
		Message        string `json:"message"`
	}
	_ = json.Unmarshal(ans.GetPayload(), &out)
	return &rpcpb.CenterKvkAdminAdvanceAnswer{
		Ok:             true,
		Phase:          out.Phase,
		PhaseEndTimeMs: out.PhaseEndTimeMs,
		Message:        out.Message,
	}, nil
}
