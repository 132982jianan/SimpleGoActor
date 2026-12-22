package rank

import (
	rankactor "simplegoactor/server/center/modules/rank/actor"
	"simplegoactor/server/center/modules/rank/manager"
	rankmodel "simplegoactor/server/center/modules/rank/model"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
Center 节点排行榜领域对外唯一服务入口（维护 KvK 内存跳表三榜）
*/
type RankService struct {
	rankManager *manager.RankManager `inject:""` //在 RankActor 内执行跨服跳表三榜增分、查询与导出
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
	return actor.FinalizeProto[rankactor.RankActorID](&rpcpb.CenterCrossRankShutdownAsk{})
}

/*
功能: HandleAddCrossRankScore Actor 邮箱回调：增量累计三榜跳表积分
*/
func (rankService *RankService) HandleAddCrossRankScore(rankActor *rankactor.RankActor, rankActorAddScoreAsk *rpcpb.RankActorAddScoreAsk) (*rpcpb.RankActorAddScoreAnswer, error) {
	return rankService.rankManager.HandleAddCrossRankScore(rankActor, rankActorAddScoreAsk)
}

/*
功能: HandleQueryCrossRankBoard Actor 邮箱回调：查询指定榜单 Top-N 与自身名次
*/
func (rankService *RankService) HandleQueryCrossRankBoard(rankActor *rankactor.RankActor, rankActorQueryAsk *rpcpb.RankActorQueryAsk) (*rpcpb.RankActorQueryAnswer, error) {
	return rankService.rankManager.HandleQueryCrossRankBoard(rankActor, rankActorQueryAsk)
}

/*
功能: HandleResetCrossRankBoards Actor 邮箱回调：新赛季重置全部跳表榜单
*/
func (rankService *RankService) HandleResetCrossRankBoards(rankActor *rankactor.RankActor, rankActorResetAsk *rpcpb.RankActorResetAsk) (*rpcpb.RankActorResetAnswer, error) {
	return rankService.rankManager.HandleResetCrossRankBoards(rankActor, rankActorResetAsk)
}

/*
功能: HandleExportCrossRankSnapshot Actor 邮箱回调：导出个人与区服完整榜单快照
*/
func (rankService *RankService) HandleExportCrossRankSnapshot(rankActor *rankactor.RankActor, rankActorExportAsk *rpcpb.RankActorExportAsk) (*rpcpb.RankActorExportAnswer, error) {
	return rankService.rankManager.HandleExportCrossRankSnapshot(rankActor, rankActorExportAsk)
}

/*
功能: HandleShutdownCrossRank Actor 邮箱回调：优雅关闭排行 RankActor
*/
func (rankService *RankService) HandleShutdownCrossRank(rankActor *rankactor.RankActor, _ *rpcpb.CenterCrossRankShutdownAsk) (*rpcpb.CenterCrossRankShutdownAnswer, error) {
	return rankService.rankManager.HandleShutdownCrossRank(rankActor)
}

/*
功能: CallRankActorAddScore 同步调用 RankActor 上报 KvK 个人/联盟/区服阵营积分
*/
func (rankService *RankService) CallRankActorAddScore(centerKvkReportScoreAsk *rpcpb.CenterKvkReportScoreAsk) (int64, error) {
	// 1. 将个人、联盟与区服阵营增量积分投递至 RankActor 串行累加
	rankActorAddScoreAnswer, err := actor.CallProto[*rpcpb.RankActorAddScoreAnswer](
		rankactor.RankActorID{},
		&rpcpb.RankActorAddScoreAsk{
			PlayerId:     centerKvkReportScoreAsk.GetPlayerId(),
			PlayerName:   centerKvkReportScoreAsk.GetPlayerName(),
			AllianceId:   centerKvkReportScoreAsk.GetAllianceId(),
			AllianceName: centerKvkReportScoreAsk.GetAllianceName(),
			AllianceTag:  centerKvkReportScoreAsk.GetAllianceTag(),
			HomeSector:   centerKvkReportScoreAsk.GetHomeSector(),
			ScoreDelta:   centerKvkReportScoreAsk.GetScoreDelta(),
			KillsDelta:   centerKvkReportScoreAsk.GetKillsDelta(),
		},
	)

	// 2. 校验结果并返回玩家最新累计总积分
	if err != nil || rankActorAddScoreAnswer == nil {
		return 0, err
	}
	return rankActorAddScoreAnswer.GetPlayerTotal(), nil
}

/*
功能: CallRankActorQuery 同步调用 RankActor 查询 KvK 跨服排行榜 Top-N 与自身名次
*/
func (rankService *RankService) CallRankActorQuery(centerCrossRankQueryAsk *rpcpb.CenterCrossRankQueryAsk) (*rpcpb.CenterCrossRankQueryAnswer, error) {
	// 1. 向 RankActor 查询指定榜单的 Top-N 条目与自身排名
	rankActorQueryAnswer, err := actor.CallProto[*rpcpb.RankActorQueryAnswer](
		rankactor.RankActorID{},
		&rpcpb.RankActorQueryAsk{
			RankType: centerCrossRankQueryAsk.GetRankType(),
			TopN:     centerCrossRankQueryAsk.GetTopN(),
			EntityId: centerCrossRankQueryAsk.GetEntityId(),
		},
	)

	// 2. 校验查询状态并封装序列化后的榜单载荷返回
	if err != nil || rankActorQueryAnswer == nil || !rankActorQueryAnswer.GetOk() {
		return &rpcpb.CenterCrossRankQueryAnswer{ErrorCode: int32(clientpb.ErrorCode_RANK_TYPE_INVALID)}, nil
	}
	return &rpcpb.CenterCrossRankQueryAnswer{
		ErrorCode:  int32(clientpb.ErrorCode_ERROR_CODE_OK),
		PayloadRaw: rankActorQueryAnswer.GetPayloadRaw(),
	}, nil
}

/*
功能: CallRankActorExportSnapshot 同步调用 RankActor 导出当前全部 KvK 榜单快照（供 KvK 赛季结算与信息面板读取）
*/
func (rankService *RankService) CallRankActorExportSnapshot() ([]rankmodel.RankMeta, []rankmodel.RankMeta) {
	// 1. 从 RankActor 导出个人榜与区服榜原始有序快照
	rankActorExportAnswer, err := actor.CallProto[*rpcpb.RankActorExportAnswer](
		rankactor.RankActorID{},
		&rpcpb.RankActorExportAsk{},
	)
	if err != nil || rankActorExportAnswer == nil {
		return nil, nil
	}

	// 2. 将个人榜与区服榜 Protobuf 条目转换为领域 RankMeta 模型列表返回
	players := make([]rankmodel.RankMeta, 0, len(rankActorExportAnswer.GetPlayers()))
	for _, rankMetaItem := range rankActorExportAnswer.GetPlayers() {
		players = append(players, rankmodel.RankMeta{
			EntityID:  rankMetaItem.GetEntityId(),
			Name:      rankMetaItem.GetName(),
			Tag:       rankMetaItem.GetTag(),
			SectorID:  rankMetaItem.GetSectorId(),
			Score:     rankMetaItem.GetScore(),
			Kills:     rankMetaItem.GetKills(),
			UpdatedAt: rankMetaItem.GetUpdatedAt(),
		})
	}
	sectors := make([]rankmodel.RankMeta, 0, len(rankActorExportAnswer.GetSectors()))
	for _, rankMetaItem := range rankActorExportAnswer.GetSectors() {
		sectors = append(sectors, rankmodel.RankMeta{
			EntityID:  rankMetaItem.GetEntityId(),
			Name:      rankMetaItem.GetName(),
			Tag:       rankMetaItem.GetTag(),
			SectorID:  rankMetaItem.GetSectorId(),
			Score:     rankMetaItem.GetScore(),
			Kills:     rankMetaItem.GetKills(),
			UpdatedAt: rankMetaItem.GetUpdatedAt(),
		})
	}
	return players, sectors
}

/*
功能: CallRankActorResetAll 同步调用 RankActor 重置新赛季 KvK 三榜
*/
func (rankService *RankService) CallRankActorResetAll() {
	_, _ = actor.CallProto[*rpcpb.RankActorResetAnswer](
		rankactor.RankActorID{},
		&rpcpb.RankActorResetAsk{},
	)
}
