package alliance

import (
	"google.golang.org/protobuf/proto"

	allianceactor "simplegoactor/server/alliance/modules/alliance/actor"
	"simplegoactor/server/alliance/modules/alliance/manager"
	"simplegoactor/server/alliance/modules/alliancemgr"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
单联盟业务领域对外唯一服务入口（管理 AllianceActor{AllianceID}）
*/
type AllianceService struct {
	allianceMgrService *alliancemgr.AllianceMgrService `inject:""` //调用区服管理服务校验建盟重名与反查玩家所属联盟ID
	allianceManager    *manager.AllianceManager        `inject:""` //执行单联盟成员、审批、帮助、科技与领地串行业务
}

/*
功能: Name 返回服务名称
*/
func (allianceService *AllianceService) Name() string { return "AllianceService" }

/*
功能: Init 初始化服务
*/
func (allianceService *AllianceService) Init() error { return nil }

/*
功能: Start 启动服务
*/
func (allianceService *AllianceService) Start() error { return nil }

/*
功能: Stop 停服优雅关闭所有活跃单联盟 AllianceActor
*/
func (allianceService *AllianceService) Stop() error {
	return actor.FinalizeProto[allianceactor.AllianceActorID](&rpcpb.AllianceActorShutdownAsk{})
}

/*
功能: HandleInitNewAlliance Actor 邮箱回调：初始化新建联盟
*/
func (allianceService *AllianceService) HandleInitNewAlliance(allianceActor *allianceactor.AllianceActor, allianceActorInitNewAsk *rpcpb.AllianceActorInitNewAsk) (*rpcpb.AllianceActorInitNewAnswer, error) {
	return allianceService.allianceManager.HandleInitNewAlliance(allianceActor, allianceActorInitNewAsk)
}

/*
功能: HandleQueryAllianceDetail Actor 邮箱回调：查询联盟完整详情
*/
func (allianceService *AllianceService) HandleQueryAllianceDetail(allianceActor *allianceactor.AllianceActor, allianceActorGetDetailAsk *rpcpb.AllianceActorGetDetailAsk) (*rpcpb.AllianceActorGetDetailAnswer, error) {
	return allianceService.allianceManager.HandleQueryAllianceDetail(allianceActor, allianceActorGetDetailAsk)
}

/*
功能: HandleSubmitAllianceApply Actor 邮箱回调：提交入盟申请
*/
func (allianceService *AllianceService) HandleSubmitAllianceApply(allianceActor *allianceactor.AllianceActor, allianceActorApplyAsk *rpcpb.AllianceActorApplyAsk) (*rpcpb.AllianceActorApplyAnswer, error) {
	return allianceService.allianceManager.HandleSubmitAllianceApply(allianceActor, allianceActorApplyAsk)
}

/*
功能: HandleReviewAllianceApply Actor 邮箱回调：审批入盟申请
*/
func (allianceService *AllianceService) HandleReviewAllianceApply(allianceActor *allianceactor.AllianceActor, allianceActorApproveAsk *rpcpb.AllianceActorApproveAsk) (*rpcpb.AllianceActorApproveAnswer, error) {
	return allianceService.allianceManager.HandleReviewAllianceApply(allianceActor, allianceActorApproveAsk)
}

/*
功能: HandleLeaveOrKickMember Actor 邮箱回调：主动退盟或踢出成员
*/
func (allianceService *AllianceService) HandleLeaveOrKickMember(allianceActor *allianceactor.AllianceActor, allianceActorLeaveOrKickAsk *rpcpb.AllianceActorLeaveOrKickAsk) (*rpcpb.AllianceActorLeaveOrKickAnswer, error) {
	return allianceService.allianceManager.HandleLeaveOrKickMember(allianceActor, allianceActorLeaveOrKickAsk)
}

/*
功能: HandleChangeMemberRank Actor 邮箱回调：调整成员职级与官职
*/
func (allianceService *AllianceService) HandleChangeMemberRank(allianceActor *allianceactor.AllianceActor, allianceActorSetRankAsk *rpcpb.AllianceActorSetRankAsk) (*rpcpb.AllianceActorSetRankAnswer, error) {
	return allianceService.allianceManager.HandleChangeMemberRank(allianceActor, allianceActorSetRankAsk)
}

/*
功能: HandleQueryAllianceHelpList Actor 邮箱回调：查询盟友待帮助队列列表
*/
func (allianceService *AllianceService) HandleQueryAllianceHelpList(allianceActor *allianceactor.AllianceActor, allianceActorListHelpAsk *rpcpb.AllianceActorListHelpAsk) (*rpcpb.AllianceActorListHelpAnswer, error) {
	return allianceService.allianceManager.HandleQueryAllianceHelpList(allianceActor, allianceActorListHelpAsk)
}

/*
功能: HandleSubmitAllianceHelp Actor 邮箱回调：发起队列联盟求助
*/
func (allianceService *AllianceService) HandleSubmitAllianceHelp(allianceActor *allianceactor.AllianceActor, allianceActorRequestHelpAsk *rpcpb.AllianceActorRequestHelpAsk) (*rpcpb.AllianceActorRequestHelpAnswer, error) {
	return allianceService.allianceManager.HandleSubmitAllianceHelp(allianceActor, allianceActorRequestHelpAsk)
}

/*
功能: HandleHelpAllAllianceMembers Actor 邮箱回调：一键帮助全部盟友
*/
func (allianceService *AllianceService) HandleHelpAllAllianceMembers(allianceActor *allianceactor.AllianceActor, allianceActorClickHelpAllAsk *rpcpb.AllianceActorClickHelpAllAsk) (*rpcpb.AllianceActorClickHelpAllAnswer, error) {
	return allianceService.allianceManager.HandleHelpAllAllianceMembers(allianceActor, allianceActorClickHelpAllAsk)
}

/*
功能: HandleDonateAllianceTech Actor 邮箱回调：捐献联盟科技
*/
func (allianceService *AllianceService) HandleDonateAllianceTech(allianceActor *allianceactor.AllianceActor, allianceActorDonateTechAsk *rpcpb.AllianceActorDonateTechAsk) (*rpcpb.AllianceActorDonateTechAnswer, error) {
	return allianceService.allianceManager.HandleDonateAllianceTech(allianceActor, allianceActorDonateTechAsk)
}

/*
功能: HandleReserveAllianceTerritory Actor 邮箱回调：校验并增减联盟领地配额
*/
func (allianceService *AllianceService) HandleReserveAllianceTerritory(allianceActor *allianceactor.AllianceActor, allianceActorReserveTerritoryAsk *rpcpb.AllianceActorReserveTerritoryAsk) (*rpcpb.AllianceActorReserveTerritoryAnswer, error) {
	return allianceService.allianceManager.HandleReserveAllianceTerritory(allianceActor, allianceActorReserveTerritoryAsk)
}

/*
功能: HandleSyncAllianceMemberState Actor 邮箱回调：同步成员当前所在服与战力
*/
func (allianceService *AllianceService) HandleSyncAllianceMemberState(allianceActor *allianceactor.AllianceActor, allianceActorUpdateMemberAsk *rpcpb.AllianceActorUpdateMemberAsk) (*rpcpb.AllianceActorUpdateMemberAnswer, error) {
	return allianceService.allianceManager.HandleSyncAllianceMemberState(allianceActor, allianceActorUpdateMemberAsk)
}

/*
功能: HandleQueryPlayerAllianceInfo Actor 邮箱回调：查询玩家所属联盟与成员分布
*/
func (allianceService *AllianceService) HandleQueryPlayerAllianceInfo(allianceActor *allianceactor.AllianceActor, allianceActorGetPlayerInfoAsk *rpcpb.AllianceActorGetPlayerInfoAsk) (*rpcpb.AllianceActorGetPlayerInfoAnswer, error) {
	return allianceService.allianceManager.HandleQueryPlayerAllianceInfo(allianceActor, allianceActorGetPlayerInfoAsk)
}

/*
功能: HandleShutdownAlliance Actor 邮箱回调：停服持久化并关闭单联盟 Actor
*/
func (allianceService *AllianceService) HandleShutdownAlliance(allianceActor *allianceactor.AllianceActor, _ *rpcpb.AllianceActorShutdownAsk) (*rpcpb.AllianceActorShutdownAnswer, error) {
	return allianceService.allianceManager.HandleShutdownAlliance(allianceActor)
}

/*
功能: resolveAllianceID 解析目标联盟ID（未传时按区服与玩家ID反查）
*/
func (allianceService *AllianceService) resolveAllianceID(sectorID int32, allianceID int64, playerID int64) int64 {
	if allianceID > 0 {
		return allianceID
	}
	if playerID > 0 {
		return allianceService.allianceMgrService.CallAllianceMgrActorLookupPlayer(sectorID, playerID)
	}
	return 0
}

/*
功能: CallAllianceActorGetDetail 同步调用 AllianceActor 查询单联盟完整详情
*/
func (allianceService *AllianceService) CallAllianceActorGetDetail(allianceRpcDetailAsk *rpcpb.AllianceRpcDetailAsk) (*rpcpb.AllianceRpcDetailAnswer, error) {
	// 1. 解析目标联盟ID（未传入时按区服与玩家ID反查）
	allianceID := allianceService.resolveAllianceID(allianceRpcDetailAsk.GetSectorId(), allianceRpcDetailAsk.GetAllianceId(), allianceRpcDetailAsk.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcDetailAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 投递至单联盟 Actor 查询完整详情并返回
	allianceActorGetDetailAnswer, err := actor.CallProto[*rpcpb.AllianceActorGetDetailAnswer](
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorGetDetailAsk{},
	)
	if err != nil || allianceActorGetDetailAnswer == nil {
		return &rpcpb.AllianceRpcDetailAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcDetailAnswer{ErrorCode: allianceActorGetDetailAnswer.GetErrorCode(), PayloadRaw: allianceActorGetDetailAnswer.GetPayloadRaw()}, nil
}

/*
功能: CallAllianceActorInitNew 同步调用 AllianceMgrActor 占名发号并调用 AllianceActor 初始化本服新联盟
*/
func (allianceService *AllianceService) CallAllianceActorInitNew(allianceRpcCreateAsk *rpcpb.AllianceRpcCreateAsk) (*rpcpb.AllianceRpcCreateAnswer, error) {
	// 1. 通过区服联盟管理服务校验重名并预占新联盟ID
	allianceID, name, tag, errorCode := allianceService.allianceMgrService.CallAllianceMgrActorCreate(allianceRpcCreateAsk)
	if errorCode != int32(clientpb.ErrorCode_ERROR_CODE_OK) {
		return &rpcpb.AllianceRpcCreateAnswer{ErrorCode: errorCode}, nil
	}

	// 2. 初始化单联盟 AllianceActor 状态并落库
	allianceActorInitNewAnswer, err := actor.CallProto[*rpcpb.AllianceActorInitNewAnswer](
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorInitNewAsk{
			AllianceId:      allianceID,
			SectorId:        allianceRpcCreateAsk.GetSectorId(),
			CurrentServerId: allianceRpcCreateAsk.GetCurrentServerId(),
			PlayerId:        allianceRpcCreateAsk.GetPlayerId(),
			Nickname:        allianceRpcCreateAsk.GetNickname(),
			Power:           allianceRpcCreateAsk.GetPower(),
			Name:            name,
			Tag:             tag,
			Notice:          allianceRpcCreateAsk.GetNotice(),
		},
	)
	if err != nil || allianceActorInitNewAnswer == nil || !allianceActorInitNewAnswer.GetOk() {
		return &rpcpb.AllianceRpcCreateAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}

	// 3. 组装建盟成功响应与初始科技等级返回
	return &rpcpb.AllianceRpcCreateAnswer{
		ErrorCode:   int32(clientpb.ErrorCode_ERROR_CODE_OK),
		AllianceId:  allianceID,
		AllianceTag: tag,
		TechLevels:  map[int32]int32{301: 0, 302: 0, 303: 0},
		PayloadRaw:  allianceActorInitNewAnswer.GetPayloadRaw(),
	}, nil
}

/*
功能: CallAllianceActorApply 同步调用 AllianceActor 提交入盟申请
*/
func (allianceService *AllianceService) CallAllianceActorApply(allianceRpcApplyAsk *rpcpb.AllianceRpcApplyAsk) (*rpcpb.AllianceRpcApplyAnswer, error) {
	// 1. 校验玩家在本服尚未加入任何联盟
	if allianceService.allianceMgrService.CallAllianceMgrActorLookupPlayer(allianceRpcApplyAsk.GetSectorId(), allianceRpcApplyAsk.GetPlayerId()) > 0 {
		return &rpcpb.AllianceRpcApplyAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_ALREADY_IN)}, nil
	}

	// 2. 向目标联盟 Actor 提交入盟申请并返回结果
	allianceActorApplyAnswer, err := actor.CallProto[*rpcpb.AllianceActorApplyAnswer](
		allianceactor.AllianceActorID{AllianceID: allianceRpcApplyAsk.GetAllianceId()},
		&rpcpb.AllianceActorApplyAsk{
			SectorId:        allianceRpcApplyAsk.GetSectorId(),
			CurrentServerId: allianceRpcApplyAsk.GetCurrentServerId(),
			PlayerId:        allianceRpcApplyAsk.GetPlayerId(),
			Nickname:        allianceRpcApplyAsk.GetNickname(),
			Power:           allianceRpcApplyAsk.GetPower(),
			Message:         allianceRpcApplyAsk.GetMessage(),
		},
	)
	if err != nil || allianceActorApplyAnswer == nil {
		return &rpcpb.AllianceRpcApplyAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcApplyAnswer{ErrorCode: allianceActorApplyAnswer.GetErrorCode()}, nil
}

/*
功能: CallAllianceActorApprove 同步调用 AllianceActor 审批入盟申请
*/
func (allianceService *AllianceService) CallAllianceActorApprove(allianceRpcApproveAsk *rpcpb.AllianceRpcApproveAsk) (*rpcpb.AllianceRpcApproveAnswer, error) {
	// 1. 解析审批官所属联盟ID
	allianceID := allianceService.resolveAllianceID(allianceRpcApproveAsk.GetSectorId(), allianceRpcApproveAsk.GetAllianceId(), allianceRpcApproveAsk.GetOperatorPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcApproveAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 转发审批指令至单联盟 Actor 并返回最新详情
	allianceActorApproveAnswer, err := actor.CallProto[*rpcpb.AllianceActorApproveAnswer](
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorApproveAsk{
			OperatorId:  allianceRpcApproveAsk.GetOperatorPlayerId(),
			ApplicantId: allianceRpcApproveAsk.GetApplicantPlayerId(),
			Approve:     allianceRpcApproveAsk.GetApprove(),
		},
	)
	if err != nil || allianceActorApproveAnswer == nil {
		return &rpcpb.AllianceRpcApproveAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcApproveAnswer{ErrorCode: allianceActorApproveAnswer.GetErrorCode(), PayloadRaw: allianceActorApproveAnswer.GetPayloadRaw()}, nil
}

/*
功能: CallAllianceActorLeaveOrKick 同步调用 AllianceActor 执行主动退盟或踢出成员
*/
func (allianceService *AllianceService) CallAllianceActorLeaveOrKick(allianceRpcLeaveKickAsk *rpcpb.AllianceRpcLeaveKickAsk) (*rpcpb.AllianceRpcLeaveKickAnswer, error) {
	// 1. 解析操作者所属联盟ID
	allianceID := allianceService.resolveAllianceID(allianceRpcLeaveKickAsk.GetSectorId(), allianceRpcLeaveKickAsk.GetAllianceId(), allianceRpcLeaveKickAsk.GetOperatorPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcLeaveKickAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 转发退盟或踢人请求至单联盟 Actor 并返回结果
	allianceActorLeaveOrKickAnswer, err := actor.CallProto[*rpcpb.AllianceActorLeaveOrKickAnswer](
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorLeaveOrKickAsk{
			OperatorId: allianceRpcLeaveKickAsk.GetOperatorPlayerId(),
			TargetId:   allianceRpcLeaveKickAsk.GetTargetPlayerId(),
		},
	)
	if err != nil || allianceActorLeaveOrKickAnswer == nil {
		return &rpcpb.AllianceRpcLeaveKickAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcLeaveKickAnswer{ErrorCode: allianceActorLeaveOrKickAnswer.GetErrorCode()}, nil
}

/*
功能: CallAllianceActorSetRank 同步调用 AllianceActor 调整成员职级或官职
*/
func (allianceService *AllianceService) CallAllianceActorSetRank(allianceRpcSetRankAsk *rpcpb.AllianceRpcSetRankAsk) (*rpcpb.AllianceRpcSetRankAnswer, error) {
	// 1. 解析操作者所属联盟ID
	allianceID := allianceService.resolveAllianceID(allianceRpcSetRankAsk.GetSectorId(), allianceRpcSetRankAsk.GetAllianceId(), allianceRpcSetRankAsk.GetOperatorPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcSetRankAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 转发职级或官职调整请求至单联盟 Actor 并返回结果
	allianceActorSetRankAnswer, err := actor.CallProto[*rpcpb.AllianceActorSetRankAnswer](
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorSetRankAsk{
			OperatorId:   allianceRpcSetRankAsk.GetOperatorPlayerId(),
			TargetId:     allianceRpcSetRankAsk.GetTargetPlayerId(),
			Rank:         allianceRpcSetRankAsk.GetRank(),
			OfficialType: allianceRpcSetRankAsk.GetOfficialType(),
		},
	)
	if err != nil || allianceActorSetRankAnswer == nil {
		return &rpcpb.AllianceRpcSetRankAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcSetRankAnswer{ErrorCode: allianceActorSetRankAnswer.GetErrorCode(), PayloadRaw: allianceActorSetRankAnswer.GetPayloadRaw()}, nil
}

/*
功能: CallAllianceActorListHelp 同步调用 AllianceActor 查询盟友待帮助队列列表
*/
func (allianceService *AllianceService) CallAllianceActorListHelp(allianceRpcHelpListAsk *rpcpb.AllianceRpcHelpListAsk) (*rpcpb.AllianceRpcHelpListAnswer, error) {
	// 1. 解析玩家所属联盟ID
	allianceID := allianceService.resolveAllianceID(allianceRpcHelpListAsk.GetSectorId(), allianceRpcHelpListAsk.GetAllianceId(), allianceRpcHelpListAsk.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcHelpListAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 投递至单联盟 Actor 查询可协助队列列表并返回
	allianceActorListHelpAnswer, err := actor.CallProto[*rpcpb.AllianceActorListHelpAnswer](
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorListHelpAsk{PlayerId: allianceRpcHelpListAsk.GetPlayerId()},
	)
	if err != nil || allianceActorListHelpAnswer == nil {
		return &rpcpb.AllianceRpcHelpListAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcHelpListAnswer{ErrorCode: allianceActorListHelpAnswer.GetErrorCode(), PayloadRaw: allianceActorListHelpAnswer.GetPayloadRaw()}, nil
}

/*
功能: CallAllianceActorRequestHelp 同步调用 AllianceActor 发布己方队列联盟求助
*/
func (allianceService *AllianceService) CallAllianceActorRequestHelp(allianceRpcHelpRequestAsk *rpcpb.AllianceRpcHelpRequestAsk) (*rpcpb.AllianceRpcHelpRequestAnswer, error) {
	// 1. 解析求助玩家所属联盟ID
	allianceID := allianceService.resolveAllianceID(allianceRpcHelpRequestAsk.GetSectorId(), allianceRpcHelpRequestAsk.GetAllianceId(), allianceRpcHelpRequestAsk.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcHelpRequestAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 转发队列求助请求至单联盟 Actor 并返回结果
	allianceActorRequestHelpAnswer, err := actor.CallProto[*rpcpb.AllianceActorRequestHelpAnswer](
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorRequestHelpAsk{
			PlayerId:        allianceRpcHelpRequestAsk.GetPlayerId(),
			Nickname:        allianceRpcHelpRequestAsk.GetNickname(),
			CurrentServerId: allianceRpcHelpRequestAsk.GetCurrentServerId(),
			QueueId:         allianceRpcHelpRequestAsk.GetQueueId(),
			QueueType:       allianceRpcHelpRequestAsk.GetQueueType(),
			MaxHelpCount:    allianceRpcHelpRequestAsk.GetMaxHelpCount(),
		},
	)
	if err != nil || allianceActorRequestHelpAnswer == nil {
		return &rpcpb.AllianceRpcHelpRequestAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcHelpRequestAnswer{ErrorCode: allianceActorRequestHelpAnswer.GetErrorCode()}, nil
}

/*
功能: CallAllianceActorClickHelpAll 同步调用 AllianceActor 一键帮助全部盟友并主动推送减时
*/
func (allianceService *AllianceService) CallAllianceActorClickHelpAll(allianceRpcHelpClickAsk *rpcpb.AllianceRpcHelpClickAsk) (*rpcpb.AllianceRpcHelpClickAnswer, error) {
	// 1. 解析施助者所属联盟ID
	allianceID := allianceService.resolveAllianceID(allianceRpcHelpClickAsk.GetSectorId(), allianceRpcHelpClickAsk.GetAllianceId(), allianceRpcHelpClickAsk.GetHelperId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcHelpClickAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 转发一键帮助指令至单联盟 Actor 并返回协助次数
	allianceActorClickHelpAllAnswer, err := actor.CallProto[*rpcpb.AllianceActorClickHelpAllAnswer](
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorClickHelpAllAsk{
			HelperId:   allianceRpcHelpClickAsk.GetHelperId(),
			HelperName: allianceRpcHelpClickAsk.GetHelperName(),
		},
	)
	if err != nil || allianceActorClickHelpAllAnswer == nil {
		return &rpcpb.AllianceRpcHelpClickAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcHelpClickAnswer{ErrorCode: allianceActorClickHelpAllAnswer.GetErrorCode(), HelpedCount: allianceActorClickHelpAllAnswer.GetHelpedCount()}, nil
}

/*
功能: CallAllianceActorDonateTech 同步调用 AllianceActor 执行联盟科技捐献并在升级时推送全盟在线成员
*/
func (allianceService *AllianceService) CallAllianceActorDonateTech(allianceRpcTechDonateAsk *rpcpb.AllianceRpcTechDonateAsk) (*rpcpb.AllianceRpcTechDonateAnswer, error) {
	// 1. 解析捐献玩家所属联盟ID
	allianceID := allianceService.resolveAllianceID(allianceRpcTechDonateAsk.GetSectorId(), allianceRpcTechDonateAsk.GetAllianceId(), allianceRpcTechDonateAsk.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcTechDonateAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 转发科技捐献请求至单联盟 Actor 并返回最新科技进度
	allianceActorDonateTechAnswer, err := actor.CallProto[*rpcpb.AllianceActorDonateTechAnswer](
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorDonateTechAsk{
			PlayerId: allianceRpcTechDonateAsk.GetPlayerId(),
			TechId:   allianceRpcTechDonateAsk.GetTechId(),
			ExpGain:  allianceRpcTechDonateAsk.GetExpGain(),
		},
	)
	if err != nil || allianceActorDonateTechAnswer == nil {
		return &rpcpb.AllianceRpcTechDonateAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcTechDonateAnswer{
		ErrorCode:  allianceActorDonateTechAnswer.GetErrorCode(),
		TechLevels: allianceActorDonateTechAnswer.GetTechLevels(),
		TechExp:    allianceActorDonateTechAnswer.GetTechExp(),
		LeveledUp:  allianceActorDonateTechAnswer.GetLeveledUp(),
	}, nil
}

/*
功能: CallAllianceActorReserveTerritory 同步调用 AllianceActor 校验并增减联盟领地旗帜或要塞配额
*/
func (allianceService *AllianceService) CallAllianceActorReserveTerritory(allianceRpcReserveTerritoryAsk *rpcpb.AllianceRpcReserveTerritoryAsk) (*rpcpb.AllianceRpcReserveTerritoryAnswer, error) {
	// 1. 解析玩家所属联盟ID
	allianceID := allianceService.resolveAllianceID(allianceRpcReserveTerritoryAsk.GetSectorId(), allianceRpcReserveTerritoryAsk.GetAllianceId(), allianceRpcReserveTerritoryAsk.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcReserveTerritoryAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 转发领地配额变更请求至单联盟 Actor 并返回最新配额
	allianceActorReserveTerritoryAnswer, err := actor.CallProto[*rpcpb.AllianceActorReserveTerritoryAnswer](
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorReserveTerritoryAsk{
			PlayerId: allianceRpcReserveTerritoryAsk.GetPlayerId(),
			Delta:    allianceRpcReserveTerritoryAsk.GetDelta(),
		},
	)
	if err != nil || allianceActorReserveTerritoryAnswer == nil {
		return &rpcpb.AllianceRpcReserveTerritoryAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcReserveTerritoryAnswer{
		ErrorCode:      allianceActorReserveTerritoryAnswer.GetErrorCode(),
		TerritoryCount: allianceActorReserveTerritoryAnswer.GetTerritoryCount(),
		TerritoryLimit: allianceActorReserveTerritoryAnswer.GetTerritoryLimit(),
	}, nil
}

/*
功能: CallAllianceActorUpdateMemberServer 同步调用 AllianceActor 更新联盟成员当前所在游戏服、在线状态与战力
*/
func (allianceService *AllianceService) CallAllianceActorUpdateMemberServer(allianceRpcUpdateMemberServerAsk *rpcpb.AllianceRpcUpdateMemberServerAsk) (*rpcpb.AllianceRpcUpdateMemberServerAnswer, error) {
	// 1. 解析成员所属联盟ID
	allianceID := allianceService.resolveAllianceID(allianceRpcUpdateMemberServerAsk.GetSectorId(), allianceRpcUpdateMemberServerAsk.GetAllianceId(), allianceRpcUpdateMemberServerAsk.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcUpdateMemberServerAnswer{Ok: false}, nil
	}

	// 2. 投递成员所在服、在线状态与战力更新至单联盟 Actor
	allianceActorUpdateMemberAnswer, err := actor.CallProto[*rpcpb.AllianceActorUpdateMemberAnswer](
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorUpdateMemberAsk{
			PlayerId:        allianceRpcUpdateMemberServerAsk.GetPlayerId(),
			CurrentServerId: allianceRpcUpdateMemberServerAsk.GetCurrentServerId(),
			Online:          allianceRpcUpdateMemberServerAsk.GetOnline(),
			Power:           allianceRpcUpdateMemberServerAsk.GetPower(),
			Nickname:        allianceRpcUpdateMemberServerAsk.GetNickname(),
		},
	)
	if err != nil || allianceActorUpdateMemberAnswer == nil {
		return &rpcpb.AllianceRpcUpdateMemberServerAnswer{Ok: false}, nil
	}
	return &rpcpb.AllianceRpcUpdateMemberServerAnswer{Ok: allianceActorUpdateMemberAnswer.GetOk()}, nil
}

/*
功能: CallAllianceActorGetPlayerInfo 同步调用 AllianceActor 查询玩家所属联盟简要信息、科技等级与全盟成员分布
*/
func (allianceService *AllianceService) CallAllianceActorGetPlayerInfo(allianceRpcGetPlayerAllianceAsk *rpcpb.AllianceRpcGetPlayerAllianceAsk) (*rpcpb.AllianceRpcGetPlayerAllianceAnswer, error) {
	// 1. 通过区服索引反查玩家所属联盟ID
	allianceID := allianceService.allianceMgrService.CallAllianceMgrActorLookupPlayer(allianceRpcGetPlayerAllianceAsk.GetSectorId(), allianceRpcGetPlayerAllianceAsk.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcGetPlayerAllianceAnswer{}, nil
	}

	// 2. 向单联盟 Actor 查询成员分布并反序列化响应
	allianceActorGetPlayerInfoAnswer, err := actor.CallProto[*rpcpb.AllianceActorGetPlayerInfoAnswer](
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorGetPlayerInfoAsk{PlayerId: allianceRpcGetPlayerAllianceAsk.GetPlayerId()},
	)
	if err != nil || allianceActorGetPlayerInfoAnswer == nil || !allianceActorGetPlayerInfoAnswer.GetOk() {
		return &rpcpb.AllianceRpcGetPlayerAllianceAnswer{}, nil
	}
	var allianceRpcGetPlayerAllianceAnswer rpcpb.AllianceRpcGetPlayerAllianceAnswer
	_ = proto.Unmarshal(allianceActorGetPlayerInfoAnswer.GetPayloadRaw(), &allianceRpcGetPlayerAllianceAnswer)
	return &allianceRpcGetPlayerAllianceAnswer, nil
}
