package manager

import (
	"encoding/json"

	"google.golang.org/protobuf/proto"

	rankactor "simplegoactor/server/center/modules/crossrank/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/datastructure/skiplist"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

const (
	CrossRankOpAddScore int32 = 1
	CrossRankOpQuery    int32 = 2
	CrossRankOpReset    int32 = 3
	CrossRankOpExport   int32 = 4
)

/*
在 CrossRankActor 邮箱内维护 KvK 个人/联盟/区服内存跳表三榜
*/
type CrossRankManager struct{}

/*
功能: ensureBoard 确保指定跨服榜类型的内存跳表与元数据映射已初始化
*/
func ensureBoard(state *rankactor.CrossRankActorState, rankType int32) *rankactor.CrossRankBoard {
	if state.Boards == nil {
		state.Boards = make(map[int32]*rankactor.CrossRankBoard)
	}
	board, ok := state.Boards[rankType]
	if !ok {
		board = &rankactor.CrossRankBoard{
			List: skiplist.New[int64](),
			Meta: make(map[int64]*rankactor.CrossRankMeta),
		}
		state.Boards[rankType] = board
	}
	return board
}

/*
功能: upsertAdd 在内存跳表中按增量更新指定实体的积分并同步元数据
*/
func upsertAdd(board *rankactor.CrossRankBoard, entityID int64, name string, tag string, sectorID int32, scoreDelta int64, killsDelta int64, nowMs int64) int64 {
	if entityID <= 0 {
		return 0
	}
	meta, exists := board.Meta[entityID]
	if !exists {
		meta = &rankactor.CrossRankMeta{
			EntityID: entityID,
			Name:     name,
			Tag:      tag,
			SectorID: sectorID,
		}
		board.Meta[entityID] = meta
	}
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
	board.List.Upsert(entityID, meta.Score, nowMs)
	return meta.Score
}

/*
功能: HandleCrossRankOp 处理跨服跳表积分上报、Top-N 排名查询与赛季重置
*/
func (crossRankManager *CrossRankManager) HandleCrossRankOp(
	rankActor *rankactor.CrossRankActor,
	ask *rpcpb.CenterCrossRankOpAsk,
) (*rpcpb.CenterCrossRankOpAnswer, error) {
	state := rankActor.State
	nowMs := clock.NowMillis()

	switch ask.GetOpType() {
	case CrossRankOpAddScore:
		var req struct {
			PlayerID     int64  `json:"playerId"`
			PlayerName   string `json:"playerName"`
			AllianceID   int64  `json:"allianceId"`
			AllianceName string `json:"allianceName"`
			AllianceTag  string `json:"allianceTag"`
			HomeSector   int32  `json:"homeSector"`
			ScoreDelta   int64  `json:"scoreDelta"`
			KillsDelta   int64  `json:"killsDelta"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)

		playerTotal := upsertAdd(
			ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_PLAYER_SCORE)),
			req.PlayerID, req.PlayerName, req.AllianceTag, req.HomeSector, req.ScoreDelta, req.KillsDelta, nowMs,
		)
		if req.AllianceID > 0 {
			upsertAdd(
				ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_ALLIANCE_SCORE)),
				req.AllianceID, req.AllianceName, req.AllianceTag, req.HomeSector, req.ScoreDelta, req.KillsDelta, nowMs,
			)
		}
		if req.HomeSector > 0 {
			sectorName := "1服 · 荣耀王国"
			if req.HomeSector == 2 {
				sectorName = "2服 · 苍穹帝国"
			}
			upsertAdd(
				ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_SECTOR_SCORE)),
				int64(req.HomeSector), sectorName, "", req.HomeSector, req.ScoreDelta, req.KillsDelta, nowMs,
			)
		}
		out, _ := json.Marshal(map[string]any{"playerTotal": playerTotal})
		return &rpcpb.CenterCrossRankOpAnswer{Ok: true, Payload: out}, nil

	case CrossRankOpQuery:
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
		board := ensureBoard(state, req.RankType)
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

		var myEntry *clientpb.RankEntry
		if req.EntityID > 0 {
			if r, item, ok := board.List.GetRank(req.EntityID); ok {
				meta := board.Meta[req.EntityID]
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

		respBytes, _ := proto.Marshal(&clientpb.RankListResp{
			Code:     clientpb.ErrorCode_ERROR_CODE_OK,
			RankType: clientpb.RankType(req.RankType),
			Entries:  entries,
			MyEntry:  myEntry,
		})
		return &rpcpb.CenterCrossRankOpAnswer{Ok: true, Payload: respBytes}, nil

	case CrossRankOpReset:
		state.Boards = make(map[int32]*rankactor.CrossRankBoard)
		return &rpcpb.CenterCrossRankOpAnswer{Ok: true}, nil

	case CrossRankOpExport:
		playerBoard := ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_PLAYER_SCORE))
		sectorBoard := ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_SECTOR_SCORE))
		players := make([]rankactor.CrossRankMeta, 0, playerBoard.List.Len())
		for _, item := range playerBoard.List.All() {
			if m := playerBoard.Meta[item.Key]; m != nil {
				players = append(players, *m)
			}
		}
		sectors := make([]rankactor.CrossRankMeta, 0, sectorBoard.List.Len())
		for _, item := range sectorBoard.List.All() {
			if m := sectorBoard.Meta[item.Key]; m != nil {
				sectors = append(sectors, *m)
			}
		}
		out, _ := json.Marshal(map[string]any{
			"players": players,
			"sectors": sectors,
		})
		return &rpcpb.CenterCrossRankOpAnswer{Ok: true, Payload: out}, nil
	}

	return &rpcpb.CenterCrossRankOpAnswer{Ok: false}, nil
}

/*
功能: HandleCrossRankShutdown 停服关闭跨服跳表排行 Actor
*/
func (crossRankManager *CrossRankManager) HandleCrossRankShutdown(rankActor *rankactor.CrossRankActor) (*rpcpb.CenterCrossRankShutdownAnswer, error) {
	rankActor.Close()
	return &rpcpb.CenterCrossRankShutdownAnswer{Ok: true}, nil
}
