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
功能: HandleAddCrossRankScore Actor 邮箱回调：增量累计三榜跳表积分
*/
func (rankService *RankService) HandleAddCrossRankScore(rankActor *rankactor.RankActor, ask *rpcpb.RankActorAddScoreAsk) (*rpcpb.RankActorAddScoreAnswer, error) {
	return rankService.rankManager.HandleAddCrossRankScore(rankActor, ask)
}

/*
功能: HandleQueryCrossRankBoard Actor 邮箱回调：查询指定榜单 Top-N 与自身名次
*/
func (rankService *RankService) HandleQueryCrossRankBoard(rankActor *rankactor.RankActor, ask *rpcpb.RankActorQueryAsk) (*rpcpb.RankActorQueryAnswer, error) {
	return rankService.rankManager.HandleQueryCrossRankBoard(rankActor, ask)
}

/*
功能: HandleResetCrossRankBoards Actor 邮箱回调：新赛季重置全部跳表榜单
*/
func (rankService *RankService) HandleResetCrossRankBoards(rankActor *rankactor.RankActor, ask *rpcpb.RankActorResetAsk) (*rpcpb.RankActorResetAnswer, error) {
	return rankService.rankManager.HandleResetCrossRankBoards(rankActor, ask)
}

/*
功能: HandleExportCrossRankSnapshot Actor 邮箱回调：导出个人与区服完整榜单快照
*/
func (rankService *RankService) HandleExportCrossRankSnapshot(rankActor *rankactor.RankActor, ask *rpcpb.RankActorExportAsk) (*rpcpb.RankActorExportAnswer, error) {
	return rankService.rankManager.HandleExportCrossRankSnapshot(rankActor, ask)
}

/*
功能: HandleShutdownCrossRank Actor 邮箱回调：优雅关闭排行 RankActor
*/
func (rankService *RankService) HandleShutdownCrossRank(rankActor *rankactor.RankActor, _ *rpcpb.CenterCrossRankShutdownAsk) (*rpcpb.CenterCrossRankShutdownAnswer, error) {
	return rankService.rankManager.HandleShutdownCrossRank(rankActor)
}

/*
功能: HandleReportScore 上报 KvK 个人/联盟/区服阵营积分
*/
func (rankService *RankService) HandleReportScore(req *rpcpb.CenterKvkReportScoreAsk) (int64, error) {
	ans, err := actor.CallProtoWith[*rpcpb.RankActorAddScoreAnswer](
		rankService.actorManager,
		rankactor.RankActorID{},
		&rpcpb.RankActorAddScoreAsk{
			PlayerId:     req.GetPlayerId(),
			PlayerName:   req.GetPlayerName(),
			AllianceId:   req.GetAllianceId(),
			AllianceName: req.GetAllianceName(),
			AllianceTag:  req.GetAllianceTag(),
			HomeSector:   req.GetHomeSector(),
			ScoreDelta:   req.GetScoreDelta(),
			KillsDelta:   req.GetKillsDelta(),
		},
	)
	if err != nil || ans == nil {
		return 0, err
	}
	return ans.GetPlayerTotal(), nil
}

/*
功能: HandleQueryRank 查询 KvK 跨服排行榜 Top-N 与自身名次
*/
func (rankService *RankService) HandleQueryRank(req *rpcpb.CenterCrossRankQueryAsk) (*rpcpb.CenterCrossRankQueryAnswer, error) {
	ans, err := actor.CallProtoWith[*rpcpb.RankActorQueryAnswer](
		rankService.actorManager,
		rankactor.RankActorID{},
		&rpcpb.RankActorQueryAsk{
			RankType: req.GetRankType(),
			TopN:     req.GetTopN(),
			EntityId: req.GetEntityId(),
		},
	)
	if err != nil || ans == nil || !ans.GetOk() {
		return &rpcpb.CenterCrossRankQueryAnswer{ErrorCode: int32(clientpb.ErrorCode_RANK_TYPE_INVALID)}, nil
	}
	return &rpcpb.CenterCrossRankQueryAnswer{
		ErrorCode:  int32(clientpb.ErrorCode_ERROR_CODE_OK),
		PayloadRaw: ans.GetPayloadRaw(),
	}, nil
}

/*
功能: ExportSnapshot 导出当前全部 KvK 榜单快照（供 KvK 赛季结算与信息面板读取）
*/
func (rankService *RankService) ExportSnapshot() ([]rankmodel.RankMeta, []rankmodel.RankMeta) {
	ans, err := actor.CallProtoWith[*rpcpb.RankActorExportAnswer](
		rankService.actorManager,
		rankactor.RankActorID{},
		&rpcpb.RankActorExportAsk{},
	)
	if err != nil || ans == nil {
		return nil, nil
	}
	players := make([]rankmodel.RankMeta, 0, len(ans.GetPlayers()))
	for _, item := range ans.GetPlayers() {
		players = append(players, rankmodel.RankMeta{
			EntityID:  item.GetEntityId(),
			Name:      item.GetName(),
			Tag:       item.GetTag(),
			SectorID:  item.GetSectorId(),
			Score:     item.GetScore(),
			Kills:     item.GetKills(),
			UpdatedAt: item.GetUpdatedAt(),
		})
	}
	sectors := make([]rankmodel.RankMeta, 0, len(ans.GetSectors()))
	for _, item := range ans.GetSectors() {
		sectors = append(sectors, rankmodel.RankMeta{
			EntityID:  item.GetEntityId(),
			Name:      item.GetName(),
			Tag:       item.GetTag(),
			SectorID:  item.GetSectorId(),
			Score:     item.GetScore(),
			Kills:     item.GetKills(),
			UpdatedAt: item.GetUpdatedAt(),
		})
	}
	return players, sectors
}

/*
功能: ResetAll 重置新赛季 KvK 三榜
*/
func (rankService *RankService) ResetAll() {
	_, _ = actor.CallProtoWith[*rpcpb.RankActorResetAnswer](
		rankService.actorManager,
		rankactor.RankActorID{},
		&rpcpb.RankActorResetAsk{},
	)
}
