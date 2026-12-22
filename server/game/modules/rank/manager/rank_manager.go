package manager

import (
	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/datastructure/skiplist"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/db/rank"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	rankactor "simplegoactor/server/game/modules/rank/actor"
	rankmodel "simplegoactor/server/game/modules/rank/model"
)

/*
在 ServerRankActor 邮箱内维护本服个人战力/击杀/联盟战力内存跳表并 30s 异步落库
*/
type RankManager struct{}

/*
功能: ensureLocalBoard 确保指定本服榜类型的内存跳表与元数据映射已初始化
*/
func ensureLocalBoard(rankState *rankactor.ServerRankActorState, rankType int32) *rankmodel.LocalRankBoard {
	// 1. 懒初始化顶层榜单映射表
	if rankState.Boards == nil {
		rankState.Boards = make(map[int32]*rankmodel.LocalRankBoard)
	}
	// 2. 获取或新建指定榜单类型的内存跳表与元数据表
	rankBoard, ok := rankState.Boards[rankType]
	if !ok {
		rankBoard = &rankmodel.LocalRankBoard{
			List: skiplist.New[int64](),
			Meta: make(map[int64]*rank.SlgRankEntry),
		}
		rankState.Boards[rankType] = rankBoard
	}
	return rankBoard
}

/*
功能: ensureLoaded 若 Actor 内存状态尚未加载则从 MongoDB 懒加载持久化数据
*/
func (rankManager *RankManager) ensureLoaded(rankState *rankactor.ServerRankActorState) {
	// 1. 若已完成初始化加载则直接跳过，否则初始化内存容器
	if rankState.Loaded {
		return
	}
	rankState.Loaded = true
	rankState.Boards = make(map[int32]*rankmodel.LocalRankBoard)
	if mongo.Db.DbSlgRank == nil {
		return
	}
	// 2. 从本服 MongoDB 加载全部榜单文档并重建内存跳表与元数据索引
	rankDocs, err := mongo.Db.DbSlgRank.FindMany(mongo.All[db.DbSlgRank](), mongo.NoSort[db.DbSlgRank](), 20)
	if err != nil {
		return
	}
	for _, rankDoc := range rankDocs {
		rankBoard := ensureLocalBoard(rankState, rankDoc.RankType)
		for i := range rankDoc.Entries {
			entry := rankDoc.Entries[i]
			copiedEntry := entry
			rankBoard.Meta[entry.EntityID] = &copiedEntry
			rankBoard.List.Upsert(entry.EntityID, entry.Score, entry.UpdatedAt)
		}
	}
}

/*
功能: flushAll 将内存中全部脏排行榜快照批量持久化落盘至 MongoDB
*/
func (rankManager *RankManager) flushAll(rankState *rankactor.ServerRankActorState, force bool) {
	// 1. 校验数据库句柄与榜单状态表可用性
	if mongo.Db.DbSlgRank == nil || rankState.Boards == nil {
		return
	}
	// 2. 遍历各内存榜单，将脏榜（或强制刷盘时的全量榜单）按跳表顺序落盘至 MongoDB
	nowMillis := clock.NowMillis()
	for rankType, rankBoard := range rankState.Boards {
		if !force && !rankBoard.Dirty {
			continue
		}
		allItems := rankBoard.List.All()
		entries := make([]rank.SlgRankEntry, 0, len(allItems))
		for _, item := range allItems {
			if meta := rankBoard.Meta[item.Key]; meta != nil {
				entries = append(entries, *meta)
			}
		}
		_ = mongo.Db.DbSlgRank.Replace(rankType, &db.DbSlgRank{
			RankType:  rankType,
			Entries:   entries,
			UpdatedAt: nowMillis,
		})
		rankBoard.Dirty = false
	}
}

/*
功能: HandleUpsertServerRankScore 更新或插入本服排行榜实体积分与展示元数据
*/
func (rankManager *RankManager) HandleUpsertServerRankScore(
	serverRankActor *rankactor.ServerRankActor,
	serverRankUpsertAsk *rpcpb.ServerRankUpsertAsk,
) (*rpcpb.ServerRankUpsertAnswer, error) {
	// 1. 懒加载榜单并校验实体 ID 有效性
	rankManager.ensureLoaded(serverRankActor.State)
	if serverRankUpsertAsk.GetEntityId() <= 0 {
		return &rpcpb.ServerRankUpsertAnswer{Ok: true}, nil
	}
	// 2. 更新实体展示元数据、写入跳表分值并标记榜单为脏
	nowMillis := clock.NowMillis()
	rankBoard := ensureLocalBoard(serverRankActor.State, serverRankUpsertAsk.GetRankType())
	rankBoard.Meta[serverRankUpsertAsk.GetEntityId()] = &rank.SlgRankEntry{
		EntityID:  serverRankUpsertAsk.GetEntityId(),
		Name:      serverRankUpsertAsk.GetName(),
		Tag:       serverRankUpsertAsk.GetTag(),
		SectorID:  serverRankUpsertAsk.GetSectorId(),
		Score:     serverRankUpsertAsk.GetScore(),
		UpdatedAt: nowMillis,
	}
	rankBoard.List.Upsert(serverRankUpsertAsk.GetEntityId(), serverRankUpsertAsk.GetScore(), nowMillis)
	rankBoard.Dirty = true
	return &rpcpb.ServerRankUpsertAnswer{Ok: true}, nil
}

/*
功能: HandleDeleteServerRankEntity 从本服指定榜单或全部榜单摘除已迁出或失效实体
*/
func (rankManager *RankManager) HandleDeleteServerRankEntity(
	serverRankActor *rankactor.ServerRankActor,
	serverRankDeleteAsk *rpcpb.ServerRankDeleteAsk,
) (*rpcpb.ServerRankDeleteAnswer, error) {
	// 1. 确保本服榜单已从数据库懒加载完毕
	rankManager.ensureLoaded(serverRankActor.State)
	rankState := serverRankActor.State
	// 2. 按是否指定榜单类型执行全榜摘除或单榜摘除，并清理元数据与标记脏态
	if serverRankDeleteAsk.GetRankType() <= 0 {
		for _, rankBoard := range rankState.Boards {
			if rankBoard.List.Delete(serverRankDeleteAsk.GetEntityId()) {
				delete(rankBoard.Meta, serverRankDeleteAsk.GetEntityId())
				rankBoard.Dirty = true
			}
		}
	} else {
		rankBoard := ensureLocalBoard(rankState, serverRankDeleteAsk.GetRankType())
		if rankBoard.List.Delete(serverRankDeleteAsk.GetEntityId()) {
			delete(rankBoard.Meta, serverRankDeleteAsk.GetEntityId())
			rankBoard.Dirty = true
		}
	}
	return &rpcpb.ServerRankDeleteAnswer{Ok: true}, nil
}

/*
功能: HandleQueryServerRankBoard 查询本服指定榜单 Top-N 与自身当前名次
*/
func (rankManager *RankManager) HandleQueryServerRankBoard(
	serverRankActor *rankactor.ServerRankActor,
	serverRankQueryAsk *rpcpb.ServerRankQueryAsk,
) (*rpcpb.ServerRankQueryAnswer, error) {
	// 1. 懒加载榜单并从内存跳表读取 Top-N 列表
	rankManager.ensureLoaded(serverRankActor.State)
	topN := int(serverRankQueryAsk.GetTopN())
	if topN <= 0 || topN > 100 {
		topN = 50
	}
	rankBoard := ensureLocalBoard(serverRankActor.State, serverRankQueryAsk.GetRankType())
	topItems := rankBoard.List.TopN(topN)
	entries := make([]*clientpb.RankEntry, 0, len(topItems))
	for index, item := range topItems {
		meta := rankBoard.Meta[item.Key]
		entry := &clientpb.RankEntry{
			Rank:      int32(index + 1),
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

	// 2. 若指定查询实体则额外获取其自身排名条目
	var myEntry *clientpb.RankEntry
	if serverRankQueryAsk.GetEntityId() > 0 {
		if rankPosition, item, ok := rankBoard.List.GetRank(serverRankQueryAsk.GetEntityId()); ok {
			meta := rankBoard.Meta[serverRankQueryAsk.GetEntityId()]
			myEntry = &clientpb.RankEntry{
				Rank:      int32(rankPosition),
				EntityId:  serverRankQueryAsk.GetEntityId(),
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

	// 3. 序列化客户端排行榜响应并返回
	payloadBytes, _ := proto.Marshal(&clientpb.RankListResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		RankType: clientpb.RankType(serverRankQueryAsk.GetRankType()),
		Entries:  entries,
		MyEntry:  myEntry,
	})
	return &rpcpb.ServerRankQueryAnswer{Ok: true, PayloadRaw: payloadBytes}, nil
}

/*
功能: HandleFlushServerRankBoards 30 秒周期将脏本服排行榜快照持久化至 MongoDB
*/
func (rankManager *RankManager) HandleFlushServerRankBoards(
	serverRankActor *rankactor.ServerRankActor,
	_ *rpcpb.ServerRankFlushAsk,
) (*rpcpb.ServerRankFlushAnswer, error) {
	rankManager.ensureLoaded(serverRankActor.State)
	rankManager.flushAll(serverRankActor.State, false)
	return &rpcpb.ServerRankFlushAnswer{Ok: true}, nil
}

/*
功能: HandleShutdownServerRank 停服全量刷盘并关闭 ServerRankActor
*/
func (rankManager *RankManager) HandleShutdownServerRank(serverRankActor *rankactor.ServerRankActor) (*rpcpb.ServerRankShutdownAnswer, error) {
	if serverRankActor.State != nil {
		rankManager.flushAll(serverRankActor.State, true)
	}
	serverRankActor.Close()
	return &rpcpb.ServerRankShutdownAnswer{Ok: true}, nil
}
