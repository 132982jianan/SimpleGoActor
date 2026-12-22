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
func ensureLocalBoard(state *rankactor.ServerRankActorState, rankType int32) *rankmodel.LocalRankBoard {
	// 1. 懒初始化顶层榜单映射表
	if state.Boards == nil {
		state.Boards = make(map[int32]*rankmodel.LocalRankBoard)
	}
	// 2. 获取或新建指定榜单类型的内存跳表与元数据表
	board, ok := state.Boards[rankType]
	if !ok {
		board = &rankmodel.LocalRankBoard{
			List: skiplist.New[int64](),
			Meta: make(map[int64]*rank.SlgRankEntry),
		}
		state.Boards[rankType] = board
	}
	return board
}

/*
功能: ensureLoaded 若 Actor 内存状态尚未加载则从 MongoDB 懒加载持久化数据
*/
func (rankManager *RankManager) ensureLoaded(state *rankactor.ServerRankActorState) {
	// 1. 若已完成初始化加载则直接跳过，否则初始化内存容器
	if state.Loaded {
		return
	}
	state.Loaded = true
	state.Boards = make(map[int32]*rankmodel.LocalRankBoard)
	if mongo.Db.DbSlgRank == nil {
		return
	}
	// 2. 从本服 MongoDB 加载全部榜单文档并重建内存跳表与元数据索引
	docs, err := mongo.Db.DbSlgRank.FindMany(mongo.All[db.DbSlgRank](), mongo.NoSort[db.DbSlgRank](), 20)
	if err != nil {
		return
	}
	for _, doc := range docs {
		board := ensureLocalBoard(state, doc.RankType)
		for i := range doc.Entries {
			entry := doc.Entries[i]
			copied := entry
			board.Meta[entry.EntityID] = &copied
			board.List.Upsert(entry.EntityID, entry.Score, entry.UpdatedAt)
		}
	}
}

/*
功能: flushAll 将内存中全部脏排行榜快照批量持久化落盘至 MongoDB
*/
func (rankManager *RankManager) flushAll(state *rankactor.ServerRankActorState, force bool) {
	// 1. 校验数据库句柄与榜单状态表可用性
	if mongo.Db.DbSlgRank == nil || state.Boards == nil {
		return
	}
	// 2. 遍历各内存榜单，将脏榜（或强制刷盘时的全量榜单）按跳表顺序落盘至 MongoDB
	nowMs := clock.NowMillis()
	for rankType, board := range state.Boards {
		if !force && !board.Dirty {
			continue
		}
		all := board.List.All()
		entries := make([]rank.SlgRankEntry, 0, len(all))
		for _, item := range all {
			if meta := board.Meta[item.Key]; meta != nil {
				entries = append(entries, *meta)
			}
		}
		_ = mongo.Db.DbSlgRank.Replace(rankType, &db.DbSlgRank{
			RankType:  rankType,
			Entries:   entries,
			UpdatedAt: nowMs,
		})
		board.Dirty = false
	}
}

/*
功能: HandleUpsertServerRankScore 更新或插入本服排行榜实体积分与展示元数据
*/
func (rankManager *RankManager) HandleUpsertServerRankScore(
	rankActor *rankactor.ServerRankActor,
	ask *rpcpb.ServerRankUpsertAsk,
) (*rpcpb.ServerRankUpsertAnswer, error) {
	// 1. 懒加载榜单并校验实体 ID 有效性
	rankManager.ensureLoaded(rankActor.State)
	if ask.GetEntityId() <= 0 {
		return &rpcpb.ServerRankUpsertAnswer{Ok: true}, nil
	}
	// 2. 更新实体展示元数据、写入跳表分值并标记榜单为脏
	nowMs := clock.NowMillis()
	board := ensureLocalBoard(rankActor.State, ask.GetRankType())
	board.Meta[ask.GetEntityId()] = &rank.SlgRankEntry{
		EntityID:  ask.GetEntityId(),
		Name:      ask.GetName(),
		Tag:       ask.GetTag(),
		SectorID:  ask.GetSectorId(),
		Score:     ask.GetScore(),
		UpdatedAt: nowMs,
	}
	board.List.Upsert(ask.GetEntityId(), ask.GetScore(), nowMs)
	board.Dirty = true
	return &rpcpb.ServerRankUpsertAnswer{Ok: true}, nil
}

/*
功能: HandleDeleteServerRankEntity 从本服指定榜单或全部榜单摘除已迁出或失效实体
*/
func (rankManager *RankManager) HandleDeleteServerRankEntity(
	rankActor *rankactor.ServerRankActor,
	ask *rpcpb.ServerRankDeleteAsk,
) (*rpcpb.ServerRankDeleteAnswer, error) {
	// 1. 确保本服榜单已从数据库懒加载完毕
	rankManager.ensureLoaded(rankActor.State)
	state := rankActor.State
	// 2. 按是否指定榜单类型执行全榜摘除或单榜摘除，并清理元数据与标记脏态
	if ask.GetRankType() <= 0 {
		for _, board := range state.Boards {
			if board.List.Delete(ask.GetEntityId()) {
				delete(board.Meta, ask.GetEntityId())
				board.Dirty = true
			}
		}
	} else {
		board := ensureLocalBoard(state, ask.GetRankType())
		if board.List.Delete(ask.GetEntityId()) {
			delete(board.Meta, ask.GetEntityId())
			board.Dirty = true
		}
	}
	return &rpcpb.ServerRankDeleteAnswer{Ok: true}, nil
}

/*
功能: HandleQueryServerRankBoard 查询本服指定榜单 Top-N 与自身当前名次
*/
func (rankManager *RankManager) HandleQueryServerRankBoard(
	rankActor *rankactor.ServerRankActor,
	ask *rpcpb.ServerRankQueryAsk,
) (*rpcpb.ServerRankQueryAnswer, error) {
	// 1. 懒加载榜单并从内存跳表读取 Top-N 列表
	rankManager.ensureLoaded(rankActor.State)
	topN := int(ask.GetTopN())
	if topN <= 0 || topN > 100 {
		topN = 50
	}
	board := ensureLocalBoard(rankActor.State, ask.GetRankType())
	top := board.List.TopN(topN)
	entries := make([]*clientpb.RankEntry, 0, len(top))
	for idx, item := range top {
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

	// 2. 若指定查询实体则额外获取其自身排名条目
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

	// 3. 序列化客户端排行榜响应并返回
	raw, _ := proto.Marshal(&clientpb.RankListResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		RankType: clientpb.RankType(ask.GetRankType()),
		Entries:  entries,
		MyEntry:  myEntry,
	})
	return &rpcpb.ServerRankQueryAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleFlushServerRankBoards 30 秒周期将脏本服排行榜快照持久化至 MongoDB
*/
func (rankManager *RankManager) HandleFlushServerRankBoards(
	rankActor *rankactor.ServerRankActor,
	_ *rpcpb.ServerRankFlushAsk,
) (*rpcpb.ServerRankFlushAnswer, error) {
	rankManager.ensureLoaded(rankActor.State)
	rankManager.flushAll(rankActor.State, false)
	return &rpcpb.ServerRankFlushAnswer{Ok: true}, nil
}

/*
功能: HandleShutdownServerRank 停服全量刷盘并关闭 ServerRankActor
*/
func (rankManager *RankManager) HandleShutdownServerRank(rankActor *rankactor.ServerRankActor) (*rpcpb.ServerRankShutdownAnswer, error) {
	if rankActor.State != nil {
		rankManager.flushAll(rankActor.State, true)
	}
	rankActor.Close()
	return &rpcpb.ServerRankShutdownAnswer{Ok: true}, nil
}
