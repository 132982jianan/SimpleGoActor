package crossrank

import (
	"encoding/json"

	rankactor "simplegoactor/server/center/modules/crossrank/actor"
	"simplegoactor/server/center/modules/crossrank/manager"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
KvK 跨服内存跳表三榜领域对外唯一服务入口
*/
type CrossRankService struct {
	actorManager     *actor.ActorManager       `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	crossRankManager *manager.CrossRankManager `inject:""` //在 CrossRankActor 内执行跨服跳表三榜增分、查询与落盘
}

/*
功能: Name 返回服务名称
*/
func (crossRankService *CrossRankService) Name() string { return "CrossRankService" }

/*
功能: Init 初始化服务
*/
func (crossRankService *CrossRankService) Init() error { return nil }

/*
功能: Start 启动服务
*/
func (crossRankService *CrossRankService) Start() error { return nil }

/*
功能: Stop 优雅关闭跨服跳表排行 Actor
*/
func (crossRankService *CrossRankService) Stop() error {
	return actor.FinalizeProtoWith[rankactor.CrossRankActorID](crossRankService.actorManager, &rpcpb.CenterCrossRankShutdownAsk{})
}

/*
功能: HandleCrossRankOp Actor 邮箱回调：处理跨服跳表排行读写请求
*/
func (crossRankService *CrossRankService) HandleCrossRankOp(rankActor *rankactor.CrossRankActor, ask *rpcpb.CenterCrossRankOpAsk) (*rpcpb.CenterCrossRankOpAnswer, error) {
	return crossRankService.crossRankManager.HandleCrossRankOp(rankActor, ask)
}

/*
功能: HandleCrossRankShutdown Actor 邮箱回调：优雅关闭跨服排行 Actor
*/
func (crossRankService *CrossRankService) HandleCrossRankShutdown(rankActor *rankactor.CrossRankActor) (*rpcpb.CenterCrossRankShutdownAnswer, error) {
	return crossRankService.crossRankManager.HandleCrossRankShutdown(rankActor)
}

/*
功能: ReportScore 上报 KvK 个人/联盟/区服阵营积分
*/
func (crossRankService *CrossRankService) ReportScore(req *rpcpb.CenterKvkReportScoreAsk) (int64, error) {
	payload, _ := json.Marshal(map[string]any{
		"playerId":     req.GetPlayerId(),
		"playerName":   req.GetPlayerName(),
		"allianceId":   req.GetAllianceId(),
		"allianceName": req.GetAllianceName(),
		"allianceTag":  req.GetAllianceTag(),
		"homeSector":   req.GetHomeSector(),
		"scoreDelta":   req.GetScoreDelta(),
		"killsDelta":   req.GetKillsDelta(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.CenterCrossRankOpAnswer](crossRankService.actorManager, rankactor.CrossRankActorID{}, &rpcpb.CenterCrossRankOpAsk{
		OpType:  manager.CrossRankOpAddScore,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return 0, err
	}
	var out struct {
		PlayerTotal int64 `json:"playerTotal"`
	}
	_ = json.Unmarshal(ans.GetPayload(), &out)
	return out.PlayerTotal, nil
}

/*
功能: QueryRank 查询 KvK 跨服排行榜 Top-N 与自身名次
*/
func (crossRankService *CrossRankService) QueryRank(req *rpcpb.CenterCrossRankQueryAsk) (*rpcpb.CenterCrossRankQueryAnswer, error) {
	payload, _ := json.Marshal(map[string]any{
		"rankType": req.GetRankType(),
		"topN":     req.GetTopN(),
		"entityId": req.GetEntityId(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.CenterCrossRankOpAnswer](crossRankService.actorManager, rankactor.CrossRankActorID{}, &rpcpb.CenterCrossRankOpAsk{
		OpType:  manager.CrossRankOpQuery,
		Payload: payload,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		return &rpcpb.CenterCrossRankQueryAnswer{ErrorCode: int32(clientpb.ErrorCode_RANK_TYPE_INVALID)}, nil
	}
	return &rpcpb.CenterCrossRankQueryAnswer{
		ErrorCode:  int32(clientpb.ErrorCode_ERROR_CODE_OK),
		PayloadRaw: ans.GetPayload(),
	}, nil
}

/*
功能: ExportSnapshot 导出当前全部 KvK 榜单快照（供 KvK 赛季结算与信息面板读取）
*/
func (crossRankService *CrossRankService) ExportSnapshot() ([]rankactor.CrossRankMeta, []rankactor.CrossRankMeta) {
	ans, err := actor.CallProtoWith[*rpcpb.CenterCrossRankOpAnswer](crossRankService.actorManager, rankactor.CrossRankActorID{}, &rpcpb.CenterCrossRankOpAsk{
		OpType: manager.CrossRankOpExport,
	})
	if err != nil || ans == nil {
		return nil, nil
	}
	var out struct {
		Players []rankactor.CrossRankMeta `json:"players"`
		Sectors []rankactor.CrossRankMeta `json:"sectors"`
	}
	_ = json.Unmarshal(ans.GetPayload(), &out)
	return out.Players, out.Sectors
}

/*
功能: ResetAll 重置新赛季 KvK 三榜
*/
func (crossRankService *CrossRankService) ResetAll() {
	_, _ = actor.CallProtoWith[*rpcpb.CenterCrossRankOpAnswer](crossRankService.actorManager, rankactor.CrossRankActorID{}, &rpcpb.CenterCrossRankOpAsk{
		OpType: manager.CrossRankOpReset,
	})
}
