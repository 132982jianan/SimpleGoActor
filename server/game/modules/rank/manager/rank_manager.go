package manager

import (
	"encoding/json"

	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/datastructure/skiplist"
	"simplegoactor/server/common/db"
	ranksub "simplegoactor/server/common/db/subdoc/rank"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	rankactor "simplegoactor/server/game/modules/rank/actor"
)

const (
	LocalRankOpUpsert int32 = 1 //更新或插入本服排行榜实体积分与展示元数据
	LocalRankOpDelete int32 = 2 //从本服排行榜摘除已迁出或失效实体
	LocalRankOpQuery  int32 = 3 //查询本服排行榜 Top-N 与指定实体自身名次
	LocalRankOpFlush  int32 = 4 //定时将脏排行榜内存跳表快照持久化至 MongoDB
)

/*
在 ServerRankActor 邮箱内维护本服个人战力/击杀/联盟战力内存跳表并 30s 异步落库
*/
type RankManager struct{}

/*
功能: ensureLocalBoard 确保指定本服榜类型的内存跳表与元数据映射已初始化
*/
func ensureLocalBoard(state *rankactor.ServerRankActorState, rankType int32) *rankactor.LocalRankBoard {
	if state.Boards == nil {
		state.Boards = make(map[int32]*rankactor.LocalRankBoard)
	}
	b, ok := state.Boards[rankType]
	if !ok {
		b = &rankactor.LocalRankBoard{
			List: skiplist.New[int64](),
			Meta: make(map[int64]*ranksub.SlgRankEntry),
		}
		state.Boards[rankType] = b
	}
	return b
}

/*
功能: ensureLoaded 若 Actor 内存状态尚未加载则从 MongoDB 懒加载持久化数据
*/
func (rankManager *RankManager) ensureLoaded(state *rankactor.ServerRankActorState) {
	if state.Loaded {
		return
	}
	state.Loaded = true
	state.Boards = make(map[int32]*rankactor.LocalRankBoard)
	if mongo.Db.DbSlgRank == nil {
		return
	}
	docs, err := mongo.Db.DbSlgRank.FindMany(bson.M{}, nil, 20)
	if err != nil {
		return
	}
	for _, doc := range docs {
		b := ensureLocalBoard(state, doc.RankType)
		for i := range doc.Entries {
			e := doc.Entries[i]
			copied := e
			b.Meta[e.EntityID] = &copied
			b.List.Upsert(e.EntityID, e.Score, e.UpdatedAt)
		}
	}
}

/*
功能: flushAll 将内存中全部脏排行榜快照批量持久化落盘至 MongoDB
*/
func (rankManager *RankManager) flushAll(state *rankactor.ServerRankActorState, force bool) {
	if mongo.Db.DbSlgRank == nil || state.Boards == nil {
		return
	}
	nowMs := clock.NowMillis()
	for rankType, board := range state.Boards {
		if !force && !board.Dirty {
			continue
		}
		all := board.List.All()
		entries := make([]ranksub.SlgRankEntry, 0, len(all))
		for _, item := range all {
			if m := board.Meta[item.Key]; m != nil {
				entries = append(entries, *m)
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
功能: HandleServerRankOp 在 ServerRankActor 邮箱内串行处理跳表更新、迁服摘除、Top-N 查询与 30s 刷盘
*/
func (rankManager *RankManager) HandleServerRankOp(
	rankActor *rankactor.ServerRankActor,
	ask *rpcpb.ServerRankOpAsk,
) (*rpcpb.ServerRankOpAnswer, error) {
	rankManager.ensureLoaded(rankActor.State)
	state := rankActor.State

	switch ask.GetOpType() {
	case LocalRankOpUpsert:
		var req struct {
			RankType int32  `json:"rankType"`
			EntityID int64  `json:"entityId"`
			Name     string `json:"name"`
			Tag      string `json:"tag"`
			SectorID int32  `json:"sectorId"`
			Score    int64  `json:"score"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		if req.EntityID <= 0 {
			return &rpcpb.ServerRankOpAnswer{Ok: true}, nil
		}
		nowMs := clock.NowMillis()
		b := ensureLocalBoard(state, req.RankType)
		b.Meta[req.EntityID] = &ranksub.SlgRankEntry{
			EntityID:  req.EntityID,
			Name:      req.Name,
			Tag:       req.Tag,
			SectorID:  req.SectorID,
			Score:     req.Score,
			UpdatedAt: nowMs,
		}
		b.List.Upsert(req.EntityID, req.Score, nowMs)
		b.Dirty = true
		return &rpcpb.ServerRankOpAnswer{Ok: true}, nil

	case LocalRankOpDelete:
		var req struct {
			RankType int32 `json:"rankType"`
			EntityID int64 `json:"entityId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		if req.RankType <= 0 {
			for _, b := range state.Boards {
				if b.List.Delete(req.EntityID) {
					delete(b.Meta, req.EntityID)
					b.Dirty = true
				}
			}
		} else {
			b := ensureLocalBoard(state, req.RankType)
			if b.List.Delete(req.EntityID) {
				delete(b.Meta, req.EntityID)
				b.Dirty = true
			}
		}
		return &rpcpb.ServerRankOpAnswer{Ok: true}, nil

	case LocalRankOpQuery:
		var req struct {
			RankType int32 `json:"rankType"`
			TopN     int32 `json:"topN"`
			EntityID int64 `json:"entityId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		topN := int(req.TopN)
		if topN <= 0 || topN > 100 {
			topN = 50
		}
		b := ensureLocalBoard(state, req.RankType)
		top := b.List.TopN(topN)
		entries := make([]*clientpb.RankEntry, 0, len(top))
		for idx, item := range top {
			meta := b.Meta[item.Key]
			e := &clientpb.RankEntry{
				Rank:      int32(idx + 1),
				EntityId:  item.Key,
				Score:     item.Score,
				UpdatedAt: item.UpdatedAt,
			}
			if meta != nil {
				e.Name = meta.Name
				e.Tag = meta.Tag
				e.SectorId = meta.SectorID
			}
			entries = append(entries, e)
		}
		var myEntry *clientpb.RankEntry
		if req.EntityID > 0 {
			if r, item, ok := b.List.GetRank(req.EntityID); ok {
				meta := b.Meta[req.EntityID]
				myEntry = &clientpb.RankEntry{
					Rank:      int32(r),
					EntityId:  req.EntityID,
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
		raw, _ := proto.Marshal(&clientpb.RankListResp{
			Code:     clientpb.ErrorCode_ERROR_CODE_OK,
			RankType: clientpb.RankType(req.RankType),
			Entries:  entries,
			MyEntry:  myEntry,
		})
		return &rpcpb.ServerRankOpAnswer{Ok: true, Payload: raw}, nil

	case LocalRankOpFlush:
		rankManager.flushAll(state, false)
		return &rpcpb.ServerRankOpAnswer{Ok: true}, nil
	}

	return &rpcpb.ServerRankOpAnswer{Ok: false}, nil
}

/*
功能: HandleServerRankShutdown 停服全量刷盘并关闭 ServerRankActor
*/
func (rankManager *RankManager) HandleServerRankShutdown(rankActor *rankactor.ServerRankActor) (*rpcpb.ServerRankShutdownAnswer, error) {
	if rankActor.State != nil {
		rankManager.flushAll(rankActor.State, true)
	}
	rankActor.Close()
	return &rpcpb.ServerRankShutdownAnswer{Ok: true}, nil
}
