package manager

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	rankactor "simplegoactor/server/center/modules/rank/actor"
	rankmodel "simplegoactor/server/center/modules/rank/model"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/datastructure/skiplist"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
Center 节点排行榜领域管理器，在 RankActor 邮箱内维护 KvK 个人/联盟/区服内存跳表三榜
*/
type RankManager struct{}

/*
功能: ensureBoard 确保指定榜类型的内存跳表与元数据映射已初始化
*/
func (rankManager *RankManager) ensureBoard(rankActorState *rankactor.RankActorState, rankType int32) *rankmodel.RankBoard {
	// 1. 初始化榜单总表容器（如尚未创建）
	if rankActorState.Boards == nil {
		rankActorState.Boards = make(map[int32]*rankmodel.RankBoard)
	}

	// 2. 获取或新建指定榜类型的跳表与元数据映射
	rankBoard, ok := rankActorState.Boards[rankType]
	if !ok {
		rankBoard = &rankmodel.RankBoard{
			List: skiplist.New[int64](),
			Meta: make(map[int64]*rankmodel.RankMeta),
		}
		rankActorState.Boards[rankType] = rankBoard
	}
	return rankBoard
}

/*
功能: upsertAdd 在内存跳表中按增量更新指定实体的积分并同步元数据
*/
func (rankManager *RankManager) upsertAdd(
	rankBoard *rankmodel.RankBoard,
	entityID int64,
	name string,
	tag string,
	sectorID int32,
	scoreDelta int64,
	killsDelta int64,
	nowMillis int64,
) int64 {
	// 1. 校验实体ID并获取或初始化元数据记录
	if entityID <= 0 {
		return 0
	}
	rankMeta, exists := rankBoard.Meta[entityID]
	if !exists {
		rankMeta = &rankmodel.RankMeta{
			EntityID: entityID,
			Name:     name,
			Tag:      tag,
			SectorID: sectorID,
		}
		rankBoard.Meta[entityID] = rankMeta
	}

	// 2. 同步最新名称、标签、所属区服并累加积分与击杀数
	if name != "" {
		rankMeta.Name = name
	}
	if tag != "" {
		rankMeta.Tag = tag
	}
	if sectorID > 0 {
		rankMeta.SectorID = sectorID
	}
	rankMeta.Score += scoreDelta
	rankMeta.Kills += killsDelta
	rankMeta.UpdatedAt = nowMillis

	// 3. 写入内存跳表重排位置并返回最新总积分
	rankBoard.List.Upsert(entityID, rankMeta.Score, nowMillis)
	return rankMeta.Score
}

/*
功能: HandleAddCrossRankScore 增量累计个人、联盟与区服阵营三榜跳表积分
*/
func (rankManager *RankManager) HandleAddCrossRankScore(
	rankActor *rankactor.RankActor,
	rankActorAddScoreAsk *rpcpb.RankActorAddScoreAsk,
) (*rpcpb.RankActorAddScoreAnswer, error) {
	// 1. 获取当前逻辑时钟并依次更新个人榜、联盟榜与区服阵营榜跳表节点
	rankActorState := rankActor.State
	nowMillis := clock.NowMillis()
	playerTotal := rankManager.upsertAdd(
		rankManager.ensureBoard(rankActorState, int32(clientpb.RankType_RANK_TYPE_KVK_PLAYER_SCORE)),
		rankActorAddScoreAsk.GetPlayerId(), rankActorAddScoreAsk.GetPlayerName(), rankActorAddScoreAsk.GetAllianceTag(), rankActorAddScoreAsk.GetHomeSector(), rankActorAddScoreAsk.GetScoreDelta(), rankActorAddScoreAsk.GetKillsDelta(), nowMillis,
	)
	if rankActorAddScoreAsk.GetAllianceId() > 0 {
		rankManager.upsertAdd(
			rankManager.ensureBoard(rankActorState, int32(clientpb.RankType_RANK_TYPE_KVK_ALLIANCE_SCORE)),
			rankActorAddScoreAsk.GetAllianceId(), rankActorAddScoreAsk.GetAllianceName(), rankActorAddScoreAsk.GetAllianceTag(), rankActorAddScoreAsk.GetHomeSector(), rankActorAddScoreAsk.GetScoreDelta(), rankActorAddScoreAsk.GetKillsDelta(), nowMillis,
		)
	}
	if rankActorAddScoreAsk.GetHomeSector() > 0 {
		sectorName := rankManager.resolveSectorName(rankActorAddScoreAsk.GetHomeSector())
		rankManager.upsertAdd(
			rankManager.ensureBoard(rankActorState, int32(clientpb.RankType_RANK_TYPE_KVK_SECTOR_SCORE)),
			int64(rankActorAddScoreAsk.GetHomeSector()), sectorName, "", rankActorAddScoreAsk.GetHomeSector(), rankActorAddScoreAsk.GetScoreDelta(), rankActorAddScoreAsk.GetKillsDelta(), nowMillis,
		)
	}

	// 2. 返回个人累计总积分
	return &rpcpb.RankActorAddScoreAnswer{Ok: true, PlayerTotal: playerTotal}, nil
}

/*
功能: HandleQueryCrossRankBoard 查询指定榜单 Top-N 条目及查询实体自身排名
*/
func (rankManager *RankManager) HandleQueryCrossRankBoard(
	rankActor *rankactor.RankActor,
	rankActorQueryAsk *rpcpb.RankActorQueryAsk,
) (*rpcpb.RankActorQueryAnswer, error) {
	// 1. 校验 Top-N 范围并从跳表读取排名条目
	rankActorState := rankActor.State
	topN := int(rankActorQueryAsk.GetTopN())
	if topN <= 0 || topN > 100 {
		topN = 50
	}
	rankBoard := rankManager.ensureBoard(rankActorState, rankActorQueryAsk.GetRankType())
	topEntries := rankBoard.List.TopN(topN)
	entries := make([]*clientpb.RankEntry, 0, len(topEntries))
	for entryIndex, skipListEntry := range topEntries {
		rankMeta := rankBoard.Meta[skipListEntry.Key]
		rankEntry := &clientpb.RankEntry{
			Rank:      int32(entryIndex + 1),
			EntityId:  skipListEntry.Key,
			Score:     skipListEntry.Score,
			UpdatedAt: skipListEntry.UpdatedAt,
		}
		if rankMeta != nil {
			rankEntry.Name = rankMeta.Name
			rankEntry.Tag = rankMeta.Tag
			rankEntry.SectorId = rankMeta.SectorID
		}
		entries = append(entries, rankEntry)
	}

	// 2. 若指定查询实体则额外定位其自身名次
	var myEntry *clientpb.RankEntry
	if rankActorQueryAsk.GetEntityId() > 0 {
		if rankPosition, skipListEntry, ok := rankBoard.List.GetRank(rankActorQueryAsk.GetEntityId()); ok {
			rankMeta := rankBoard.Meta[rankActorQueryAsk.GetEntityId()]
			myEntry = &clientpb.RankEntry{
				Rank:      int32(rankPosition),
				EntityId:  rankActorQueryAsk.GetEntityId(),
				Score:     skipListEntry.Score,
				UpdatedAt: skipListEntry.UpdatedAt,
			}
			if rankMeta != nil {
				myEntry.Name = rankMeta.Name
				myEntry.Tag = rankMeta.Tag
				myEntry.SectorId = rankMeta.SectorID
			}
		}
	}

	// 3. 序列化客户端排行榜响应载荷并返回
	rankListRespBytes, _ := proto.Marshal(&clientpb.RankListResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		RankType: clientpb.RankType(rankActorQueryAsk.GetRankType()),
		Entries:  entries,
		MyEntry:  myEntry,
	})
	return &rpcpb.RankActorQueryAnswer{Ok: true, PayloadRaw: rankListRespBytes}, nil
}

/*
功能: HandleResetCrossRankBoards 新赛季重置全部跨服跳表排行榜
*/
func (rankManager *RankManager) HandleResetCrossRankBoards(
	rankActor *rankactor.RankActor,
	_ *rpcpb.RankActorResetAsk,
) (*rpcpb.RankActorResetAnswer, error) {
	rankActor.State.Boards = make(map[int32]*rankmodel.RankBoard)
	return &rpcpb.RankActorResetAnswer{Ok: true}, nil
}

/*
功能: HandleExportCrossRankSnapshot 导出个人榜与区服榜完整有序快照供 KvK 赛季结算与展示使用
*/
func (rankManager *RankManager) HandleExportCrossRankSnapshot(
	rankActor *rankactor.RankActor,
	_ *rpcpb.RankActorExportAsk,
) (*rpcpb.RankActorExportAnswer, error) {
	// 1. 获取个人积分榜与区服阵营榜跳表实例
	rankActorState := rankActor.State
	playerBoard := rankManager.ensureBoard(rankActorState, int32(clientpb.RankType_RANK_TYPE_KVK_PLAYER_SCORE))
	sectorBoard := rankManager.ensureBoard(rankActorState, int32(clientpb.RankType_RANK_TYPE_KVK_SECTOR_SCORE))

	// 2. 按跳表名次顺序导出个人榜全部元数据条目
	players := make([]*rpcpb.RankActorMetaItem, 0, playerBoard.List.Len())
	for _, skipListEntry := range playerBoard.List.All() {
		if rankMeta := playerBoard.Meta[skipListEntry.Key]; rankMeta != nil {
			players = append(players, &rpcpb.RankActorMetaItem{
				EntityId:  rankMeta.EntityID,
				Name:      rankMeta.Name,
				Tag:       rankMeta.Tag,
				SectorId:  rankMeta.SectorID,
				Score:     rankMeta.Score,
				Kills:     rankMeta.Kills,
				UpdatedAt: rankMeta.UpdatedAt,
			})
		}
	}

	// 3. 按跳表名次顺序导出区服阵营榜全部元数据条目并返回
	sectors := make([]*rpcpb.RankActorMetaItem, 0, sectorBoard.List.Len())
	for _, skipListEntry := range sectorBoard.List.All() {
		if rankMeta := sectorBoard.Meta[skipListEntry.Key]; rankMeta != nil {
			sectors = append(sectors, &rpcpb.RankActorMetaItem{
				EntityId:  rankMeta.EntityID,
				Name:      rankMeta.Name,
				Tag:       rankMeta.Tag,
				SectorId:  rankMeta.SectorID,
				Score:     rankMeta.Score,
				Kills:     rankMeta.Kills,
				UpdatedAt: rankMeta.UpdatedAt,
			})
		}
	}
	return &rpcpb.RankActorExportAnswer{
		Ok:      true,
		Players: players,
		Sectors: sectors,
	}, nil
}

/*
功能: resolveSectorName 根据逻辑区服号从全局 db_sector 动态解析区服展示名称
*/
func (rankManager *RankManager) resolveSectorName(sectorID int32) string {
	if sectorID > 0 && mongo.Db.DbSector != nil {
		if sectorDoc, err := mongo.Db.DbSector.FindOne(sectorID); err == nil && sectorDoc != nil && sectorDoc.Name != "" {
			return sectorDoc.Name
		}
	}
	if sectorID > 0 {
		return fmt.Sprintf("%d服", sectorID)
	}
	return "未知区服"
}

/*
功能: HandleShutdownCrossRank 优雅停服关闭 RankActor
*/
func (rankManager *RankManager) HandleShutdownCrossRank(rankActor *rankactor.RankActor) (*rpcpb.CenterCrossRankShutdownAnswer, error) {
	rankActor.Close()
	return &rpcpb.CenterCrossRankShutdownAnswer{Ok: true}, nil
}
