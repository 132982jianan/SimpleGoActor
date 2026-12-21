package alliancemgr

import (
	"encoding/json"

	mgractor "simplegoactor/server/alliance/modules/alliancemgr/actor"
	"simplegoactor/server/alliance/modules/alliancemgr/manager"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
独立联盟服分服索引管理领域对外唯一服务入口（管理 AllianceMgrActor{SectorID}）
*/
type AllianceMgrService struct {
	actorManager       *actor.ActorManager         `inject:""` //向 AllianceMgrActor 投递或同步调用邮箱消息
	allianceMgrManager *manager.AllianceMgrManager `inject:""` //执行单区服联盟列表、重名校验与成员归属索引逻辑
}

/*
功能: Name 返回服务名称
*/
func (allianceMgrService *AllianceMgrService) Name() string { return "AllianceMgrService" }

/*
功能: Init 初始化服务
*/
func (allianceMgrService *AllianceMgrService) Init() error { return nil }

/*
功能: Start 启动服务（各区服 AllianceMgrActor 按首次访问懒加载）
*/
func (allianceMgrService *AllianceMgrService) Start() error { return nil }

/*
功能: Stop 停服优雅关闭全部区服 AllianceMgrActor
*/
func (allianceMgrService *AllianceMgrService) Stop() error {
	return actor.FinalizeProtoWith[mgractor.AllianceMgrActorID](allianceMgrService.actorManager, &rpcpb.AllianceMgrShutdownAsk{})
}

/*
功能: HandleMgrOp Actor 邮箱回调：分发处理单区服联盟管理操作
*/
func (allianceMgrService *AllianceMgrService) HandleMgrOp(mgrActor *mgractor.AllianceMgrActor, ask *rpcpb.AllianceMgrOpAsk) (*rpcpb.AllianceMgrOpAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleMgrOp(mgrActor, ask)
}

/*
功能: HandleMgrShutdown Actor 邮箱回调：停服关闭单区服联盟管理 Actor
*/
func (allianceMgrService *AllianceMgrService) HandleMgrShutdown(mgrActor *mgractor.AllianceMgrActor, _ *rpcpb.AllianceMgrShutdownAsk) (*rpcpb.AllianceMgrShutdownAnswer, error) {
	return allianceMgrService.allianceMgrManager.HandleMgrShutdown(mgrActor)
}

/*
功能: normalizeSectorID 规范化默认区服ID
*/
func normalizeSectorID(sectorID int32) int32 {
	if sectorID <= 0 {
		return 1
	}
	return sectorID
}

/*
功能: HandleListAlliances 查询指定区服的联盟列表
*/
func (allianceMgrService *AllianceMgrService) HandleListAlliances(req *rpcpb.AllianceRpcListAsk) (*rpcpb.AllianceRpcListAnswer, error) {
	sectorID := normalizeSectorID(req.GetSectorId())
	payload, _ := json.Marshal(map[string]any{"keyword": req.GetKeyword()})
	ans, err := actor.CallProtoWith[*rpcpb.AllianceMgrOpAnswer](allianceMgrService.actorManager, mgractor.AllianceMgrActorID{SectorID: sectorID}, &rpcpb.AllianceMgrOpAsk{
		OpType:  manager.MgrOpList,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return &rpcpb.AllianceRpcListAnswer{ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.AllianceRpcListAnswer{ErrorCode: ans.GetErrorCode(), PayloadRaw: ans.GetPayload()}, nil
}

/*
功能: ReserveCreateAlliance 校验建盟重名与简称并预分配新联盟ID
*/
func (allianceMgrService *AllianceMgrService) ReserveCreateAlliance(req *rpcpb.AllianceRpcCreateAsk) (int64, string, string, int32) {
	sectorID := normalizeSectorID(req.GetSectorId())
	mgrPayload, _ := json.Marshal(map[string]any{
		"sectorId": sectorID,
		"playerId": req.GetPlayerId(),
		"nickname": req.GetNickname(),
		"power":    req.GetPower(),
		"name":     req.GetName(),
		"tag":      req.GetTag(),
		"notice":   req.GetNotice(),
	})
	mgrAns, err := actor.CallProtoWith[*rpcpb.AllianceMgrOpAnswer](allianceMgrService.actorManager, mgractor.AllianceMgrActorID{SectorID: sectorID}, &rpcpb.AllianceMgrOpAsk{
		OpType:  manager.MgrOpCreate,
		Payload: mgrPayload,
	})
	if err != nil || mgrAns == nil {
		return 0, "", "", int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)
	}
	if !mgrAns.GetOk() {
		return 0, "", "", mgrAns.GetErrorCode()
	}
	var created struct {
		AllianceID int64  `json:"allianceId"`
		Name       string `json:"name"`
		Tag        string `json:"tag"`
	}
	_ = json.Unmarshal(mgrAns.GetPayload(), &created)
	return created.AllianceID, created.Name, created.Tag, int32(clientpb.ErrorCode_ERROR_CODE_OK)
}

/*
功能: LookupPlayerAllianceID 反查指定区服内玩家所属的联盟ID
*/
func (allianceMgrService *AllianceMgrService) LookupPlayerAllianceID(sectorID int32, playerID int64) int64 {
	sectorID = normalizeSectorID(sectorID)
	payload, _ := json.Marshal(map[string]any{"playerId": playerID})
	ans, err := actor.CallProtoWith[*rpcpb.AllianceMgrOpAnswer](allianceMgrService.actorManager, mgractor.AllianceMgrActorID{SectorID: sectorID}, &rpcpb.AllianceMgrOpAsk{
		OpType:  manager.MgrOpLookupPlayer,
		Payload: payload,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		return 0
	}
	var out struct {
		AllianceID int64 `json:"allianceId"`
	}
	_ = json.Unmarshal(ans.GetPayload(), &out)
	return out.AllianceID
}

/*
功能: CallBindPlayer 同步绑定玩家与联盟的区服归属索引（校验并防止并发重复入盟）
*/
func (allianceMgrService *AllianceMgrService) CallBindPlayer(sectorID int32, playerID int64, allianceID int64) (bool, int32) {
	payload, _ := json.Marshal(map[string]any{"playerId": playerID, "allianceId": allianceID})
	ans, err := actor.CallProtoWith[*rpcpb.AllianceMgrOpAnswer](allianceMgrService.actorManager, mgractor.AllianceMgrActorID{SectorID: normalizeSectorID(sectorID)}, &rpcpb.AllianceMgrOpAsk{
		OpType:  manager.MgrOpBindPlayer,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return false, int32(clientpb.ErrorCode_ALLIANCE_ALREADY_IN)
	}
	return ans.GetOk(), ans.GetErrorCode()
}

/*
功能: PostBindPlayer 异步绑定玩家与联盟的区服归属索引
*/
func (allianceMgrService *AllianceMgrService) PostBindPlayer(sectorID int32, playerID int64, allianceID int64) {
	payload, _ := json.Marshal(map[string]any{"playerId": playerID, "allianceId": allianceID})
	_ = allianceMgrService.actorManager.PostProto(mgractor.AllianceMgrActorID{SectorID: normalizeSectorID(sectorID)}, &rpcpb.AllianceMgrOpAsk{
		OpType:  manager.MgrOpBindPlayer,
		Payload: payload,
	})
}

/*
功能: PostUnbindPlayer 异步解绑玩家与联盟的区服归属索引
*/
func (allianceMgrService *AllianceMgrService) PostUnbindPlayer(sectorID int32, playerID int64) {
	payload, _ := json.Marshal(map[string]any{"playerId": playerID})
	_ = allianceMgrService.actorManager.PostProto(mgractor.AllianceMgrActorID{SectorID: normalizeSectorID(sectorID)}, &rpcpb.AllianceMgrOpAsk{
		OpType:  manager.MgrOpUnbindPlayer,
		Payload: payload,
	})
}

/*
功能: PostUpdateSummary 异步更新区服联盟列表摘要缓存
*/
func (allianceMgrService *AllianceMgrService) PostUpdateSummary(sectorID int32, summary mgractor.AllianceSummaryIndex) {
	payload, _ := json.Marshal(summary)
	_ = allianceMgrService.actorManager.PostProto(mgractor.AllianceMgrActorID{SectorID: normalizeSectorID(sectorID)}, &rpcpb.AllianceMgrOpAsk{
		OpType:  manager.MgrOpUpdateSummary,
		Payload: payload,
	})
}

/*
功能: PostDeleteAlliance 异步从区服联盟列表移除已解散联盟并释放名称占用
*/
func (allianceMgrService *AllianceMgrService) PostDeleteAlliance(sectorID int32, allianceID int64) {
	payload, _ := json.Marshal(map[string]any{"allianceId": allianceID})
	_ = allianceMgrService.actorManager.PostProto(mgractor.AllianceMgrActorID{SectorID: normalizeSectorID(sectorID)}, &rpcpb.AllianceMgrOpAsk{
		OpType:  manager.MgrOpDeleteAlliance,
		Payload: payload,
	})
}
