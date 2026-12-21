package manager

import (
	"encoding/json"
	"log/slog"
	"sort"
	"strings"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/protobuf/proto"

	mgractor "simplegoactor/server/alliance/modules/alliancemgr/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

// AllianceMgrOp 操作码常量
const (
	MgrOpList           int32 = 1 //查询本服联盟列表
	MgrOpCreate         int32 = 2 //校验并预占建盟名称/简称/发号
	MgrOpLookupPlayer   int32 = 3 //反查玩家所属联盟ID
	MgrOpBindPlayer     int32 = 4 //绑定玩家归属联盟索引
	MgrOpUnbindPlayer   int32 = 5 //解绑玩家归属联盟索引
	MgrOpUpdateSummary  int32 = 6 //更新联盟摘要缓存（人数/战力/盟主/公告）
	MgrOpDeleteAlliance int32 = 7 //解散联盟释放名称与摘要
)

/*
负责在 AllianceMgrActor 邮箱内串行维护单区服联盟列表、重名校验与成员归属索引
*/
type AllianceMgrManager struct {
	idService *id.IDService `inject:""` //生成全局唯一联盟ID
}

/*
功能: ensureLoaded 懒加载当前区服的联盟摘要与成员归属索引（严格按 sector_id 过滤）
*/
func (allianceMgrManager *AllianceMgrManager) ensureLoaded(mgrActor *mgractor.AllianceMgrActor) {
	state := mgrActor.State
	if state.Loaded {
		return
	}
	state.AllianceID2SummaryMap = make(map[int64]*mgractor.AllianceSummaryIndex)
	state.PlayerID2AllianceIDMap = make(map[int64]int64)
	state.SectorNameUsedMap = make(map[string]int64)
	state.SectorTagUsedMap = make(map[string]int64)
	state.Loaded = true

	sectorID := mgrActor.ID.SectorID
	allianceFilter := bson.M{}
	if sectorID > 0 {
		allianceFilter["sector_id"] = sectorID
	}

	allianceIDSet := make(map[int64]bool)
	if mongo.Db.DbAlliance != nil {
		alliances, err := mongo.Db.DbAlliance.FindMany(allianceFilter, nil, 5000)
		if err != nil {
			slog.Error("load sector alliances failed", "sectorId", sectorID, "error", err)
		} else {
			for _, a := range alliances {
				allianceIDSet[a.AllianceID] = true
				state.AllianceID2SummaryMap[a.AllianceID] = &mgractor.AllianceSummaryIndex{
					AllianceID: a.AllianceID,
					SectorID:   a.SectorID,
					Name:       a.Name,
					Tag:        a.Tag,
					Notice:     a.Notice,
					LeaderID:   a.LeaderID,
					LeaderName: a.LeaderName,
					Power:      a.Power,
				}
				state.SectorNameUsedMap[normKey(a.Name)] = a.AllianceID
				state.SectorTagUsedMap[normKey(a.Tag)] = a.AllianceID
			}
		}
	}

	if mongo.Db.DbAllianceMember != nil && len(allianceIDSet) > 0 {
		ids := make([]int64, 0, len(allianceIDSet))
		for aid := range allianceIDSet {
			ids = append(ids, aid)
		}
		members, err := mongo.Db.DbAllianceMember.FindMany(bson.M{"alliance_id": bson.M{"$in": ids}}, nil, 50000)
		if err != nil {
			slog.Error("load sector alliance members failed", "sectorId", sectorID, "error", err)
		} else {
			for _, m := range members {
				state.PlayerID2AllianceIDMap[m.PlayerID] = m.AllianceID
				if summary, ok := state.AllianceID2SummaryMap[m.AllianceID]; ok {
					summary.MemberCount++
				}
			}
		}
	}
}

/*
功能: normKey 规范化联盟名称或简称索引键
*/
func normKey(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

/*
功能: HandleMgrOp 串行分发处理单区服联盟列表、建盟占名校验与成员归属索引维护
*/
func (allianceMgrManager *AllianceMgrManager) HandleMgrOp(
	mgrActor *mgractor.AllianceMgrActor,
	ask *rpcpb.AllianceMgrOpAsk,
) (*rpcpb.AllianceMgrOpAnswer, error) {
	allianceMgrManager.ensureLoaded(mgrActor)
	state := mgrActor.State

	switch ask.GetOpType() {
	case MgrOpList:
		return allianceMgrManager.handleList(mgrActor, ask.GetPayload())
	case MgrOpCreate:
		return allianceMgrManager.handleReserveCreate(mgrActor, ask.GetPayload())
	case MgrOpLookupPlayer:
		return allianceMgrManager.handleLookupPlayer(state, ask.GetPayload())
	case MgrOpBindPlayer:
		return allianceMgrManager.handleBindPlayer(state, ask.GetPayload())
	case MgrOpUnbindPlayer:
		return allianceMgrManager.handleUnbindPlayer(state, ask.GetPayload())
	case MgrOpUpdateSummary:
		return allianceMgrManager.handleUpdateSummary(state, ask.GetPayload())
	case MgrOpDeleteAlliance:
		return allianceMgrManager.handleDeleteAlliance(state, ask.GetPayload())
	}

	return &rpcpb.AllianceMgrOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM)}, nil
}

/*
功能: handleList 按关键字过滤并按总战力降序返回本服联盟列表
*/
func (allianceMgrManager *AllianceMgrManager) handleList(mgrActor *mgractor.AllianceMgrActor, raw []byte) (*rpcpb.AllianceMgrOpAnswer, error) {
	var req struct {
		Keyword string `json:"keyword"`
	}
	_ = json.Unmarshal(raw, &req)
	kw := strings.ToLower(strings.TrimSpace(req.Keyword))
	maxMembers := config.Global().AllianceMaxMembers
	if maxMembers <= 0 {
		maxMembers = 50
	}

	list := make([]*clientpb.AllianceBrief, 0, len(mgrActor.State.AllianceID2SummaryMap))
	for _, s := range mgrActor.State.AllianceID2SummaryMap {
		if kw != "" && !strings.Contains(strings.ToLower(s.Name), kw) && !strings.Contains(strings.ToLower(s.Tag), kw) {
			continue
		}
		list = append(list, &clientpb.AllianceBrief{
			AllianceId:  s.AllianceID,
			SectorId:    s.SectorID,
			Name:        s.Name,
			Tag:         s.Tag,
			Notice:      s.Notice,
			LeaderId:    s.LeaderID,
			LeaderName:  s.LeaderName,
			MemberCount: s.MemberCount,
			MaxMembers:  maxMembers,
			Power:       s.Power,
		})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Power != list[j].Power {
			return list[i].Power > list[j].Power
		}
		return list[i].AllianceId < list[j].AllianceId
	})
	respBytes, _ := proto.Marshal(&clientpb.AllianceListResp{
		Code:      clientpb.ErrorCode_ERROR_CODE_OK,
		Alliances: list,
	})
	return &rpcpb.AllianceMgrOpAnswer{Ok: true, Payload: respBytes}, nil
}

/*
功能: handleReserveCreate 校验建盟重名与简称合法性，分配全局联盟ID并登记摘要索引
*/
func (allianceMgrManager *AllianceMgrManager) handleReserveCreate(mgrActor *mgractor.AllianceMgrActor, raw []byte) (*rpcpb.AllianceMgrOpAnswer, error) {
	state := mgrActor.State
	var req struct {
		SectorID int32  `json:"sectorId"`
		PlayerID int64  `json:"playerId"`
		Nickname string `json:"nickname"`
		Power    int64  `json:"power"`
		Name     string `json:"name"`
		Tag      string `json:"tag"`
		Notice   string `json:"notice"`
	}
	_ = json.Unmarshal(raw, &req)
	if req.SectorID <= 0 {
		req.SectorID = mgrActor.ID.SectorID
	}

	if state.PlayerID2AllianceIDMap[req.PlayerID] > 0 {
		return &rpcpb.AllianceMgrOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_ALREADY_IN)}, nil
	}
	name := strings.TrimSpace(req.Name)
	tag := strings.ToUpper(strings.TrimSpace(req.Tag))
	minLen := int(config.Global().AllianceNameMinLen)
	maxLen := int(config.Global().AllianceNameMaxLen)
	if minLen <= 0 {
		minLen = 2
	}
	if maxLen <= 0 {
		maxLen = 16
	}
	if utf8.RuneCountInString(name) < minLen || utf8.RuneCountInString(name) > maxLen || utf8.RuneCountInString(tag) < 2 || utf8.RuneCountInString(tag) > 4 {
		return &rpcpb.AllianceMgrOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NAME_INVALID)}, nil
	}
	if _, exists := state.SectorNameUsedMap[normKey(name)]; exists {
		return &rpcpb.AllianceMgrOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NAME_EXISTS)}, nil
	}
	if _, exists := state.SectorTagUsedMap[normKey(tag)]; exists {
		return &rpcpb.AllianceMgrOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NAME_EXISTS)}, nil
	}

	allianceID, err := allianceMgrManager.idService.NextAllianceID()
	if err != nil {
		return &rpcpb.AllianceMgrOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	state.AllianceID2SummaryMap[allianceID] = &mgractor.AllianceSummaryIndex{
		AllianceID:  allianceID,
		SectorID:    req.SectorID,
		Name:        name,
		Tag:         tag,
		Notice:      strings.TrimSpace(req.Notice),
		LeaderID:    req.PlayerID,
		LeaderName:  req.Nickname,
		MemberCount: 1,
		Power:       req.Power,
	}
	state.PlayerID2AllianceIDMap[req.PlayerID] = allianceID
	state.SectorNameUsedMap[normKey(name)] = allianceID
	state.SectorTagUsedMap[normKey(tag)] = allianceID

	payload, _ := json.Marshal(map[string]any{"allianceId": allianceID, "name": name, "tag": tag})
	return &rpcpb.AllianceMgrOpAnswer{Ok: true, Payload: payload}, nil
}

/*
功能: handleLookupPlayer 根据玩家ID反查其所属联盟ID
*/
func (allianceMgrManager *AllianceMgrManager) handleLookupPlayer(state *mgractor.AllianceMgrActorState, raw []byte) (*rpcpb.AllianceMgrOpAnswer, error) {
	var req struct {
		PlayerID int64 `json:"playerId"`
	}
	_ = json.Unmarshal(raw, &req)
	payload, _ := json.Marshal(map[string]any{"allianceId": state.PlayerID2AllianceIDMap[req.PlayerID]})
	return &rpcpb.AllianceMgrOpAnswer{Ok: true, Payload: payload}, nil
}

/*
功能: handleBindPlayer 绑定玩家归属联盟ID（防止重复入盟）
*/
func (allianceMgrManager *AllianceMgrManager) handleBindPlayer(state *mgractor.AllianceMgrActorState, raw []byte) (*rpcpb.AllianceMgrOpAnswer, error) {
	var req struct {
		PlayerID   int64 `json:"playerId"`
		AllianceID int64 `json:"allianceId"`
	}
	_ = json.Unmarshal(raw, &req)
	if existing := state.PlayerID2AllianceIDMap[req.PlayerID]; existing > 0 && existing != req.AllianceID {
		return &rpcpb.AllianceMgrOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_ALREADY_IN)}, nil
	}
	state.PlayerID2AllianceIDMap[req.PlayerID] = req.AllianceID
	return &rpcpb.AllianceMgrOpAnswer{Ok: true}, nil
}

/*
功能: handleUnbindPlayer 解除玩家与联盟的归属映射
*/
func (allianceMgrManager *AllianceMgrManager) handleUnbindPlayer(state *mgractor.AllianceMgrActorState, raw []byte) (*rpcpb.AllianceMgrOpAnswer, error) {
	var req struct {
		PlayerID int64 `json:"playerId"`
	}
	_ = json.Unmarshal(raw, &req)
	delete(state.PlayerID2AllianceIDMap, req.PlayerID)
	return &rpcpb.AllianceMgrOpAnswer{Ok: true}, nil
}

/*
功能: handleUpdateSummary 同步更新联盟摘要缓存（成员数、总战力、盟主与公告）
*/
func (allianceMgrManager *AllianceMgrManager) handleUpdateSummary(state *mgractor.AllianceMgrActorState, raw []byte) (*rpcpb.AllianceMgrOpAnswer, error) {
	var req mgractor.AllianceSummaryIndex
	_ = json.Unmarshal(raw, &req)
	if summary, ok := state.AllianceID2SummaryMap[req.AllianceID]; ok {
		summary.MemberCount = req.MemberCount
		summary.Power = req.Power
		if req.LeaderID > 0 {
			summary.LeaderID = req.LeaderID
			summary.LeaderName = req.LeaderName
		}
		if req.Notice != "" {
			summary.Notice = req.Notice
		}
	}
	return &rpcpb.AllianceMgrOpAnswer{Ok: true}, nil
}

/*
功能: handleDeleteAlliance 解散联盟后释放联盟名、简称占用与摘要索引
*/
func (allianceMgrManager *AllianceMgrManager) handleDeleteAlliance(state *mgractor.AllianceMgrActorState, raw []byte) (*rpcpb.AllianceMgrOpAnswer, error) {
	var req struct {
		AllianceID int64 `json:"allianceId"`
	}
	_ = json.Unmarshal(raw, &req)
	if summary, ok := state.AllianceID2SummaryMap[req.AllianceID]; ok {
		delete(state.SectorNameUsedMap, normKey(summary.Name))
		delete(state.SectorTagUsedMap, normKey(summary.Tag))
		delete(state.AllianceID2SummaryMap, req.AllianceID)
	}
	return &rpcpb.AllianceMgrOpAnswer{Ok: true}, nil
}

/*
功能: HandleMgrShutdown 停服优雅关闭区服联盟管理 Actor
*/
func (allianceMgrManager *AllianceMgrManager) HandleMgrShutdown(mgrActor *mgractor.AllianceMgrActor) (*rpcpb.AllianceMgrShutdownAnswer, error) {
	mgrActor.Close()
	return &rpcpb.AllianceMgrShutdownAnswer{Ok: true}, nil
}
