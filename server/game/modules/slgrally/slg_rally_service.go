package slgrally

import (
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	rallyactor "simplegoactor/server/game/modules/slgrally/actor"
	"simplegoactor/server/game/modules/slgrally/manager"
)

/*
联盟集结独立仲裁领域对外唯一服务入口
*/
type SlgRallyService struct {
	idService       *id.IDService            `inject:""` //生成全局唯一的玩家、联盟、邮件、部队、战局等雪花 ID
	slgRallyManager *manager.SlgRallyManager `inject:""` //在 SlgRallyActor 内串行仲裁集结全生命周期状态

	mu              sync.RWMutex             //保护内部并发结构读写的互斥锁或读写锁
	allianceRallies map[int64]map[int64]bool //联盟 ID 到进行中集结 ID 集合的索引表
	stopCh          chan struct{}            //通知后台常驻协程优雅退出的关闭信号通道
}

/*
功能: Name 返回当前生命周期服务名称用于日志与停服追踪
*/
func (slgRallyService *SlgRallyService) Name() string { return "SlgRallyService" }

/*
功能: Init 初始化当前服务的运行期内部数据结构与前置状态
*/
func (slgRallyService *SlgRallyService) Init() error {
	slgRallyService.allianceRallies = make(map[int64]map[int64]bool)
	slgRallyService.stopCh = make(chan struct{})
	return nil
}

/*
功能: Start 启动当前服务的后台协程、监听端口或定时任务
*/
func (slgRallyService *SlgRallyService) Start() error {
	// 1. 启动 1 秒周期后台定时协程驱动所有集结房间倒计时
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			// 2. 监听停服信号安全退出，每秒广播一次集结心跳
			select {
			case <-slgRallyService.stopCh:
				return
			case <-ticker.C:
				actor.BroadcastProto[rallyactor.SlgRallyActorID](&rpcpb.SlgRallyTickAsk{})
			}
		}
	}()
	return nil
}

/*
功能: Stop 优雅停止当前服务并释放网络连接、定时任务与 Actor 资源
*/
func (slgRallyService *SlgRallyService) Stop() error {
	if slgRallyService.stopCh != nil {
		select {
		case <-slgRallyService.stopCh:
		default:
			close(slgRallyService.stopCh)
		}
	}
	return actor.FinalizeProto[rallyactor.SlgRallyActorID](&rpcpb.SlgRallyShutdownAsk{})
}

/*
功能: ActiveRallyCount 查询当前全服进行中的联盟集结总数
*/
func (slgRallyService *SlgRallyService) ActiveRallyCount() int32 {
	return int32(actor.ActiveCount[rallyactor.SlgRallyActorID]())
}

/*
功能: CreateRally 创建新联盟集结并登记到联盟索引
*/
func (slgRallyService *SlgRallyService) CreateRally(allianceID int64, slgRallyCreateAsk *rpcpb.SlgRallyCreateAsk) (*clientpb.SlgRallyInfo, clientpb.ErrorCode) {
	// 1. 生成唯一集结 ID 并同步创建对应 SlgRallyActor 房间
	rallyID, err := slgRallyService.idService.NextRallyID()
	if err != nil {
		return nil, clientpb.ErrorCode_ERROR_CODE_UNKNOWN
	}
	slgRallyCreateAsk.RallyId = rallyID
	slgRallyCreateAnswer, err := actor.CallProto[*rpcpb.SlgRallyCreateAnswer](
		rallyactor.SlgRallyActorID{RallyID: rallyID},
		slgRallyCreateAsk,
	)
	if err != nil || slgRallyCreateAnswer == nil || !slgRallyCreateAnswer.GetOk() {
		return nil, clientpb.ErrorCode_ERROR_CODE_UNKNOWN
	}
	// 2. 将新集结 ID 登记到联盟索引表并反序列化返回集结详情
	slgRallyService.mu.Lock()
	if slgRallyService.allianceRallies == nil {
		slgRallyService.allianceRallies = make(map[int64]map[int64]bool)
	}
	if slgRallyService.allianceRallies[allianceID] == nil {
		slgRallyService.allianceRallies[allianceID] = make(map[int64]bool)
	}
	slgRallyService.allianceRallies[allianceID][rallyID] = true
	slgRallyService.mu.Unlock()

	var slgRallyInfo clientpb.SlgRallyInfo
	_ = proto.Unmarshal(slgRallyCreateAnswer.GetPayloadRaw(), &slgRallyInfo)
	return &slgRallyInfo, clientpb.ErrorCode_ERROR_CODE_OK
}

/*
功能: JoinRally 加入指定集结
*/
func (slgRallyService *SlgRallyService) JoinRally(rallyID int64, slgRallyJoinAsk *rpcpb.SlgRallyJoinAsk) (*clientpb.SlgRallyInfo, clientpb.ErrorCode) {
	// 1. 同步调用目标 SlgRallyActor 执行入队仲裁并校验返回状态
	slgRallyJoinAnswer, err := actor.CallProto[*rpcpb.SlgRallyJoinAnswer](
		rallyactor.SlgRallyActorID{RallyID: rallyID},
		slgRallyJoinAsk,
	)
	if err != nil || slgRallyJoinAnswer == nil {
		return nil, clientpb.ErrorCode_SLG_RALLY_NOT_FOUND
	}
	if !slgRallyJoinAnswer.GetOk() {
		return nil, clientpb.ErrorCode(slgRallyJoinAnswer.GetErrorCode())
	}
	// 2. 反序列化最新集结房间详情并返回
	var slgRallyInfo clientpb.SlgRallyInfo
	_ = proto.Unmarshal(slgRallyJoinAnswer.GetPayloadRaw(), &slgRallyInfo)
	return &slgRallyInfo, clientpb.ErrorCode_ERROR_CODE_OK
}

/*
功能: KickOrCancel 集结踢人或解散
*/
func (slgRallyService *SlgRallyService) KickOrCancel(rallyID int64, operatorID int64, cancelAll bool, targetID int64) (*clientpb.SlgRallyInfo, clientpb.ErrorCode) {
	// 1. 同步调用目标 SlgRallyActor 执行踢出成员或整场解散退兵
	slgRallyKickCancelAnswer, err := actor.CallProto[*rpcpb.SlgRallyKickCancelAnswer](
		rallyactor.SlgRallyActorID{RallyID: rallyID},
		&rpcpb.SlgRallyKickCancelAsk{
			OperatorId: operatorID,
			CancelAll:  cancelAll,
			TargetId:   targetID,
		},
	)
	if err != nil || slgRallyKickCancelAnswer == nil {
		return nil, clientpb.ErrorCode_SLG_RALLY_NOT_FOUND
	}
	if !slgRallyKickCancelAnswer.GetOk() {
		return nil, clientpb.ErrorCode(slgRallyKickCancelAnswer.GetErrorCode())
	}
	// 2. 反序列化更新后的集结详情并返回
	var slgRallyInfo clientpb.SlgRallyInfo
	_ = proto.Unmarshal(slgRallyKickCancelAnswer.GetPayloadRaw(), &slgRallyInfo)
	return &slgRallyInfo, clientpb.ErrorCode_ERROR_CODE_OK
}

/*
功能: ListAllianceRallies 查询指定联盟当前全部活跃集结列表
*/
func (slgRallyService *SlgRallyService) ListAllianceRallies(allianceID int64) []*clientpb.SlgRallyInfo {
	// 1. 在读锁下快照指定联盟当前登记的全部集结 ID 列表
	slgRallyService.mu.RLock()
	rallyIDSet := slgRallyService.allianceRallies[allianceID]
	rallyIDs := make([]int64, 0, len(rallyIDSet))
	for rallyID := range rallyIDSet {
		rallyIDs = append(rallyIDs, rallyID)
	}
	slgRallyService.mu.RUnlock()

	// 2. 逐个查询 SlgRallyActor 实时详情，并收集已结束或失效的集结 ID
	var result []*clientpb.SlgRallyInfo
	var staleRallyIDs []int64
	for _, rallyID := range rallyIDs {
		slgRallyQueryAnswer, err := actor.CallProto[*rpcpb.SlgRallyQueryAnswer](
			rallyactor.SlgRallyActorID{RallyID: rallyID},
			&rpcpb.SlgRallyQueryAsk{},
		)
		if err != nil || slgRallyQueryAnswer == nil || !slgRallyQueryAnswer.GetOk() {
			staleRallyIDs = append(staleRallyIDs, rallyID)
			continue
		}
		var slgRallyInfo clientpb.SlgRallyInfo
		_ = proto.Unmarshal(slgRallyQueryAnswer.GetPayloadRaw(), &slgRallyInfo)
		if slgRallyInfo.GetState() >= 4 {
			staleRallyIDs = append(staleRallyIDs, rallyID)
			continue
		}
		result = append(result, &slgRallyInfo)
	}
	// 3. 懒清理联盟索引表中的失效集结条目并返回活跃列表
	if len(staleRallyIDs) > 0 {
		slgRallyService.mu.Lock()
		for _, rallyID := range staleRallyIDs {
			delete(slgRallyService.allianceRallies[allianceID], rallyID)
		}
		slgRallyService.mu.Unlock()
	}
	return result
}

/*
功能: HandleCreateRallyRoom Actor 邮箱回调：创建联盟集结房间
*/
func (slgRallyService *SlgRallyService) HandleCreateRallyRoom(slgRallyActor *rallyactor.SlgRallyActor, slgRallyCreateAsk *rpcpb.SlgRallyCreateAsk) (*rpcpb.SlgRallyCreateAnswer, error) {
	return slgRallyService.slgRallyManager.HandleCreateRallyRoom(slgRallyActor, slgRallyCreateAsk)
}

/*
功能: HandleJoinRallyRoom Actor 邮箱回调：盟友加入集结房间
*/
func (slgRallyService *SlgRallyService) HandleJoinRallyRoom(slgRallyActor *rallyactor.SlgRallyActor, slgRallyJoinAsk *rpcpb.SlgRallyJoinAsk) (*rpcpb.SlgRallyJoinAnswer, error) {
	return slgRallyService.slgRallyManager.HandleJoinRallyRoom(slgRallyActor, slgRallyJoinAsk)
}

/*
功能: HandleMarkRallyMemberArrived Actor 邮箱回调：标记集结成员抵达队长主城
*/
func (slgRallyService *SlgRallyService) HandleMarkRallyMemberArrived(slgRallyActor *rallyactor.SlgRallyActor, slgRallyArriveAsk *rpcpb.SlgRallyArriveAsk) (*rpcpb.SlgRallyArriveAnswer, error) {
	return slgRallyService.slgRallyManager.HandleMarkRallyMemberArrived(slgRallyActor, slgRallyArriveAsk)
}

/*
功能: HandleKickOrCancelRally Actor 邮箱回调：队长踢人或解散集结
*/
func (slgRallyService *SlgRallyService) HandleKickOrCancelRally(slgRallyActor *rallyactor.SlgRallyActor, slgRallyKickCancelAsk *rpcpb.SlgRallyKickCancelAsk) (*rpcpb.SlgRallyKickCancelAnswer, error) {
	return slgRallyService.slgRallyManager.HandleKickOrCancelRally(slgRallyActor, slgRallyKickCancelAsk)
}

/*
功能: HandleTickRallyCountdown Actor 邮箱回调：1 秒周期驱动集结倒计时与发车
*/
func (slgRallyService *SlgRallyService) HandleTickRallyCountdown(slgRallyActor *rallyactor.SlgRallyActor, slgRallyTickAsk *rpcpb.SlgRallyTickAsk) (*rpcpb.SlgRallyTickAnswer, error) {
	return slgRallyService.slgRallyManager.HandleTickRallyCountdown(slgRallyActor, slgRallyTickAsk)
}

/*
功能: HandleQueryRallyDetail Actor 邮箱回调：查询集结房间详情
*/
func (slgRallyService *SlgRallyService) HandleQueryRallyDetail(slgRallyActor *rallyactor.SlgRallyActor, slgRallyQueryAsk *rpcpb.SlgRallyQueryAsk) (*rpcpb.SlgRallyQueryAnswer, error) {
	return slgRallyService.slgRallyManager.HandleQueryRallyDetail(slgRallyActor, slgRallyQueryAsk)
}

/*
功能: HandleShutdownRallyRoom 优雅停服时安全退还集结内全部兵力并关闭 SlgRallyActor
*/
func (slgRallyService *SlgRallyService) HandleShutdownRallyRoom(slgRallyActor *rallyactor.SlgRallyActor, _ *rpcpb.SlgRallyShutdownAsk) (*rpcpb.SlgRallyShutdownAnswer, error) {
	return slgRallyService.slgRallyManager.HandleShutdownRallyRoom(slgRallyActor)
}
