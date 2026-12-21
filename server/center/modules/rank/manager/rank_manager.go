package manager

import (
	"encoding/json"

	"google.golang.org/protobuf/proto"

	rankactor "simplegoactor/server/center/modules/rank/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/datastructure/skiplist"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

const (
	RankOpAddScore int32 = 1 //增量上报 KvK 个人、联盟与区服阵营积分
	RankOpQuery    int32 = 2 //查询指定榜单 Top-N 与自身当前名次
	RankOpReset    int32 = 3 //新赛季重置全部内存跳表排行榜
	RankOpExport   int32 = 4 //导出个人与区服完整榜单快照供赛季结算使用
)

/*
Center 节点排行榜领域管理器，在 RankActor 邮箱内维护 KvK 个人/联盟/区服内存跳表三榜
*/
type RankManager struct{}

/*
功能: ensureBoard 确保指定榜类型的内存跳表与元数据映射已初始化
*/
func (rankManager *RankManager) ensureBoard(state *rankactor.RankActorState, rankType int32) *rankactor.RankBoard {
	if state.Boards == nil {
		state.Boards = make(map[int32]*rankactor.RankBoard)
	}
	board, ok := state.Boards[rankType]
	if !ok {
		board = &rankactor.RankBoard{
			List: skiplist.New[int64](),
			Meta: make(map[int64]*rankactor.RankMeta),
		}
		state.Boards[rankType] = board
	}
	return board
}

/*
功能: upsertAdd 在内存跳表中按增量更新指定实体的积分并同步元数据
*/
func (rankManager *RankManager) upsertAdd(
	board *rankactor.RankBoard,
	entityID int64,
	name string,
	tag string,
	sectorID int32,
	scoreDelta int64,
	killsDelta int64,
	nowMs int64,
) int64 {
	if entityID <= 0 {
		return 0
	}
	meta, exists := board.Meta[entityID]
	if !exists {
		meta = &rankactor.RankMeta{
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
功能: HandleRankOp 处理跨服跳表积分上报、Top-N 排名查询、快照导出与赛季重置
*/
func (rankManager *RankManager) HandleRankOp(
	rankActor *rankactor.RankActor,
	ask *rpcpb.CenterCrossRankOpAsk,
) (*rpcpb.CenterCrossRankOpAnswer, error) {
	state := rankActor.State
	nowMs := clock.NowMillis()

	switch ask.GetOpType() {
	case RankOpAddScore:
		return rankManager.handleAddScoreOp(state, ask.GetPayload(), nowMs)
	case RankOpQuery:
		return rankManager.handleQueryOp(state, ask.GetPayload())
	case RankOpReset:
		state.Boards = make(map[int32]*rankactor.RankBoard)
		return &rpcpb.CenterCrossRankOpAnswer{Ok: true}, nil
	case RankOpExport:
		return rankManager.handleExportOp(state)
	}
	return &rpcpb.CenterCrossRankOpAnswer{Ok: false}, nil
}

/*
功能: handleAddScoreOp 增量累计个人、联盟与区服阵营三榜跳表积分
*/
func (rankManager *RankManager) handleAddScoreOp(
	state *rankactor.RankActorState,
	payload []byte,
	nowMs int64,
) (*rpcpb.CenterCrossRankOpAnswer, error) {
	// 1. 解析积分上报载荷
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
	_ = json.Unmarshal(payload, &req)

	// 2. 依次更新个人榜、联盟榜与区服阵营榜跳表节点
	playerTotal := rankManager.upsertAdd(
		rankManager.ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_PLAYER_SCORE)),
		req.PlayerID, req.PlayerName, req.AllianceTag, req.HomeSector, req.ScoreDelta, req.KillsDelta, nowMs,
	)
	if req.AllianceID > 0 {
		rankManager.upsertAdd(
			rankManager.ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_ALLIANCE_SCORE)),
			req.AllianceID, req.AllianceName, req.AllianceTag, req.HomeSector, req.ScoreDelta, req.KillsDelta, nowMs,
		)
	}
	if req.HomeSector > 0 {
		sectorName := rankManager.resolveSectorName(req.HomeSector)
		rankManager.upsertAdd(
			rankManager.ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_SECTOR_SCORE)),
			int64(req.HomeSector), sectorName, "", req.HomeSector, req.ScoreDelta, req.KillsDelta, nowMs,
		)
	}

	// 3. 返回个人累计总积分
	out, _ := json.Marshal(map[string]any{"playerTotal": playerTotal})
	return &rpcpb.CenterCrossRankOpAnswer{Ok: true, Payload: out}, nil
}

/*
功能: handleQueryOp 查询指定榜单 Top-N 条目及查询实体自身排名
*/
func (rankManager *RankManager) handleQueryOp(
	state *rankactor.RankActorState,
	payload []byte,
) (*rpcpb.CenterCrossRankOpAnswer, error) {
	// 1. 解析查询榜单类型与 Top-N 范围上限
	var req struct {
		RankType int32 `json:"rankType"`
		TopN     int32 `json:"topN"`
		EntityID int64 `json:"entityId"`
	}
	_ = json.Unmarshal(payload, &req)
	topN := int(req.TopN)
	if topN <= 0 || topN > 100 {
		topN = 50
	}

	// 2. 从跳表读取 Top-N 节点并拼装展示元数据
	board := rankManager.ensureBoard(state, req.RankType)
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

	// 3. 若指定查询实体则额外定位其自身名次
	var myEntry *clientpb.RankEntry
	if req.EntityID > 0 {
		if rankPos, item, ok := board.List.GetRank(req.EntityID); ok {
			meta := board.Meta[req.EntityID]
			myEntry = &clientpb.RankEntry{
				Rank:      int32(rankPos),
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

	// 4. 序列化客户端排行榜响应载荷并返回
	respBytes, _ := proto.Marshal(&clientpb.RankListResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		RankType: clientpb.RankType(req.RankType),
		Entries:  entries,
		MyEntry:  myEntry,
	})
	return &rpcpb.CenterCrossRankOpAnswer{Ok: true, Payload: respBytes}, nil
}

/*
功能: handleExportOp 导出个人榜与区服榜完整有序快照供 KvK 赛季结算与展示使用
*/
func (rankManager *RankManager) handleExportOp(state *rankactor.RankActorState) (*rpcpb.CenterCrossRankOpAnswer, error) {
	// 1. 按跳表名次顺序导出个人积分榜与区服积分榜快照
	playerBoard := rankManager.ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_PLAYER_SCORE))
	sectorBoard := rankManager.ensureBoard(state, int32(clientpb.RankType_RANK_TYPE_KVK_SECTOR_SCORE))
	players := make([]rankactor.RankMeta, 0, playerBoard.List.Len())
	for _, item := range playerBoard.List.All() {
		if meta := playerBoard.Meta[item.Key]; meta != nil {
			players = append(players, *meta)
		}
	}
	sectors := make([]rankactor.RankMeta, 0, sectorBoard.List.Len())
	for _, item := range sectorBoard.List.All() {
		if meta := sectorBoard.Meta[item.Key]; meta != nil {
			sectors = append(sectors, *meta)
		}
	}

	// 2. 序列化并返回快照 JSON 载荷
	out, _ := json.Marshal(map[string]any{
		"players": players,
		"sectors": sectors,
	})
	return &rpcpb.CenterCrossRankOpAnswer{Ok: true, Payload: out}, nil
}

/*
功能: resolveSectorName 根据逻辑区服号返回默认区服展示名称
*/
func (rankManager *RankManager) resolveSectorName(sectorID int32) string {
	switch sectorID {
	case 1:
		return "1服 · 荣耀王国"
	case 2:
		return "2服 · 苍穹帝国"
	case 3:
		return "3服 · 烈焰圣域"
	case 4:
		return "4服 · 冰霜北境"
	case 5:
		return "5服 · 星辰远征"
	default:
		return "1服 · 荣耀王国"
	}
}

/*
功能: HandleRankShutdown 优雅停服关闭 RankActor
*/
func (rankManager *RankManager) HandleRankShutdown(rankActor *rankactor.RankActor) (*rpcpb.CenterCrossRankShutdownAnswer, error) {
	rankActor.Close()
	return &rpcpb.CenterCrossRankShutdownAnswer{Ok: true}, nil
}
