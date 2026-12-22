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
func (rankManager *RankManager) ensureBoard(state *rankactor.RankActorState, rankType int32) *rankmodel.RankBoard {
	// 1. 初始化榜单总表容器（如尚未创建）
	if state.Boards == nil {
		state.Boards = make(map[int32]*rankmodel.RankBoard)
	}

	// 2. 获取或新建指定榜类型的跳表与元数据映射
	board, ok := state.Boards[rankType]
	if !ok {
		board = &rankmodel.RankBoard{
			List: skiplist.New[int64](),
			Meta: make(map[int64]*rankmodel.RankMeta),
		}
		state.Boards[rankType] = board
	}
	return board
}

/*
功能: upsertAdd 在内存跳表中按增量更新指定实体的积分并同步元数据
*/
func (rankManager *RankManager) upsertAdd(
	board *rankmodel.RankBoard,
	entityID int64,
	name string,
	tag string,
	sectorID int32,
	scoreDelta int64,
	killsDelta int64,
	nowMs int64,
) int64 {
	// 1. 校验实体ID并获取或初始化元数据记录
	if entityID <= 0 {
		return 0
	}
	meta, exists := board.Meta[entityID]
	if !exists {
		meta = &rankmodel.RankMeta{
			EntityID: entityID,
			Name:     name,
			Tag:      tag,
			SectorID: sectorID,
		}
		board.Meta[entityID] = meta
	}

	// 2. 同步最新名称、标签、所属区服并累加积分与击杀数
	if name != "" {
		meta.Name = name
	}
	if tag != "" {
		meta.Tag = tag
	}
	if sectorID > 0 {
		meta.SectorID = sectorID
	}
	meta.Score += scoreDelta
	meta.Kills += killsDelta
	meta.UpdatedAt = nowMs

	// 3. 写入内存跳表重排位置并返回最新总积分
	board.List.Upsert(entityID, meta.Score, nowMs)
	return meta.Score
}

/*
功能: HandleAddCrossRankScore 增量累计个人、联盟与区服阵营三榜跳表积分
*/
func (rankManager *RankManager) HandleAddCrossRankScore(
	rankActor *rankactor.RankActor,
	ask *rpcpb.RankActorAddScoreAsk,
) (*rpcpb.RankActorAddScoreAnswer, error) {
	// 1. 获取当前逻辑时钟并依次更新个人榜、联盟榜与区服阵营榜跳表节点
	state := rankActor.State
	nowMs := clock.NowMillis()
	playerTotal := rankManager.upsertAdd(
		rankManager.ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_PLAYER_SCORE)),
		ask.GetPlayerId(), ask.GetPlayerName(), ask.GetAllianceTag(), ask.GetHomeSector(), ask.GetScoreDelta(), ask.GetKillsDelta(), nowMs,
	)
	if ask.GetAllianceId() > 0 {
		rankManager.upsertAdd(
			rankManager.ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_ALLIANCE_SCORE)),
			ask.GetAllianceId(), ask.GetAllianceName(), ask.GetAllianceTag(), ask.GetHomeSector(), ask.GetScoreDelta(), ask.GetKillsDelta(), nowMs,
		)
	}
	if ask.GetHomeSector() > 0 {
		sectorName := rankManager.resolveSectorName(ask.GetHomeSector())
		rankManager.upsertAdd(
			rankManager.ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_SECTOR_SCORE)),
			int64(ask.GetHomeSector()), sectorName, "", ask.GetHomeSector(), ask.GetScoreDelta(), ask.GetKillsDelta(), nowMs,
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
	ask *rpcpb.RankActorQueryAsk,
) (*rpcpb.RankActorQueryAnswer, error) {
	// 1. 校验 Top-N 范围并从跳表读取排名条目
	state := rankActor.State
	topN := int(ask.GetTopN())
	if topN <= 0 || topN > 100 {
		topN = 50
	}
	board := rankManager.ensureBoard(state, ask.GetRankType())
	topEntries := board.List.TopN(topN)
	entries := make([]*clientpb.RankEntry, 0, len(topEntries))
	for idx, item := range topEntries {
		meta := board.Meta[item.Key]
		entry := &clientpb.RankEntry{
			Rank:      int32(idx + 1),
			EntityId:  item.Key,
			Score:     item.Score,
			UpdatedAt: item.UpdatedAt,
		}
		if meta != nil {
			entry.Name = meta.Name
			entry.Tag = meta.Tag
			entry.SectorId = meta.SectorID
		}
		entries = append(entries, entry)
	}

	// 2. 若指定查询实体则额外定位其自身名次
	var myEntry *clientpb.RankEntry
	if ask.GetEntityId() > 0 {
		if rankPos, item, ok := board.List.GetRank(ask.GetEntityId()); ok {
			meta := board.Meta[ask.GetEntityId()]
			myEntry = &clientpb.RankEntry{
				Rank:      int32(rankPos),
				EntityId:  ask.GetEntityId(),
				Score:     item.Score,
				UpdatedAt: item.UpdatedAt,
			}
			if meta != nil {
				myEntry.Name = meta.Name
				myEntry.Tag = meta.Tag
				myEntry.SectorId = meta.SectorID
			}
		}
	}

	// 3. 序列化客户端排行榜响应载荷并返回
	respBytes, _ := proto.Marshal(&clientpb.RankListResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		RankType: clientpb.RankType(ask.GetRankType()),
		Entries:  entries,
		MyEntry:  myEntry,
	})
	return &rpcpb.RankActorQueryAnswer{Ok: true, PayloadRaw: respBytes}, nil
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
	state := rankActor.State
	playerBoard := rankManager.ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_PLAYER_SCORE))
	sectorBoard := rankManager.ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_SECTOR_SCORE))

	// 2. 按跳表名次顺序导出个人榜全部元数据条目
	players := make([]*rpcpb.RankActorMetaItem, 0, playerBoard.List.Len())
	for _, item := range playerBoard.List.All() {
		if meta := playerBoard.Meta[item.Key]; meta != nil {
			players = append(players, &rpcpb.RankActorMetaItem{
				EntityId:  meta.EntityID,
				Name:      meta.Name,
				Tag:       meta.Tag,
				SectorId:  meta.SectorID,
				Score:     meta.Score,
				Kills:     meta.Kills,
				UpdatedAt: meta.UpdatedAt,
			})
		}
	}

	// 3. 按跳表名次顺序导出区服阵营榜全部元数据条目并返回
	sectors := make([]*rpcpb.RankActorMetaItem, 0, sectorBoard.List.Len())
	for _, item := range sectorBoard.List.All() {
		if meta := sectorBoard.Meta[item.Key]; meta != nil {
			sectors = append(sectors, &rpcpb.RankActorMetaItem{
				EntityId:  meta.EntityID,
				Name:      meta.Name,
				Tag:       meta.Tag,
				SectorId:  meta.SectorID,
				Score:     meta.Score,
				Kills:     meta.Kills,
				UpdatedAt: meta.UpdatedAt,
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
