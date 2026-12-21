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
	actorManager       *actor.ActorManager             `inject:""` //向单联盟 AllianceActor 投递与调用邮箱消息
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
	return actor.FinalizeProtoWith[allianceactor.AllianceActorID](allianceService.actorManager, &rpcpb.AllianceActorShutdownAsk{})
}

/*
功能: HandleInitNewAlliance Actor 邮箱回调：初始化新建联盟
*/
func (allianceService *AllianceService) HandleInitNewAlliance(allianceActor *allianceactor.AllianceActor, ask *rpcpb.AllianceActorInitNewAsk) (*rpcpb.AllianceActorInitNewAnswer, error) {
	return allianceService.allianceManager.HandleInitNewAlliance(allianceActor, ask)
}

/*
功能: HandleQueryAllianceDetail Actor 邮箱回调：查询联盟完整详情
*/
func (allianceService *AllianceService) HandleQueryAllianceDetail(allianceActor *allianceactor.AllianceActor, ask *rpcpb.AllianceActorGetDetailAsk) (*rpcpb.AllianceActorGetDetailAnswer, error) {
	return allianceService.allianceManager.HandleQueryAllianceDetail(allianceActor, ask)
}

/*
功能: HandleSubmitAllianceApply Actor 邮箱回调：提交入盟申请
*/
func (allianceService *AllianceService) HandleSubmitAllianceApply(allianceActor *allianceactor.AllianceActor, ask *rpcpb.AllianceActorApplyAsk) (*rpcpb.AllianceActorApplyAnswer, error) {
	return allianceService.allianceManager.HandleSubmitAllianceApply(allianceActor, ask)
}

/*
功能: HandleReviewAllianceApply Actor 邮箱回调：审批入盟申请
*/
func (allianceService *AllianceService) HandleReviewAllianceApply(allianceActor *allianceactor.AllianceActor, ask *rpcpb.AllianceActorApproveAsk) (*rpcpb.AllianceActorApproveAnswer, error) {
	return allianceService.allianceManager.HandleReviewAllianceApply(allianceActor, ask)
}

/*
功能: HandleLeaveOrKickMember Actor 邮箱回调：主动退盟或踢出成员
*/
func (allianceService *AllianceService) HandleLeaveOrKickMember(allianceActor *allianceactor.AllianceActor, ask *rpcpb.AllianceActorLeaveOrKickAsk) (*rpcpb.AllianceActorLeaveOrKickAnswer, error) {
	return allianceService.allianceManager.HandleLeaveOrKickMember(allianceActor, ask)
}

/*
功能: HandleChangeMemberRank Actor 邮箱回调：调整成员职级与官职
*/
func (allianceService *AllianceService) HandleChangeMemberRank(allianceActor *allianceactor.AllianceActor, ask *rpcpb.AllianceActorSetRankAsk) (*rpcpb.AllianceActorSetRankAnswer, error) {
	return allianceService.allianceManager.HandleChangeMemberRank(allianceActor, ask)
}

/*
功能: HandleQueryAllianceHelpList Actor 邮箱回调：查询盟友待帮助队列列表
*/
func (allianceService *AllianceService) HandleQueryAllianceHelpList(allianceActor *allianceactor.AllianceActor, ask *rpcpb.AllianceActorListHelpAsk) (*rpcpb.AllianceActorListHelpAnswer, error) {
	return allianceService.allianceManager.HandleQueryAllianceHelpList(allianceActor, ask)
}

/*
功能: HandleSubmitAllianceHelp Actor 邮箱回调：发起队列联盟求助
*/
func (allianceService *AllianceService) HandleSubmitAllianceHelp(allianceActor *allianceactor.AllianceActor, ask *rpcpb.AllianceActorRequestHelpAsk) (*rpcpb.AllianceActorRequestHelpAnswer, error) {
	return allianceService.allianceManager.HandleSubmitAllianceHelp(allianceActor, ask)
}

/*
功能: HandleHelpAllAllianceMembers Actor 邮箱回调：一键帮助全部盟友
*/
func (allianceService *AllianceService) HandleHelpAllAllianceMembers(allianceActor *allianceactor.AllianceActor, ask *rpcpb.AllianceActorClickHelpAllAsk) (*rpcpb.AllianceActorClickHelpAllAnswer, error) {
	return allianceService.allianceManager.HandleHelpAllAllianceMembers(allianceActor, ask)
}

/*
功能: HandleDonateAllianceTech Actor 邮箱回调：捐献联盟科技
*/
func (allianceService *AllianceService) HandleDonateAllianceTech(allianceActor *allianceactor.AllianceActor, ask *rpcpb.AllianceActorDonateTechAsk) (*rpcpb.AllianceActorDonateTechAnswer, error) {
	return allianceService.allianceManager.HandleDonateAllianceTech(allianceActor, ask)
}

/*
功能: HandleReserveAllianceTerritory Actor 邮箱回调：校验并增减联盟领地配额
*/
func (allianceService *AllianceService) HandleReserveAllianceTerritory(allianceActor *allianceactor.AllianceActor, ask *rpcpb.AllianceActorReserveTerritoryAsk) (*rpcpb.AllianceActorReserveTerritoryAnswer, error) {
	return allianceService.allianceManager.HandleReserveAllianceTerritory(allianceActor, ask)
}

/*
功能: HandleSyncAllianceMemberState Actor 邮箱回调：同步成员当前所在服与战力
*/
func (allianceService *AllianceService) HandleSyncAllianceMemberState(allianceActor *allianceactor.AllianceActor, ask *rpcpb.AllianceActorUpdateMemberAsk) (*rpcpb.AllianceActorUpdateMemberAnswer, error) {
	return allianceService.allianceManager.HandleSyncAllianceMemberState(allianceActor, ask)
}

/*
功能: HandleQueryPlayerAllianceInfo Actor 邮箱回调：查询玩家所属联盟与成员分布
*/
func (allianceService *AllianceService) HandleQueryPlayerAllianceInfo(allianceActor *allianceactor.AllianceActor, ask *rpcpb.AllianceActorGetPlayerInfoAsk) (*rpcpb.AllianceActorGetPlayerInfoAnswer, error) {
	return allianceService.allianceManager.HandleQueryPlayerAllianceInfo(allianceActor, ask)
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
		return allianceService.allianceMgrService.LookupPlayerAllianceID(sectorID, playerID)
	}
	return 0
}

/*
功能: HandleGetAllianceDetail 查询单联盟完整详情
*/
func (allianceService *AllianceService) HandleGetAllianceDetail(req *rpcpb.AllianceRpcDetailAsk) (*rpcpb.AllianceRpcDetailAnswer, error) {
	allianceID := allianceService.resolveAllianceID(req.GetSectorId(), req.GetAllianceId(), req.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcDetailAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorGetDetailAnswer](
		allianceService.actorManager,
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorGetDetailAsk{},
	)
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcDetailAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcDetailAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayloadRaw()}, nil
}

/*
功能: HandleCreateAlliance 创建本服新联盟（先经 AllianceMgrService 占名发号，再初始化 AllianceActor 落库）
*/
func (allianceService *AllianceService) HandleCreateAlliance(req *rpcpb.AllianceRpcCreateAsk) (*rpcpb.AllianceRpcCreateAnswer, error) {
	allianceID, name, tag, errCode := allianceService.allianceMgrService.ReserveCreateAlliance(req)
	if errCode != int32(clientpb.ErrorCode_ERROR_CODE_OK) {
		return &rpcpb.AllianceRpcCreateAnswer{ErrorCode: errCode}, nil
	}

	actAns, err := actor.CallProtoWith[*rpcpb.AllianceActorInitNewAnswer](
		allianceService.actorManager,
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorInitNewAsk{
			AllianceId:      allianceID,
			SectorId:        req.GetSectorId(),
			CurrentServerId: req.GetCurrentServerId(),
			PlayerId:        req.GetPlayerId(),
			Nickname:        req.GetNickname(),
			Power:           req.GetPower(),
			Name:            name,
			Tag:             tag,
			Notice:          req.GetNotice(),
		},
	)
	if err != nil || actAns == nil || !actAns.GetOk() {
		return &rpcpb.AllianceRpcCreateAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.AllianceRpcCreateAnswer{
		ErrorCode:   int32(clientpb.ErrorCode_ERROR_CODE_OK),
		AllianceId:  allianceID,
		AllianceTag: tag,
		TechLevels:  map[int32]int32{301: 0, 302: 0, 303: 0},
		PayloadRaw:  actAns.GetPayloadRaw(),
	}, nil
}

/*
功能: HandleApplyAlliance 申请加入指定联盟
*/
func (allianceService *AllianceService) HandleApplyAlliance(req *rpcpb.AllianceRpcApplyAsk) (*rpcpb.AllianceRpcApplyAnswer, error) {
	if allianceService.allianceMgrService.LookupPlayerAllianceID(req.GetSectorId(), req.GetPlayerId()) > 0 {
		return &rpcpb.AllianceRpcApplyAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_ALREADY_IN)}, nil
	}
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorApplyAnswer](
		allianceService.actorManager,
		allianceactor.AllianceActorID{AllianceID: req.GetAllianceId()},
		&rpcpb.AllianceActorApplyAsk{
			SectorId:        req.GetSectorId(),
			CurrentServerId: req.GetCurrentServerId(),
			PlayerId:        req.GetPlayerId(),
			Nickname:        req.GetNickname(),
			Power:           req.GetPower(),
			Message:         req.GetMessage(),
		},
	)
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcApplyAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcApplyAnswer{ErrorCode: ans.GetErrorCode()}, nil
}

/*
功能: HandleApproveApply 审批入盟申请
*/
func (allianceService *AllianceService) HandleApproveApply(req *rpcpb.AllianceRpcApproveAsk) (*rpcpb.AllianceRpcApproveAnswer, error) {
	allianceID := allianceService.resolveAllianceID(req.GetSectorId(), req.GetAllianceId(), req.GetOperatorPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcApproveAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorApproveAnswer](
		allianceService.actorManager,
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorApproveAsk{
			OperatorId:  req.GetOperatorPlayerId(),
			ApplicantId: req.GetApplicantPlayerId(),
			Approve:     req.GetApprove(),
		},
	)
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcApproveAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcApproveAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayloadRaw()}, nil
}

/*
功能: HandleLeaveOrKick 主动退盟或踢出成员
*/
func (allianceService *AllianceService) HandleLeaveOrKick(req *rpcpb.AllianceRpcLeaveKickAsk) (*rpcpb.AllianceRpcLeaveKickAnswer, error) {
	allianceID := allianceService.resolveAllianceID(req.GetSectorId(), req.GetAllianceId(), req.GetOperatorPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcLeaveKickAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorLeaveOrKickAnswer](
		allianceService.actorManager,
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorLeaveOrKickAsk{
			OperatorId: req.GetOperatorPlayerId(),
			TargetId:   req.GetTargetPlayerId(),
		},
	)
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcLeaveKickAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcLeaveKickAnswer{ErrorCode: ans.GetErrorCode()}, nil
}

/*
功能: HandleSetMemberRank 调整成员职级或官职
*/
func (allianceService *AllianceService) HandleSetMemberRank(req *rpcpb.AllianceRpcSetRankAsk) (*rpcpb.AllianceRpcSetRankAnswer, error) {
	allianceID := allianceService.resolveAllianceID(req.GetSectorId(), req.GetAllianceId(), req.GetOperatorPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcSetRankAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorSetRankAnswer](
		allianceService.actorManager,
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorSetRankAsk{
			OperatorId:   req.GetOperatorPlayerId(),
			TargetId:     req.GetTargetPlayerId(),
			Rank:         req.GetRank(),
			OfficialType: req.GetOfficialType(),
		},
	)
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcSetRankAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcSetRankAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayloadRaw()}, nil
}

/*
功能: HandleListHelp 查询盟友待帮助队列列表
*/
func (allianceService *AllianceService) HandleListHelp(req *rpcpb.AllianceRpcHelpListAsk) (*rpcpb.AllianceRpcHelpListAnswer, error) {
	allianceID := allianceService.resolveAllianceID(req.GetSectorId(), req.GetAllianceId(), req.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcHelpListAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorListHelpAnswer](
		allianceService.actorManager,
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorListHelpAsk{PlayerId: req.GetPlayerId()},
	)
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcHelpListAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcHelpListAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayloadRaw()}, nil
}

/*
功能: HandleRequestHelp 发布己方队列联盟求助
*/
func (allianceService *AllianceService) HandleRequestHelp(req *rpcpb.AllianceRpcHelpRequestAsk) (*rpcpb.AllianceRpcHelpRequestAnswer, error) {
	allianceID := allianceService.resolveAllianceID(req.GetSectorId(), req.GetAllianceId(), req.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcHelpRequestAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorRequestHelpAnswer](
		allianceService.actorManager,
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorRequestHelpAsk{
			PlayerId:        req.GetPlayerId(),
			Nickname:        req.GetNickname(),
			CurrentServerId: req.GetCurrentServerId(),
			QueueId:         req.GetQueueId(),
			QueueType:       req.GetQueueType(),
			MaxHelpCount:    req.GetMaxHelpCount(),
		},
	)
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcHelpRequestAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcHelpRequestAnswer{ErrorCode: ans.GetErrorCode()}, nil
}

/*
功能: HandleClickHelpAll 一键帮助全部盟友并主动推送减时
*/
func (allianceService *AllianceService) HandleClickHelpAll(req *rpcpb.AllianceRpcHelpClickAsk) (*rpcpb.AllianceRpcHelpClickAnswer, error) {
	allianceID := allianceService.resolveAllianceID(req.GetSectorId(), req.GetAllianceId(), req.GetHelperId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcHelpClickAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorClickHelpAllAnswer](
		allianceService.actorManager,
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorClickHelpAllAsk{
			HelperId:   req.GetHelperId(),
			HelperName: req.GetHelperName(),
		},
	)
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcHelpClickAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcHelpClickAnswer{ErrorCode: ans.GetErrorCode(), HelpedCount: ans.GetHelpedCount()}, nil
}

/*
功能: HandleDonateTech 联盟科技捐献并在升级时推送全盟在线成员
*/
func (allianceService *AllianceService) HandleDonateTech(req *rpcpb.AllianceRpcTechDonateAsk) (*rpcpb.AllianceRpcTechDonateAnswer, error) {
	allianceID := allianceService.resolveAllianceID(req.GetSectorId(), req.GetAllianceId(), req.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcTechDonateAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorDonateTechAnswer](
		allianceService.actorManager,
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorDonateTechAsk{
			PlayerId: req.GetPlayerId(),
			TechId:   req.GetTechId(),
			ExpGain:  req.GetExpGain(),
		},
	)
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcTechDonateAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcTechDonateAnswer{
		ErrorCode:  ans.GetErrorCode(),
		TechLevels: ans.GetTechLevels(),
		TechExp:    ans.GetTechExp(),
		LeveledUp:  ans.GetLeveledUp(),
	}, nil
}

/*
功能: HandleReserveTerritory 校验并增减联盟领地旗帜或要塞配额
*/
func (allianceService *AllianceService) HandleReserveTerritory(req *rpcpb.AllianceRpcReserveTerritoryAsk) (*rpcpb.AllianceRpcReserveTerritoryAnswer, error) {
	allianceID := allianceService.resolveAllianceID(req.GetSectorId(), req.GetAllianceId(), req.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcReserveTerritoryAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorReserveTerritoryAnswer](
		allianceService.actorManager,
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorReserveTerritoryAsk{
			PlayerId: req.GetPlayerId(),
			Delta:    req.GetDelta(),
		},
	)
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcReserveTerritoryAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcReserveTerritoryAnswer{
		ErrorCode:      ans.GetErrorCode(),
		TerritoryCount: ans.GetTerritoryCount(),
		TerritoryLimit: ans.GetTerritoryLimit(),
	}, nil
}

/*
功能: HandleUpdateMemberServer 同步联盟成员当前所在游戏服、在线状态与战力
*/
func (allianceService *AllianceService) HandleUpdateMemberServer(req *rpcpb.AllianceRpcUpdateMemberServerAsk) (*rpcpb.AllianceRpcUpdateMemberServerAnswer, error) {
	allianceID := allianceService.resolveAllianceID(req.GetSectorId(), req.GetAllianceId(), req.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcUpdateMemberServerAnswer{Ok: false}, nil
	}
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorUpdateMemberAnswer](
		allianceService.actorManager,
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorUpdateMemberAsk{
			PlayerId:        req.GetPlayerId(),
			CurrentServerId: req.GetCurrentServerId(),
			Online:          req.GetOnline(),
			Power:           req.GetPower(),
			Nickname:        req.GetNickname(),
		},
	)
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcUpdateMemberServerAnswer{Ok: false}, nil
	}
	return &rpcpb.AllianceRpcUpdateMemberServerAnswer{Ok: ans.GetOk()}, nil
}

/*
功能: HandleGetPlayerAlliance 查询玩家所属联盟简要信息、科技等级与全盟成员分布
*/
func (allianceService *AllianceService) HandleGetPlayerAlliance(req *rpcpb.AllianceRpcGetPlayerAllianceAsk) (*rpcpb.AllianceRpcGetPlayerAllianceAnswer, error) {
	allianceID := allianceService.allianceMgrService.LookupPlayerAllianceID(req.GetSectorId(), req.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcGetPlayerAllianceAnswer{}, nil
	}
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorGetPlayerInfoAnswer](
		allianceService.actorManager,
		allianceactor.AllianceActorID{AllianceID: allianceID},
		&rpcpb.AllianceActorGetPlayerInfoAsk{PlayerId: req.GetPlayerId()},
	)
	if err != nil || ans == nil || !ans.GetOk() {
		return &rpcpb.AllianceRpcGetPlayerAllianceAnswer{}, nil
	}
	var out rpcpb.AllianceRpcGetPlayerAllianceAnswer
	_ = proto.Unmarshal(ans.GetPayloadRaw(), &out)
	return &out, nil
}
