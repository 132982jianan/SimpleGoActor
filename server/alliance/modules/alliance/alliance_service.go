package alliance

import (
	"encoding/json"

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
功能: HandleAllianceOp Actor 邮箱回调：处理单联盟串行操作
*/
func (allianceService *AllianceService) HandleAllianceOp(allianceActor *allianceactor.AllianceActor, ask *rpcpb.AllianceActorOpAsk) (*rpcpb.AllianceActorOpAnswer, error) {
	return allianceService.allianceManager.HandleAllianceOp(allianceActor, ask)
}

/*
功能: HandleAllianceShutdown Actor 邮箱回调：停服持久化并关闭单联盟 Actor
*/
func (allianceService *AllianceService) HandleAllianceShutdown(allianceActor *allianceactor.AllianceActor, _ *rpcpb.AllianceActorShutdownAsk) (*rpcpb.AllianceActorShutdownAnswer, error) {
	return allianceService.allianceManager.HandleAllianceShutdown(allianceActor)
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
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorOpAnswer](allianceService.actorManager, allianceactor.AllianceActorID{AllianceID: allianceID}, &rpcpb.AllianceActorOpAsk{
		OpType: manager.ActOpGetDetail,
	})
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcDetailAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcDetailAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayload()}, nil
}

/*
功能: HandleCreateAlliance 创建本服新联盟（先经 AllianceMgrService 占名发号，再初始化 AllianceActor 落库）
*/
func (allianceService *AllianceService) HandleCreateAlliance(req *rpcpb.AllianceRpcCreateAsk) (*rpcpb.AllianceRpcCreateAnswer, error) {
	allianceID, name, tag, errCode := allianceService.allianceMgrService.ReserveCreateAlliance(req)
	if errCode != int32(clientpb.ErrorCode_ERROR_CODE_OK) {
		return &rpcpb.AllianceRpcCreateAnswer{ErrorCode: errCode}, nil
	}

	initPayload, _ := json.Marshal(map[string]any{
		"allianceId":      allianceID,
		"sectorId":        req.GetSectorId(),
		"currentServerId": req.GetCurrentServerId(),
		"playerId":        req.GetPlayerId(),
		"nickname":        req.GetNickname(),
		"power":           req.GetPower(),
		"name":            name,
		"tag":             tag,
		"notice":          req.GetNotice(),
	})
	actAns, err := actor.CallProtoWith[*rpcpb.AllianceActorOpAnswer](allianceService.actorManager, allianceactor.AllianceActorID{AllianceID: allianceID}, &rpcpb.AllianceActorOpAsk{
		OpType:  manager.ActOpInitNew,
		Payload: initPayload,
	})
	if err != nil || actAns == nil || !actAns.GetOk() {
		return &rpcpb.AllianceRpcCreateAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.AllianceRpcCreateAnswer{
		ErrorCode:   int32(clientpb.ErrorCode_ERROR_CODE_OK),
		AllianceId:  allianceID,
		AllianceTag: tag,
		TechLevels:  map[int32]int32{301: 0, 302: 0, 303: 0},
		PayloadRaw:  actAns.GetPayload(),
	}, nil
}

/*
功能: HandleApplyAlliance 申请加入指定联盟
*/
func (allianceService *AllianceService) HandleApplyAlliance(req *rpcpb.AllianceRpcApplyAsk) (*rpcpb.AllianceRpcApplyAnswer, error) {
	if allianceService.allianceMgrService.LookupPlayerAllianceID(req.GetSectorId(), req.GetPlayerId()) > 0 {
		return &rpcpb.AllianceRpcApplyAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_ALREADY_IN)}, nil
	}
	payload, _ := json.Marshal(map[string]any{
		"sectorId":        req.GetSectorId(),
		"currentServerId": req.GetCurrentServerId(),
		"playerId":        req.GetPlayerId(),
		"nickname":        req.GetNickname(),
		"power":           req.GetPower(),
		"message":         req.GetMessage(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorOpAnswer](allianceService.actorManager, allianceactor.AllianceActorID{AllianceID: req.GetAllianceId()}, &rpcpb.AllianceActorOpAsk{
		OpType:  manager.ActOpApply,
		Payload: payload,
	})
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
	payload, _ := json.Marshal(map[string]any{
		"operatorId":  req.GetOperatorPlayerId(),
		"applicantId": req.GetApplicantPlayerId(),
		"approve":     req.GetApprove(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorOpAnswer](allianceService.actorManager, allianceactor.AllianceActorID{AllianceID: allianceID}, &rpcpb.AllianceActorOpAsk{
		OpType:  manager.ActOpApprove,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcApproveAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcApproveAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayload()}, nil
}

/*
功能: HandleLeaveOrKick 主动退盟或踢出成员
*/
func (allianceService *AllianceService) HandleLeaveOrKick(req *rpcpb.AllianceRpcLeaveKickAsk) (*rpcpb.AllianceRpcLeaveKickAnswer, error) {
	allianceID := allianceService.resolveAllianceID(req.GetSectorId(), req.GetAllianceId(), req.GetOperatorPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcLeaveKickAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	payload, _ := json.Marshal(map[string]any{
		"operatorId": req.GetOperatorPlayerId(),
		"targetId":   req.GetTargetPlayerId(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorOpAnswer](allianceService.actorManager, allianceactor.AllianceActorID{AllianceID: allianceID}, &rpcpb.AllianceActorOpAsk{
		OpType:  manager.ActOpLeaveOrKick,
		Payload: payload,
	})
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
	payload, _ := json.Marshal(map[string]any{
		"operatorId":   req.GetOperatorPlayerId(),
		"targetId":     req.GetTargetPlayerId(),
		"rank":         req.GetRank(),
		"officialType": req.GetOfficialType(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorOpAnswer](allianceService.actorManager, allianceactor.AllianceActorID{AllianceID: allianceID}, &rpcpb.AllianceActorOpAsk{
		OpType:  manager.ActOpSetRank,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcSetRankAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcSetRankAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayload()}, nil
}

/*
功能: HandleListHelp 查询盟友待帮助队列列表
*/
func (allianceService *AllianceService) HandleListHelp(req *rpcpb.AllianceRpcHelpListAsk) (*rpcpb.AllianceRpcHelpListAnswer, error) {
	allianceID := allianceService.resolveAllianceID(req.GetSectorId(), req.GetAllianceId(), req.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcHelpListAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	payload, _ := json.Marshal(map[string]any{"playerId": req.GetPlayerId()})
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorOpAnswer](allianceService.actorManager, allianceactor.AllianceActorID{AllianceID: allianceID}, &rpcpb.AllianceActorOpAsk{
		OpType:  manager.ActOpListHelp,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcHelpListAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	return &rpcpb.AllianceRpcHelpListAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayload()}, nil
}

/*
功能: HandleRequestHelp 发布己方队列联盟求助
*/
func (allianceService *AllianceService) HandleRequestHelp(req *rpcpb.AllianceRpcHelpRequestAsk) (*rpcpb.AllianceRpcHelpRequestAnswer, error) {
	allianceID := allianceService.resolveAllianceID(req.GetSectorId(), req.GetAllianceId(), req.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcHelpRequestAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	payload, _ := json.Marshal(map[string]any{
		"playerId":        req.GetPlayerId(),
		"nickname":        req.GetNickname(),
		"currentServerId": req.GetCurrentServerId(),
		"queueId":         req.GetQueueId(),
		"queueType":       req.GetQueueType(),
		"maxHelpCount":    req.GetMaxHelpCount(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorOpAnswer](allianceService.actorManager, allianceactor.AllianceActorID{AllianceID: allianceID}, &rpcpb.AllianceActorOpAsk{
		OpType:  manager.ActOpRequestHelp,
		Payload: payload,
	})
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
	payload, _ := json.Marshal(map[string]any{
		"helperId":   req.GetHelperId(),
		"helperName": req.GetHelperName(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorOpAnswer](allianceService.actorManager, allianceactor.AllianceActorID{AllianceID: allianceID}, &rpcpb.AllianceActorOpAsk{
		OpType:  manager.ActOpClickHelpAll,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcHelpClickAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	var out struct {
		HelpedCount int32 `json:"helpedCount"`
	}
	_ = json.Unmarshal(ans.GetPayload(), &out)
	return &rpcpb.AllianceRpcHelpClickAnswer{ErrorCode: ans.GetErrorCode(), HelpedCount: out.HelpedCount}, nil
}

/*
功能: HandleDonateTech 联盟科技捐献并在升级时推送全盟在线成员
*/
func (allianceService *AllianceService) HandleDonateTech(req *rpcpb.AllianceRpcTechDonateAsk) (*rpcpb.AllianceRpcTechDonateAnswer, error) {
	allianceID := allianceService.resolveAllianceID(req.GetSectorId(), req.GetAllianceId(), req.GetPlayerId())
	if allianceID <= 0 {
		return &rpcpb.AllianceRpcTechDonateAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	payload, _ := json.Marshal(map[string]any{
		"playerId": req.GetPlayerId(),
		"techId":   req.GetTechId(),
		"expGain":  req.GetExpGain(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorOpAnswer](allianceService.actorManager, allianceactor.AllianceActorID{AllianceID: allianceID}, &rpcpb.AllianceActorOpAsk{
		OpType:  manager.ActOpDonateTech,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcTechDonateAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	var out struct {
		TechLevels map[int32]int32 `json:"techLevels"`
		TechExp    map[int32]int64 `json:"techExp"`
		LeveledUp  bool            `json:"leveledUp"`
	}
	_ = json.Unmarshal(ans.GetPayload(), &out)
	return &rpcpb.AllianceRpcTechDonateAnswer{
		ErrorCode:  ans.GetErrorCode(),
		TechLevels: out.TechLevels,
		TechExp:    out.TechExp,
		LeveledUp:  out.LeveledUp,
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
	payload, _ := json.Marshal(map[string]any{
		"playerId": req.GetPlayerId(),
		"delta":    req.GetDelta(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorOpAnswer](allianceService.actorManager, allianceactor.AllianceActorID{AllianceID: allianceID}, &rpcpb.AllianceActorOpAsk{
		OpType:  manager.ActOpReserveTerritory,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcReserveTerritoryAnswer{ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	var out struct {
		TerritoryCount int32 `json:"territoryCount"`
		TerritoryLimit int32 `json:"territoryLimit"`
	}
	_ = json.Unmarshal(ans.GetPayload(), &out)
	return &rpcpb.AllianceRpcReserveTerritoryAnswer{
		ErrorCode:      ans.GetErrorCode(),
		TerritoryCount: out.TerritoryCount,
		TerritoryLimit: out.TerritoryLimit,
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
	payload, _ := json.Marshal(map[string]any{
		"playerId":        req.GetPlayerId(),
		"currentServerId": req.GetCurrentServerId(),
		"online":          req.GetOnline(),
		"power":           req.GetPower(),
		"nickname":        req.GetNickname(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorOpAnswer](allianceService.actorManager, allianceactor.AllianceActorID{AllianceID: allianceID}, &rpcpb.AllianceActorOpAsk{
		OpType:  manager.ActOpUpdateMember,
		Payload: payload,
	})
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
	payload, _ := json.Marshal(map[string]any{"playerId": req.GetPlayerId()})
	ans, err := actor.CallProtoWith[*rpcpb.AllianceActorOpAnswer](allianceService.actorManager, allianceactor.AllianceActorID{AllianceID: allianceID}, &rpcpb.AllianceActorOpAsk{
		OpType:  manager.ActOpGetPlayerInfo,
		Payload: payload,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		return &rpcpb.AllianceRpcGetPlayerAllianceAnswer{}, nil
	}
	var out rpcpb.AllianceRpcGetPlayerAllianceAnswer
	_ = proto.Unmarshal(ans.GetPayload(), &out)
	return &out, nil
}
