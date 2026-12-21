package rank

import (
	"encoding/json"

	rankactor "simplegoactor/server/center/modules/rank/actor"
	"simplegoactor/server/center/modules/rank/manager"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
Center 节点排行榜领域对外唯一服务入口（维护 KvK 内存跳表三榜）
*/
type RankService struct {
	actorManager *actor.ActorManager  `inject:""` //用于按 ActorID 调度、投递或注册 RankActor 邮箱消息
	rankManager  *manager.RankManager `inject:""` //在 RankActor 内执行跨服跳表三榜增分、查询与导出
}

/*
功能: Name 返回服务名称
*/
func (rankService *RankService) Name() string { return "CenterRankService" }

/*
功能: Init 初始化服务
*/
func (rankService *RankService) Init() error { return nil }

/*
功能: Start 启动服务
*/
func (rankService *RankService) Start() error { return nil }

/*
功能: Stop 优雅关闭跳表排行 RankActor
*/
func (rankService *RankService) Stop() error {
	return actor.FinalizeProtoWith[rankactor.RankActorID](rankService.actorManager, &rpcpb.CenterCrossRankShutdownAsk{})
}

/*
功能: HandleRankOp Actor 邮箱回调：处理跨服跳表排行读写请求
*/
func (rankService *RankService) HandleRankOp(rankActor *rankactor.RankActor, ask *rpcpb.CenterCrossRankOpAsk) (*rpcpb.CenterCrossRankOpAnswer, error) {
	return rankService.rankManager.HandleRankOp(rankActor, ask)
}

/*
功能: HandleRankShutdown Actor 邮箱回调：优雅关闭排行 RankActor
*/
func (rankService *RankService) HandleRankShutdown(rankActor *rankactor.RankActor, _ *rpcpb.CenterCrossRankShutdownAsk) (*rpcpb.CenterCrossRankShutdownAnswer, error) {
	return rankService.rankManager.HandleRankShutdown(rankActor)
}

/*
功能: HandleReportScore 上报 KvK 个人/联盟/区服阵营积分
*/
func (rankService *RankService) HandleReportScore(req *rpcpb.CenterKvkReportScoreAsk) (int64, error) {
	// 1. 组装积分增量载荷并投递至 RankActor 邮箱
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
	ans, err := actor.CallProtoWith[*rpcpb.CenterCrossRankOpAnswer](rankService.actorManager, rankactor.RankActorID{}, &rpcpb.CenterCrossRankOpAsk{
		OpType:  manager.RankOpAddScore,
		Payload: payload,
	})
	if err != nil || ans == nil {
		return 0, err
	}

	// 2. 解析个人累计总积分并返回
	var out struct {
		PlayerTotal int64 `json:"playerTotal"`
	}
	_ = json.Unmarshal(ans.GetPayload(), &out)
	return out.PlayerTotal, nil
}

/*
功能: HandleQueryRank 查询 KvK 跨服排行榜 Top-N 与自身名次
*/
func (rankService *RankService) HandleQueryRank(req *rpcpb.CenterCrossRankQueryAsk) (*rpcpb.CenterCrossRankQueryAnswer, error) {
	// 1. 组装查询条件并同步调用 RankActor 获取排名视图
	payload, _ := json.Marshal(map[string]any{
		"rankType": req.GetRankType(),
		"topN":     req.GetTopN(),
		"entityId": req.GetEntityId(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.CenterCrossRankOpAnswer](rankService.actorManager, rankactor.RankActorID{}, &rpcpb.CenterCrossRankOpAsk{
		OpType:  manager.RankOpQuery,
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
func (rankService *RankService) ExportSnapshot() ([]rankactor.RankMeta, []rankactor.RankMeta) {
	ans, err := actor.CallProtoWith[*rpcpb.CenterCrossRankOpAnswer](rankService.actorManager, rankactor.RankActorID{}, &rpcpb.CenterCrossRankOpAsk{
		OpType: manager.RankOpExport,
	})
	if err != nil || ans == nil {
		return nil, nil
	}
	var out struct {
		Players []rankactor.RankMeta `json:"players"`
		Sectors []rankactor.RankMeta `json:"sectors"`
	}
	_ = json.Unmarshal(ans.GetPayload(), &out)
	return out.Players, out.Sectors
}

/*
功能: ResetAll 重置新赛季 KvK 三榜
*/
func (rankService *RankService) ResetAll() {
	_, _ = actor.CallProtoWith[*rpcpb.CenterCrossRankOpAnswer](rankService.actorManager, rankactor.RankActorID{}, &rpcpb.CenterCrossRankOpAsk{
		OpType: manager.RankOpReset,
	})
}
