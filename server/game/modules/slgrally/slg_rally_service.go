package slgrally

import (
	"time"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	rallyactor "simplegoactor/server/game/modules/slgrally/actor"
	"simplegoactor/server/game/modules/slgrally/manager"
	rallymodel "simplegoactor/server/game/modules/slgrally/model"
	"simplegoactor/server/game/modules/slgrallymgr"
)

/*
联盟集结独立仲裁领域对外唯一服务入口
*/
type SlgRallyService struct {
	idService          *id.IDService                   `inject:""` //生成全局唯一的玩家、联盟、邮件、部队、战局等雪花 ID
	slgRallyManager    *manager.SlgRallyManager        `inject:""` //在 SlgRallyActor 内串行仲裁集结全生命周期状态
	slgRallyMgrService *slgrallymgr.SlgRallyMgrService `inject:""` //通过 SlgRallyMgrActor 无锁维护联盟活跃集结 ID 索引表

	stopCh chan struct{} //通知后台常驻协程优雅退出的关闭信号通道
}

/*
功能: Name 返回当前生命周期服务名称用于日志与停服追踪
*/
func (slgRallyService *SlgRallyService) Name() string { return "SlgRallyService" }

/*
功能: Init 初始化当前服务的运行期内部数据结构与前置状态
*/
func (slgRallyService *SlgRallyService) Init() error {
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
功能: CallSlgRallyActorCreate 同步调用 SlgRallyActor 创建新联盟集结并在 SlgRallyMgrActor 登记联盟索引
*/
func (slgRallyService *SlgRallyService) CallSlgRallyActorCreate(allianceID int64, slgRallyCreateAsk *rpcpb.SlgRallyCreateAsk) (*clientpb.SlgRallyInfo, clientpb.ErrorCode) {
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
	// 2. 向 SlgRallyMgrActor 串行登记新集结 ID 并反序列化返回集结详情
	_ = slgRallyService.slgRallyMgrService.CallSlgRallyMgrActorRegister(allianceID, rallyID)

	var slgRallyInfo clientpb.SlgRallyInfo
	_ = proto.Unmarshal(slgRallyCreateAnswer.GetPayloadRaw(), &slgRallyInfo)
	return &slgRallyInfo, clientpb.ErrorCode_ERROR_CODE_OK
}

/*
功能: CallSlgRallyActorJoin 同步调用指定 SlgRallyActor 执行盟友加入集结仲裁并返回队长集合点坐标
*/
func (slgRallyService *SlgRallyService) CallSlgRallyActorJoin(rallyID int64, slgRallyJoinAsk *rpcpb.SlgRallyJoinAsk) (*rallymodel.RallyJoinResult, clientpb.ErrorCode) {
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
	// 2. 反序列化最新集结房间详情并封装队长集合点主城坐标返回
	var slgRallyInfo clientpb.SlgRallyInfo
	_ = proto.Unmarshal(slgRallyJoinAnswer.GetPayloadRaw(), &slgRallyInfo)
	return &rallymodel.RallyJoinResult{
		RallyInfo:      &slgRallyInfo,
		LeaderCityX:    slgRallyJoinAnswer.GetLeaderCityX(),
		LeaderCityY:    slgRallyJoinAnswer.GetLeaderCityY(),
		LeaderPlayerID: slgRallyJoinAnswer.GetLeaderPlayerId(),
	}, clientpb.ErrorCode_ERROR_CODE_OK
}

/*
功能: PostSlgRallyActorLeave 异步通知指定 SlgRallyActor 移出中途撤军或落队失败的未抵达驰援成员
*/
func (slgRallyService *SlgRallyService) PostSlgRallyActorLeave(rallyID int64, playerID int64, troopID int64) {
	if rallyID <= 0 || playerID <= 0 || !actor.HasDefaultActorManager() {
		return
	}
	_ = actor.PostProto(
		rallyactor.SlgRallyActorID{RallyID: rallyID},
		&rpcpb.SlgRallyLeaveAsk{
			PlayerId: playerID,
			TroopId:  troopID,
		},
	)
}

/*
功能: CallSlgRallyActorKickOrCancel 同步调用指定 SlgRallyActor 执行集结踢人或解散退兵
*/
func (slgRallyService *SlgRallyService) CallSlgRallyActorKickOrCancel(rallyID int64, operatorID int64, cancelAll bool, targetID int64) (*clientpb.SlgRallyInfo, clientpb.ErrorCode) {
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
功能: CallSlgRallyActorListByAlliance 同步查询 SlgRallyMgrActor 与各存活 SlgRallyActor 获取指定联盟全部活跃集结列表
*/
func (slgRallyService *SlgRallyService) CallSlgRallyActorListByAlliance(allianceID int64) []*clientpb.SlgRallyInfo {
	// 1. 通过 SlgRallyMgrActor 串行读取本联盟当前登记的全部活跃集结 ID 列表
	rallyIDs := slgRallyService.slgRallyMgrService.CallSlgRallyMgrActorList(allianceID)
	if len(rallyIDs) == 0 {
		return nil
	}

	// 2. 逐个查询存活的 SlgRallyActor 实时详情（非拉起查询），并对已失效条目异步通知索引 Actor 清理
	var result []*clientpb.SlgRallyInfo
	for _, rallyID := range rallyIDs {
		slgRallyQueryAnswer, err := actor.CallProto[*rpcpb.SlgRallyQueryAnswer](
			rallyactor.SlgRallyActorID{RallyID: rallyID},
			&rpcpb.SlgRallyQueryAsk{},
		)
		if err != nil || slgRallyQueryAnswer == nil || !slgRallyQueryAnswer.GetOk() {
			slgRallyService.slgRallyMgrService.PostSlgRallyMgrActorUnregister(allianceID, rallyID)
			continue
		}
		var slgRallyInfo clientpb.SlgRallyInfo
		_ = proto.Unmarshal(slgRallyQueryAnswer.GetPayloadRaw(), &slgRallyInfo)
		if slgRallyInfo.GetState() <= 0 || slgRallyInfo.GetState() >= 4 {
			slgRallyService.slgRallyMgrService.PostSlgRallyMgrActorUnregister(allianceID, rallyID)
			continue
		}
		result = append(result, &slgRallyInfo)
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
功能: HandleLeaveRallyRoom Actor 邮箱回调：驰援成员中途撤军或落队失败移出未抵达记录
*/
func (slgRallyService *SlgRallyService) HandleLeaveRallyRoom(slgRallyActor *rallyactor.SlgRallyActor, slgRallyLeaveAsk *rpcpb.SlgRallyLeaveAsk) (*rpcpb.SlgRallyLeaveAnswer, error) {
	return slgRallyService.slgRallyManager.HandleLeaveRallyRoom(slgRallyActor, slgRallyLeaveAsk)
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
