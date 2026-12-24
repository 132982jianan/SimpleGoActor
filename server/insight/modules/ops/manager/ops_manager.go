package manager

import (
	"fmt"
	"time"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/ops/model"
)

/*
全集群运维控制管理器：负责分布式逻辑时钟、KvK 五阶段赛程与联盟服固定槽位热备路由
*/
type OpsManager struct {
	authService *auth.AuthService `inject:""` //记录时钟调整、KvK 推进与联盟路由切换的操作审计日志
}

/*
功能: HandleGetClock 查询中心服权威逻辑时钟并与物理时间组装返回
*/
func (opsManager *OpsManager) HandleGetClock() (*model.ClockStatusResponse, error) {
	if answer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.GetClockOffset, &rpcpb.CenterGetClockOffsetAsk{}); err == nil && answer != nil {
		clock.SetOffsetMillis(answer.GetOffsetMs())
	}
	nowPhysical := time.Now().UnixMilli()
	return &model.ClockStatusResponse{
		PhysicalTimeMs: nowPhysical,
		ServerTimeMs:   clock.NowMillis(),
		OffsetMs:       clock.OffsetMillis(),
	}, nil
}

/*
功能: HandleAdvanceClock 推进或重置全集群分布式逻辑时钟并记录审计日志
*/
func (opsManager *OpsManager) HandleAdvanceClock(
	principal *httputil.AdminPrincipal,
	advanceRequest *model.ClockAdvanceRequest,
	remoteIP string,
) (*model.ClockStatusResponse, error) {
	// 1. 换算快进毫秒增量并调用中心服持久化广播
	deltaMillis := advanceRequest.DeltaMs
	if deltaMillis == 0 && advanceRequest.DeltaSec != 0 {
		deltaMillis = advanceRequest.DeltaSec * 1000
	}
	summary := fmt.Sprintf("deltaMs=%d reset=%v", deltaMillis, advanceRequest.Reset)
	answer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.SyncClockAdvance, &rpcpb.CenterSyncClockAdvanceAsk{
		DeltaMs:   deltaMillis,
		ResetZero: advanceRequest.Reset,
	})
	if err != nil {
		opsManager.authService.RecordAuditLog(principal.Username, "clock", "clock.advance", "global_clock", summary, false, err.Error(), remoteIP)
		return nil, httputil.ServiceUnavailable(err.Error())
	}

	// 2. 更新本节点时钟偏移、记录审计日志并返回最新时钟快照
	clock.SetOffsetMillis(answer.GetOffsetMs())
	opsManager.authService.RecordAuditLog(principal.Username, "clock", "clock.advance", "global_clock", summary, true, fmt.Sprintf("offsetMs=%d", answer.GetOffsetMs()), remoteIP)
	return &model.ClockStatusResponse{
		PhysicalTimeMs: time.Now().UnixMilli(),
		ServerTimeMs:   answer.GetServerTimeMs(),
		OffsetMs:       answer.GetOffsetMs(),
	}, nil
}

/*
功能: HandleGetKvk 查询中心服当前 KvK 赛季与五阶段运行状态
*/
func (opsManager *OpsManager) HandleGetKvk() (*model.KvkStatusResponse, error) {
	answer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.KvkGetInfo, &rpcpb.CenterKvkGetInfoAsk{})
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	return &model.KvkStatusResponse{
		SeasonID:       answer.GetSeasonId(),
		SeasonName:     answer.GetSeasonName(),
		Phase:          answer.GetPhase(),
		PhaseEndTimeMs: answer.GetPhaseEndTimeMs(),
		KvkServerID:    answer.GetKvkServerId(),
	}, nil
}

/*
功能: HandleAdvanceKvk 推进或切换中心服 KvK 赛程阶段并记录审计日志
*/
func (opsManager *OpsManager) HandleAdvanceKvk(
	principal *httputil.AdminPrincipal,
	advanceRequest *model.KvkAdvanceRequest,
	remoteIP string,
) (*model.KvkStatusResponse, error) {
	targetPhase := int32(-1)
	if advanceRequest != nil && advanceRequest.TargetPhase != nil {
		targetPhase = *advanceRequest.TargetPhase
	}
	summary := fmt.Sprintf("targetPhase=%d", targetPhase)
	answer, err := rpc.CallCenter(rpcpb.CenterRpcServiceClient.KvkAdminAdvancePhase, &rpcpb.CenterKvkAdminAdvanceAsk{
		TargetPhase: targetPhase,
	})
	if err != nil {
		opsManager.authService.RecordAuditLog(principal.Username, "kvk", "kvk.advance", "kvk_season", summary, false, err.Error(), remoteIP)
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	opsManager.authService.RecordAuditLog(principal.Username, "kvk", "kvk.advance", "kvk_season", summary, answer.GetOk(), answer.GetMessage(), remoteIP)

	latestStatus, _ := opsManager.HandleGetKvk()
	if latestStatus != nil {
		latestStatus.Message = answer.GetMessage()
		return latestStatus, nil
	}
	return &model.KvkStatusResponse{
		Phase:          answer.GetPhase(),
		PhaseEndTimeMs: answer.GetPhaseEndTimeMs(),
		Message:        answer.GetMessage(),
	}, nil
}

/*
功能: HandleGetAllianceRouting 返回联盟服固定槽位路由表与在线联盟节点列表
*/
func (opsManager *OpsManager) HandleGetAllianceRouting() *model.AllianceRoutingResponse {
	onlineNodes := rpc.ListHealthyNodes(etcd.NodeKindAlliance)
	if onlineNodes == nil {
		onlineNodes = make([]etcd.NodeInfo, 0)
	}
	return &model.AllianceRoutingResponse{
		Routing:     rpc.GetAllianceRoutingSnapshot(),
		OnlineNodes: onlineNodes,
	}
}

/*
功能: HandleUpdateAllianceReplace 校验并持久化联盟服热备覆写表（对齐 LF replace_server）
*/
func (opsManager *OpsManager) HandleUpdateAllianceReplace(
	principal *httputil.AdminPrincipal,
	replaceRequest *model.AllianceReplaceRequest,
	remoteIP string,
) (*model.AllianceRoutingResponse, error) {
	replaceSpec := ""
	if replaceRequest != nil {
		replaceSpec = replaceRequest.ReplaceSpec
	}
	currentSnapshot := rpc.GetAllianceRoutingSnapshot()
	if _, _, err := rpc.ParseAllianceReplaceSpec(replaceSpec, currentSnapshot.ShardCount); err != nil {
		return nil, httputil.BadRequest(err.Error())
	}
	updatedSnapshot, err := rpc.UpdateAllianceReplaceSpec(replaceSpec)
	if err != nil {
		opsManager.authService.RecordAuditLog(principal.Username, "alliance_routing", "alliance.replace", "alliance_replace", replaceSpec, false, err.Error(), remoteIP)
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	opsManager.authService.RecordAuditLog(principal.Username, "alliance_routing", "alliance.replace", "alliance_replace", updatedSnapshot.ReplaceSpec, true, "ok", remoteIP)
	return opsManager.HandleGetAllianceRouting(), nil
}
