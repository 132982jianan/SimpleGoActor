package manager

import (
	"log/slog"
	"sort"
	"strings"
	"unicode/utf8"

	"google.golang.org/protobuf/proto"

	mgractor "simplegoactor/server/alliance/modules/alliancemgr/actor"
	mgrmodel "simplegoactor/server/alliance/modules/alliancemgr/model"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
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
func (allianceMgrManager *AllianceMgrManager) ensureLoaded(allianceMgrActor *mgractor.AllianceMgrActor) {
	// 1. 校验是否已加载并初始化区服内存索引容器
	state := allianceMgrActor.State
	if state.Loaded {
		return
	}
	state.AllianceID2SummaryMap = make(map[int64]*mgrmodel.AllianceSummaryIndex)
	state.PlayerID2AllianceIDMap = make(map[int64]int64)
	state.SectorNameUsedMap = make(map[string]int64)
	state.SectorTagUsedMap = make(map[string]int64)
	state.Loaded = true

	// 2. 按区服ID从数据库加载联盟主表，构建摘要与重名索引
	sectorID := allianceMgrActor.ID.SectorID
	allianceFilter := mongo.All[db.DbAlliance]()
	if sectorID > 0 {
		dbAlliance := mongo.Schema[db.DbAlliance]()
		allianceFilter = mongo.Eq(dbAlliance, &dbAlliance.SectorID, sectorID)
	}

	allianceIDSet := make(map[int64]bool)
	if mongo.Db.DbAlliance != nil {
		alliances, err := mongo.Db.DbAlliance.FindMany(allianceFilter, mongo.NoSort[db.DbAlliance](), 5000)
		if err != nil {
			slog.Error("load sector alliances failed", "sectorId", sectorID, "error", err)
		} else {
			for _, allianceDoc := range alliances {
				allianceIDSet[allianceDoc.AllianceID] = true
				state.AllianceID2SummaryMap[allianceDoc.AllianceID] = &mgrmodel.AllianceSummaryIndex{
					AllianceID: allianceDoc.AllianceID,
					SectorID:   allianceDoc.SectorID,
					Name:       allianceDoc.Name,
					Tag:        allianceDoc.Tag,
					Notice:     allianceDoc.Notice,
					LeaderID:   allianceDoc.LeaderID,
					LeaderName: allianceDoc.LeaderName,
					Power:      allianceDoc.Power,
				}
				state.SectorNameUsedMap[normKey(allianceDoc.Name)] = allianceDoc.AllianceID
				state.SectorTagUsedMap[normKey(allianceDoc.Tag)] = allianceDoc.AllianceID
			}
		}
	}

	// 3. 按联盟ID集合批量加载成员表，回填玩家归属索引与成员人数
	if mongo.Db.DbAllianceMember != nil && len(allianceIDSet) > 0 {
		allianceIDs := make([]int64, 0, len(allianceIDSet))
		for allianceID := range allianceIDSet {
			allianceIDs = append(allianceIDs, allianceID)
		}
		dbAllianceMember := mongo.Schema[db.DbAllianceMember]()
		members, err := mongo.Db.DbAllianceMember.FindMany(
			mongo.In(dbAllianceMember, &dbAllianceMember.AllianceID, allianceIDs),
			mongo.NoSort[db.DbAllianceMember](),
			50000,
		)
		if err != nil {
			slog.Error("load sector alliance members failed", "sectorId", sectorID, "error", err)
		} else {
			for _, memberDoc := range members {
				state.PlayerID2AllianceIDMap[memberDoc.PlayerID] = memberDoc.AllianceID
				if summary, ok := state.AllianceID2SummaryMap[memberDoc.AllianceID]; ok {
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
功能: HandleListSectorAlliances 按关键字过滤并按总战力降序返回本服联盟列表
*/
func (allianceMgrManager *AllianceMgrManager) HandleListSectorAlliances(
	allianceMgrActor *mgractor.AllianceMgrActor,
	ask *rpcpb.AllianceMgrListAsk,
) (*rpcpb.AllianceMgrListAnswer, error) {
	// 1. 懒加载区服联盟摘要索引并提取过滤关键字
	allianceMgrManager.ensureLoaded(allianceMgrActor)
	keyword := strings.ToLower(strings.TrimSpace(ask.GetKeyword()))
	maxMembers := config.Global().AllianceMaxMembers
	if maxMembers <= 0 {
		maxMembers = 50
	}

	// 2. 过滤匹配联盟并按总战力降序排序
	briefList := make([]*clientpb.AllianceBrief, 0, len(allianceMgrActor.State.AllianceID2SummaryMap))
	for _, summary := range allianceMgrActor.State.AllianceID2SummaryMap {
		if keyword != "" && !strings.Contains(strings.ToLower(summary.Name), keyword) && !strings.Contains(strings.ToLower(summary.Tag), keyword) {
			continue
		}
		briefList = append(briefList, &clientpb.AllianceBrief{
			AllianceId:  summary.AllianceID,
			SectorId:    summary.SectorID,
			Name:        summary.Name,
			Tag:         summary.Tag,
			Notice:      summary.Notice,
			LeaderId:    summary.LeaderID,
			LeaderName:  summary.LeaderName,
			MemberCount: summary.MemberCount,
			MaxMembers:  maxMembers,
			Power:       summary.Power,
		})
	}
	sort.Slice(briefList, func(i, j int) bool {
		if briefList[i].Power != briefList[j].Power {
			return briefList[i].Power > briefList[j].Power
		}
		return briefList[i].AllianceId < briefList[j].AllianceId
	})

	// 3. 序列化客户端响应并返回
	respBytes, _ := proto.Marshal(&clientpb.AllianceListResp{
		Code:      clientpb.ErrorCode_ERROR_CODE_OK,
		Alliances: briefList,
	})
	return &rpcpb.AllianceMgrListAnswer{Ok: true, PayloadRaw: respBytes}, nil
}

/*
功能: HandleReserveCreateAlliance 校验建盟重名与简称合法性，分配全局联盟ID并登记摘要索引
*/
func (allianceMgrManager *AllianceMgrManager) HandleReserveCreateAlliance(
	allianceMgrActor *mgractor.AllianceMgrActor,
	ask *rpcpb.AllianceMgrCreateAsk,
) (*rpcpb.AllianceMgrCreateAnswer, error) {
	// 1. 懒加载索引并校验玩家当前未加入任何联盟
	allianceMgrManager.ensureLoaded(allianceMgrActor)
	state := allianceMgrActor.State
	sectorID := ask.GetSectorId()
	if sectorID <= 0 {
		sectorID = allianceMgrActor.ID.SectorID
	}
	if state.PlayerID2AllianceIDMap[ask.GetPlayerId()] > 0 {
		return &rpcpb.AllianceMgrCreateAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_ALREADY_IN)}, nil
	}

	// 2. 校验联盟名称与简称长度及同区服重名约束
	name := strings.TrimSpace(ask.GetName())
	tag := strings.ToUpper(strings.TrimSpace(ask.GetTag()))
	minLen := int(config.Global().AllianceNameMinLen)
	maxLen := int(config.Global().AllianceNameMaxLen)
	if minLen <= 0 {
		minLen = 2
	}
	if maxLen <= 0 {
		maxLen = 16
	}
	if utf8.RuneCountInString(name) < minLen || utf8.RuneCountInString(name) > maxLen || utf8.RuneCountInString(tag) < 2 || utf8.RuneCountInString(tag) > 4 {
		return &rpcpb.AllianceMgrCreateAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NAME_INVALID)}, nil
	}
	if _, exists := state.SectorNameUsedMap[normKey(name)]; exists {
		return &rpcpb.AllianceMgrCreateAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NAME_EXISTS)}, nil
	}
	if _, exists := state.SectorTagUsedMap[normKey(tag)]; exists {
		return &rpcpb.AllianceMgrCreateAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NAME_EXISTS)}, nil
	}

	// 3. 分配全局联盟ID并写入摘要与名称占用索引
	allianceID, err := allianceMgrManager.idService.NextAllianceID()
	if err != nil {
		return &rpcpb.AllianceMgrCreateAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	state.AllianceID2SummaryMap[allianceID] = &mgrmodel.AllianceSummaryIndex{
		AllianceID:  allianceID,
		SectorID:    sectorID,
		Name:        name,
		Tag:         tag,
		Notice:      strings.TrimSpace(ask.GetNotice()),
		LeaderID:    ask.GetPlayerId(),
		LeaderName:  ask.GetNickname(),
		MemberCount: 1,
		Power:       ask.GetPower(),
	}
	state.PlayerID2AllianceIDMap[ask.GetPlayerId()] = allianceID
	state.SectorNameUsedMap[normKey(name)] = allianceID
	state.SectorTagUsedMap[normKey(tag)] = allianceID

	return &rpcpb.AllianceMgrCreateAnswer{
		Ok:         true,
		AllianceId: allianceID,
		Name:       name,
		Tag:        tag,
	}, nil
}

/*
功能: HandleLookupPlayerAlliance 根据玩家ID反查其所属联盟ID
*/
func (allianceMgrManager *AllianceMgrManager) HandleLookupPlayerAlliance(
	allianceMgrActor *mgractor.AllianceMgrActor,
	ask *rpcpb.AllianceMgrLookupPlayerAsk,
) (*rpcpb.AllianceMgrLookupPlayerAnswer, error) {
	allianceMgrManager.ensureLoaded(allianceMgrActor)
	return &rpcpb.AllianceMgrLookupPlayerAnswer{
		Ok:         true,
		AllianceId: allianceMgrActor.State.PlayerID2AllianceIDMap[ask.GetPlayerId()],
	}, nil
}

/*
功能: HandleBindPlayerAlliance 绑定玩家归属联盟ID（防止并发重复入盟）
*/
func (allianceMgrManager *AllianceMgrManager) HandleBindPlayerAlliance(
	allianceMgrActor *mgractor.AllianceMgrActor,
	ask *rpcpb.AllianceMgrBindPlayerAsk,
) (*rpcpb.AllianceMgrBindPlayerAnswer, error) {
	allianceMgrManager.ensureLoaded(allianceMgrActor)
	state := allianceMgrActor.State
	if existing := state.PlayerID2AllianceIDMap[ask.GetPlayerId()]; existing > 0 && existing != ask.GetAllianceId() {
		return &rpcpb.AllianceMgrBindPlayerAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_ALREADY_IN)}, nil
	}
	state.PlayerID2AllianceIDMap[ask.GetPlayerId()] = ask.GetAllianceId()
	return &rpcpb.AllianceMgrBindPlayerAnswer{Ok: true}, nil
}

/*
功能: HandleUnbindPlayerAlliance 解除玩家与联盟的归属映射
*/
func (allianceMgrManager *AllianceMgrManager) HandleUnbindPlayerAlliance(
	allianceMgrActor *mgractor.AllianceMgrActor,
	ask *rpcpb.AllianceMgrUnbindPlayerAsk,
) (*rpcpb.AllianceMgrUnbindPlayerAnswer, error) {
	allianceMgrManager.ensureLoaded(allianceMgrActor)
	delete(allianceMgrActor.State.PlayerID2AllianceIDMap, ask.GetPlayerId())
	return &rpcpb.AllianceMgrUnbindPlayerAnswer{Ok: true}, nil
}

/*
功能: HandleUpdateAllianceSummary 同步更新联盟摘要缓存（成员数、总战力、盟主与公告）
*/
func (allianceMgrManager *AllianceMgrManager) HandleUpdateAllianceSummary(
	allianceMgrActor *mgractor.AllianceMgrActor,
	ask *rpcpb.AllianceMgrUpdateSummaryAsk,
) (*rpcpb.AllianceMgrUpdateSummaryAnswer, error) {
	// 1. 懒加载当前区服联盟摘要索引
	allianceMgrManager.ensureLoaded(allianceMgrActor)

	// 2. 更新目标联盟的成员数、总战力、盟主与公告缓存
	if summary, ok := allianceMgrActor.State.AllianceID2SummaryMap[ask.GetAllianceId()]; ok {
		summary.MemberCount = ask.GetMemberCount()
		summary.Power = ask.GetPower()
		if ask.GetLeaderId() > 0 {
			summary.LeaderID = ask.GetLeaderId()
			summary.LeaderName = ask.GetLeaderName()
		}
		if ask.GetNotice() != "" {
			summary.Notice = ask.GetNotice()
		}
	}
	return &rpcpb.AllianceMgrUpdateSummaryAnswer{Ok: true}, nil
}

/*
功能: HandleDeleteAllianceIndex 解散联盟后释放联盟名、简称占用与摘要索引
*/
func (allianceMgrManager *AllianceMgrManager) HandleDeleteAllianceIndex(
	allianceMgrActor *mgractor.AllianceMgrActor,
	ask *rpcpb.AllianceMgrDeleteAllianceAsk,
) (*rpcpb.AllianceMgrDeleteAllianceAnswer, error) {
	allianceMgrManager.ensureLoaded(allianceMgrActor)
	state := allianceMgrActor.State
	if summary, ok := state.AllianceID2SummaryMap[ask.GetAllianceId()]; ok {
		delete(state.SectorNameUsedMap, normKey(summary.Name))
		delete(state.SectorTagUsedMap, normKey(summary.Tag))
		delete(state.AllianceID2SummaryMap, ask.GetAllianceId())
	}
	return &rpcpb.AllianceMgrDeleteAllianceAnswer{Ok: true}, nil
}

/*
功能: HandleShutdownAllianceMgr 停服优雅关闭区服联盟管理 Actor
*/
func (allianceMgrManager *AllianceMgrManager) HandleShutdownAllianceMgr(allianceMgrActor *mgractor.AllianceMgrActor) (*rpcpb.AllianceMgrShutdownAnswer, error) {
	allianceMgrActor.Close()
	return &rpcpb.AllianceMgrShutdownAnswer{Ok: true}, nil
}
