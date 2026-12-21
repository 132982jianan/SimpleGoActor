package manager

import (
	"encoding/json"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/protobuf/proto"

	allianceactor "simplegoactor/server/alliance/modules/alliance/actor"
	"simplegoactor/server/alliance/modules/alliancemgr"
	mgractor "simplegoactor/server/alliance/modules/alliancemgr/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
)

// AllianceActorOp 操作码常量
const (
	ActOpInitNew          int32 = 1  //初始化新建联盟内存与入库
	ActOpGetDetail        int32 = 2  //查询联盟完整详情
	ActOpApply            int32 = 3  //提交入盟申请
	ActOpApprove          int32 = 4  //审批入盟申请
	ActOpLeaveOrKick      int32 = 5  //主动退盟或踢出成员
	ActOpSetRank          int32 = 6  //调整成员职级或官职
	ActOpListHelp         int32 = 7  //查询盟友待帮助列表
	ActOpRequestHelp      int32 = 8  //发起队列联盟求助
	ActOpClickHelpAll     int32 = 9  //一键帮助全部盟友
	ActOpDonateTech       int32 = 10 //捐献联盟科技
	ActOpReserveTerritory int32 = 11 //校验并增减联盟领地配额
	ActOpUpdateMember     int32 = 12 //同步成员当前所在服与战力
	ActOpGetPlayerInfo    int32 = 13 //查询玩家所属联盟与成员分布
)

// GameNotifier 主动推送游戏服的抽象函数（生产环境默认调用 rpc.PostGame，单元测试可注入记录器验证）
type GameNotifier func(targetServerID int32, ask *rpcpb.GameAllianceNotifyAsk)

/*
负责在单联盟 AllianceActor 邮箱内串行处理成员/审批/帮助/科技/领地业务
*/
type AllianceManager struct {
	allianceMgrService   *alliancemgr.AllianceMgrService `inject:""` //同步联盟摘要索引至所属分服的 AllianceMgrActor
	allianceProtoManager *AllianceProtoManager           `inject:""` //将联盟状态快照组装为客户端 AllianceDetail Protobuf //同步成员归属绑定、解绑、摘要缓存与联盟解散索引

	notifier GameNotifier //联盟服向游戏服回推事件的可替换通知回调（便于单测拦截）
}

/*
功能: SetNotifier 注入单元测试游戏服通知拦截回调
*/
func (allianceManager *AllianceManager) SetNotifier(fn GameNotifier) {
	allianceManager.notifier = fn
}

/*
功能: notifyGame 向目标玩家当前所在游戏服异步推送联盟主动通知
*/
func (allianceManager *AllianceManager) notifyGame(targetServerID int32, ask *rpcpb.GameAllianceNotifyAsk) {
	if targetServerID <= 0 || ask == nil {
		return
	}
	if allianceManager.notifier != nil {
		allianceManager.notifier(targetServerID, ask)
		return
	}
	rpc.PostGame(targetServerID, rpcpb.GameRpcServiceClient.AllianceNotify, ask)
}

/*
功能: ensureAllianceLoaded 懒加载单个联盟文档及其成员、申请、帮助和日志集合
*/
func (allianceManager *AllianceManager) ensureAllianceLoaded(allianceActor *allianceactor.AllianceActor) bool {
	state := allianceActor.State
	if state.Loaded {
		return state.Alliance != nil
	}
	state.Loaded = true
	state.MemberMap = make(map[int64]*db.DbAllianceMember)
	state.MemberOnlineMap = make(map[int64]bool)
	state.ApplyMap = make(map[int64]*db.DbAllianceApply)
	state.HelpMap = make(map[string]*db.DbAllianceHelp)

	allianceID := allianceActor.ID.AllianceID
	if mongo.Db.DbAlliance == nil {
		return false
	}
	doc, err := mongo.Db.DbAlliance.FindOne(allianceID)
	if err != nil || doc == nil {
		return false
	}
	if doc.TechLevels == nil {
		doc.TechLevels = make(map[int32]int32)
	}
	if doc.TechExp == nil {
		doc.TechExp = make(map[int32]int64)
	}
	state.Alliance = doc

	if mongo.Db.DbAllianceMember != nil {
		members, _ := mongo.Db.DbAllianceMember.FindMany(bson.M{"alliance_id": allianceID}, nil, 500)
		for _, m := range members {
			state.MemberMap[m.PlayerID] = m
		}
	}
	if mongo.Db.DbAllianceApply != nil {
		applies, _ := mongo.Db.DbAllianceApply.FindMany(bson.M{"alliance_id": allianceID}, nil, 200)
		for _, ap := range applies {
			state.ApplyMap[ap.PlayerID] = ap
		}
	}
	if mongo.Db.DbAllianceHelp != nil {
		helps, _ := mongo.Db.DbAllianceHelp.FindMany(bson.M{"alliance_id": allianceID}, nil, 500)
		for _, h := range helps {
			state.HelpMap[h.HelpID] = h
		}
	}
	if mongo.Db.DbAllianceLog != nil {
		logs, _ := mongo.Db.DbAllianceLog.FindMany(bson.M{"alliance_id": allianceID}, bson.D{{Key: "created_at", Value: -1}}, 50)
		state.Logs = logs
	}
	return true
}

/*
功能: saveAllianceDoc 保存联盟主文档持久化数据至独立联盟库
*/
func (allianceManager *AllianceManager) saveAllianceDoc(a *db.DbAlliance) {
	if mongo.Db.DbAlliance == nil || a == nil {
		return
	}
	a.UpdatedAt = clock.NowMillis()
	_ = mongo.Db.DbAlliance.Replace(a.AllianceID, a)
}

/*
功能: appendLog 向联盟动态日志列表追加记录并持久化保存
*/
func (allianceManager *AllianceManager) appendLog(state *allianceactor.AllianceActorState, content string) {
	if state.Alliance == nil {
		return
	}
	nowMs := clock.NowMillis()
	entry := &db.DbAllianceLog{
		ID:         fmt.Sprintf("%d:%d:%d", state.Alliance.AllianceID, nowMs, len(state.Logs)),
		AllianceID: state.Alliance.AllianceID,
		Content:    content,
		CreatedAt:  nowMs,
	}
	state.Logs = append([]*db.DbAllianceLog{entry}, state.Logs...)
	if len(state.Logs) > 50 {
		state.Logs = state.Logs[:50]
	}
	if mongo.Db.DbAllianceLog != nil {
		_, _ = mongo.Db.DbAllianceLog.Insert(entry)
	}
}

/*
功能: recalcPowerAndSyncSummary 重算联盟总战力并异步同步摘要索引至所属分服 AllianceMgrActor
*/
func (allianceManager *AllianceManager) recalcPowerAndSyncSummary(state *allianceactor.AllianceActorState) {
	if state.Alliance == nil {
		return
	}
	var totalPower int64
	for _, m := range state.MemberMap {
		totalPower += m.Power
	}
	state.Alliance.Power = totalPower
	allianceManager.saveAllianceDoc(state.Alliance)

	allianceManager.allianceMgrService.PostUpdateSummary(state.Alliance.SectorID, mgractor.AllianceSummaryIndex{
		AllianceID:  state.Alliance.AllianceID,
		SectorID:    state.Alliance.SectorID,
		Name:        state.Alliance.Name,
		Tag:         state.Alliance.Tag,
		Notice:      state.Alliance.Notice,
		LeaderID:    state.Alliance.LeaderID,
		LeaderName:  state.Alliance.LeaderName,
		MemberCount: int32(len(state.MemberMap)),
		Power:       totalPower,
	})
}

/*
功能: territoryLimit 依据联盟领地科技等级计算当前允许放置的领地旗帜与要塞上限
*/
func (allianceManager *AllianceManager) territoryLimit(a *db.DbAlliance) int32 {
	if a == nil {
		return 5
	}
	return 5 + a.TechLevels[301]*3
}

/*
功能: buildDetailProto 委托 AllianceProtoManager 组装当前联盟的完整客户端详情视图
*/
func (allianceManager *AllianceManager) buildDetailProto(state *allianceactor.AllianceActorState) *clientpb.AllianceDetail {
	maxMembers := config.Global().AllianceMaxMembers
	if maxMembers <= 0 {
		maxMembers = 50
	}
	return allianceManager.allianceProtoManager.BuildDetailProto(state, maxMembers, allianceManager.territoryLimit(state.Alliance))
}

/*
功能: HandleAllianceOp 在单个 AllianceActor 邮箱内串行仲裁所有联盟状态与主动推送游戏服通知
*/
func (allianceManager *AllianceManager) HandleAllianceOp(
	allianceActor *allianceactor.AllianceActor,
	ask *rpcpb.AllianceActorOpAsk,
) (*rpcpb.AllianceActorOpAnswer, error) {
	state := allianceActor.State

	if ask.GetOpType() == ActOpInitNew {
		var req struct {
			AllianceID      int64  `json:"allianceId"`
			SectorID        int32  `json:"sectorId"`
			CurrentServerID int32  `json:"currentServerId"`
			PlayerID        int64  `json:"playerId"`
			Nickname        string `json:"nickname"`
			Power           int64  `json:"power"`
			Name            string `json:"name"`
			Tag             string `json:"tag"`
			Notice          string `json:"notice"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		nowMs := clock.NowMillis()
		notice := strings.TrimSpace(req.Notice)
		if notice == "" {
			notice = "欢迎加入联盟，齐心征战王国！"
		}
		state.Loaded = true
		state.MemberMap = make(map[int64]*db.DbAllianceMember)
		state.MemberOnlineMap = make(map[int64]bool)
		state.ApplyMap = make(map[int64]*db.DbAllianceApply)
		state.HelpMap = make(map[string]*db.DbAllianceHelp)
		state.Alliance = &db.DbAlliance{
			AllianceID: req.AllianceID,
			SectorID:   req.SectorID,
			Name:       req.Name,
			Tag:        req.Tag,
			LeaderID:   req.PlayerID,
			LeaderName: req.Nickname,
			Notice:     notice,
			Level:      1,
			Power:      req.Power,
			TechLevels: map[int32]int32{301: 0, 302: 0, 303: 0},
			TechExp:    map[int32]int64{301: 0, 302: 0, 303: 0},
			CreatedAt:  nowMs,
			UpdatedAt:  nowMs,
		}
		leader := &db.DbAllianceMember{
			PlayerID:        req.PlayerID,
			AllianceID:      req.AllianceID,
			SectorID:        req.SectorID,
			Nickname:        req.Nickname,
			Rank:            5,
			Power:           req.Power,
			CurrentServerID: req.CurrentServerID,
			JoinedAt:        nowMs,
		}
		state.MemberMap[req.PlayerID] = leader
		state.MemberOnlineMap[req.PlayerID] = true
		allianceManager.saveAllianceDoc(state.Alliance)
		if mongo.Db.DbAllianceMember != nil {
			_ = mongo.Db.DbAllianceMember.Replace(leader.PlayerID, leader)
		}
		allianceManager.appendLog(state, fmt.Sprintf("%s 创建了联盟 [%s]%s", req.Nickname, req.Tag, req.Name))

		detailBytes, _ := proto.Marshal(allianceManager.buildDetailProto(state))
		return &rpcpb.AllianceActorOpAnswer{Ok: true, Payload: detailBytes}, nil
	}

	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	a := state.Alliance
	maxMembers := int(config.Global().AllianceMaxMembers)
	if maxMembers <= 0 {
		maxMembers = 50
	}

	switch ask.GetOpType() {
	case ActOpGetDetail:
		detailBytes, _ := proto.Marshal(allianceManager.buildDetailProto(state))
		return &rpcpb.AllianceActorOpAnswer{Ok: true, Payload: detailBytes}, nil

	case ActOpApply:
		var req struct {
			SectorID        int32  `json:"sectorId"`
			CurrentServerID int32  `json:"currentServerId"`
			PlayerID        int64  `json:"playerId"`
			Nickname        string `json:"nickname"`
			Power           int64  `json:"power"`
			Message         string `json:"message"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		if req.SectorID != a.SectorID {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_CROSS_SECTOR_FORBIDDEN)}, nil
		}
		if _, exists := state.MemberMap[req.PlayerID]; exists {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_ALREADY_IN)}, nil
		}
		if len(state.MemberMap) >= maxMembers {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_FULL)}, nil
		}
		applyDoc := &db.DbAllianceApply{
			ID:         fmt.Sprintf("%d:%d", a.AllianceID, req.PlayerID),
			AllianceID: a.AllianceID,
			PlayerID:   req.PlayerID,
			Nickname:   req.Nickname,
			Power:      req.Power,
			Message:    strings.TrimSpace(req.Message),
			AppliedAt:  clock.NowMillis(),
		}
		state.ApplyMap[req.PlayerID] = applyDoc
		if mongo.Db.DbAllianceApply != nil {
			_ = mongo.Db.DbAllianceApply.Replace(applyDoc.ID, applyDoc)
		}
		// 通知在线的 R4/R5 审批官
		detailBytes, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
			EventType: 6,
			Notice:    fmt.Sprintf("%s 申请加入联盟", req.Nickname),
			Alliance:  allianceManager.buildDetailProto(state),
		})
		for _, m := range state.MemberMap {
			if m.Rank >= 4 && state.MemberOnlineMap[m.PlayerID] {
				allianceManager.notifyGame(m.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
					PlayerId:        m.PlayerID,
					EventType:       6,
					AllianceId:      a.AllianceID,
					AllianceTag:     a.Tag,
					Notice:          fmt.Sprintf("%s 申请加入联盟", req.Nickname),
					AlliancePushRaw: detailBytes,
				})
			}
		}
		return &rpcpb.AllianceActorOpAnswer{Ok: true}, nil

	case ActOpApprove:
		var req struct {
			OperatorID  int64 `json:"operatorId"`
			ApplicantID int64 `json:"applicantId"`
			Approve     bool  `json:"approve"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		op := state.MemberMap[req.OperatorID]
		if op == nil || op.Rank < 4 {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NO_PERMISSION)}, nil
		}
		applyDoc, exists := state.ApplyMap[req.ApplicantID]
		if !exists {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_APPLY_NOT_FOUND)}, nil
		}
		delete(state.ApplyMap, req.ApplicantID)
		if mongo.Db.DbAllianceApply != nil {
			_, _ = mongo.Db.DbAllianceApply.DeleteOne(applyDoc.ID)
		}

		if req.Approve {
			if len(state.MemberMap) >= maxMembers {
				return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_FULL)}, nil
			}
			ok, code := allianceManager.allianceMgrService.CallBindPlayer(a.SectorID, req.ApplicantID, a.AllianceID)
			if !ok {
				if code <= 0 {
					code = int32(clientpb.ErrorCode_ALLIANCE_ALREADY_IN)
				}
				return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: code}, nil
			}
			member := &db.DbAllianceMember{
				PlayerID:        applyDoc.PlayerID,
				AllianceID:      a.AllianceID,
				SectorID:        a.SectorID,
				Nickname:        applyDoc.Nickname,
				Rank:            1,
				Power:           applyDoc.Power,
				CurrentServerID: a.SectorID,
				JoinedAt:        clock.NowMillis(),
			}
			state.MemberMap[member.PlayerID] = member
			state.MemberOnlineMap[member.PlayerID] = true
			if mongo.Db.DbAllianceMember != nil {
				_ = mongo.Db.DbAllianceMember.Replace(member.PlayerID, member)
			}
			allianceManager.appendLog(state, fmt.Sprintf("%s 批准了 %s 加入联盟", op.Nickname, member.Nickname))
			allianceManager.recalcPowerAndSyncSummary(state)

			detail := allianceManager.buildDetailProto(state)
			pushRaw, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
				EventType: 1,
				Notice:    fmt.Sprintf("你已加入联盟 [%s]%s", a.Tag, a.Name),
				Alliance:  detail,
			})
			// 主动通知新成员所在游戏服生效联盟归属与联盟科技属性
			allianceManager.notifyGame(member.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
				PlayerId:        member.PlayerID,
				EventType:       1,
				AllianceId:      a.AllianceID,
				AllianceTag:     a.Tag,
				TechLevels:      allianceManager.allianceProtoManager.CloneTechLevels(a.TechLevels),
				Notice:          fmt.Sprintf("你已加入联盟 [%s]%s", a.Tag, a.Name),
				AlliancePushRaw: pushRaw,
			})
			detailBytes, _ := proto.Marshal(detail)
			return &rpcpb.AllianceActorOpAnswer{Ok: true, Payload: detailBytes}, nil
		}

		detailBytes, _ := proto.Marshal(allianceManager.buildDetailProto(state))
		return &rpcpb.AllianceActorOpAnswer{Ok: true, Payload: detailBytes}, nil

	case ActOpLeaveOrKick:
		var req struct {
			OperatorID int64 `json:"operatorId"`
			TargetID   int64 `json:"targetId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		op := state.MemberMap[req.OperatorID]
		if op == nil {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
		}
		targetID := req.TargetID
		if targetID <= 0 {
			targetID = req.OperatorID
		}
		target := state.MemberMap[targetID]
		if target == nil {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
		}

		isSelf := targetID == req.OperatorID
		if !isSelf {
			if op.Rank < 4 || op.Rank <= target.Rank {
				return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NO_PERMISSION)}, nil
			}
		} else if target.Rank == 5 && len(state.MemberMap) > 1 {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_LEADER_CANNOT_LEAVE)}, nil
		}

		delete(state.MemberMap, targetID)
		delete(state.MemberOnlineMap, targetID)
		for helpID, help := range state.HelpMap {
			if help.PlayerID == targetID {
				delete(state.HelpMap, helpID)
				if mongo.Db.DbAllianceHelp != nil {
					_, _ = mongo.Db.DbAllianceHelp.DeleteOne(helpID)
				}
			}
		}
		if mongo.Db.DbAllianceMember != nil {
			_, _ = mongo.Db.DbAllianceMember.DeleteOne(targetID)
		}
		allianceManager.allianceMgrService.PostUnbindPlayer(a.SectorID, targetID)

		if !isSelf {
			allianceManager.appendLog(state, fmt.Sprintf("%s 将 %s 移出了联盟", op.Nickname, target.Nickname))
			pushRaw, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
				EventType: 2,
				Notice:    fmt.Sprintf("你已被移出联盟 [%s]%s", a.Tag, a.Name),
			})
			allianceManager.notifyGame(target.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
				PlayerId:        targetID,
				EventType:       2,
				AllianceId:      0,
				AllianceTag:     "",
				TechLevels:      map[int32]int32{},
				Notice:          fmt.Sprintf("你已被移出联盟 [%s]%s", a.Tag, a.Name),
				AlliancePushRaw: pushRaw,
			})
		} else {
			allianceManager.appendLog(state, fmt.Sprintf("%s 退出了联盟", target.Nickname))
		}

		if len(state.MemberMap) == 0 {
			if mongo.Db.DbAlliance != nil {
				_, _ = mongo.Db.DbAlliance.DeleteOne(a.AllianceID)
			}
			allianceManager.allianceMgrService.PostDeleteAlliance(a.SectorID, a.AllianceID)
			allianceActor.Close()
		} else {
			allianceManager.recalcPowerAndSyncSummary(state)
		}
		return &rpcpb.AllianceActorOpAnswer{Ok: true}, nil

	case ActOpSetRank:
		var req struct {
			OperatorID   int64 `json:"operatorId"`
			TargetID     int64 `json:"targetId"`
			Rank         int32 `json:"rank"`
			OfficialType int32 `json:"officialType"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		op := state.MemberMap[req.OperatorID]
		target := state.MemberMap[req.TargetID]
		if op == nil || target == nil {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
		}
		if op.Rank < 5 || req.Rank < 1 || req.Rank > 5 || req.OperatorID == req.TargetID {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NO_PERMISSION)}, nil
		}
		if req.Rank == 5 {
			op.Rank = 4
			target.Rank = 5
			a.LeaderID = target.PlayerID
			a.LeaderName = target.Nickname
			if mongo.Db.DbAllianceMember != nil {
				_ = mongo.Db.DbAllianceMember.Replace(op.PlayerID, op)
			}
		} else {
			target.Rank = req.Rank
		}
		target.OfficialType = req.OfficialType
		if mongo.Db.DbAllianceMember != nil {
			_ = mongo.Db.DbAllianceMember.Replace(target.PlayerID, target)
		}
		allianceManager.appendLog(state, fmt.Sprintf("%s 将 %s 任命为 R%d", op.Nickname, target.Nickname, target.Rank))
		allianceManager.recalcPowerAndSyncSummary(state)

		detail := allianceManager.buildDetailProto(state)
		pushRaw, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
			EventType: 3,
			Notice:    fmt.Sprintf("你的联盟职级已调整为 R%d", target.Rank),
			Alliance:  detail,
		})
		allianceManager.notifyGame(target.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
			PlayerId:        target.PlayerID,
			EventType:       3,
			AllianceId:      a.AllianceID,
			AllianceTag:     a.Tag,
			Notice:          fmt.Sprintf("你的联盟职级已调整为 R%d", target.Rank),
			AlliancePushRaw: pushRaw,
		})
		detailBytes, _ := proto.Marshal(detail)
		return &rpcpb.AllianceActorOpAnswer{Ok: true, Payload: detailBytes}, nil

	case ActOpListHelp:
		var req struct {
			PlayerID int64 `json:"playerId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		items := make([]*clientpb.AllianceHelpItem, 0, len(state.HelpMap))
		for _, h := range state.HelpMap {
			if h.PlayerID == req.PlayerID || h.HelpCount >= h.MaxHelpCount {
				continue
			}
			alreadyHelped := false
			for _, hid := range h.HelperIDs {
				if hid == req.PlayerID {
					alreadyHelped = true
					break
				}
			}
			if alreadyHelped {
				continue
			}
			items = append(items, &clientpb.AllianceHelpItem{
				HelpId:       h.HelpID,
				PlayerId:     h.PlayerID,
				Nickname:     h.Nickname,
				QueueId:      h.QueueID,
				QueueType:    h.QueueType,
				HelpCount:    h.HelpCount,
				MaxHelpCount: h.MaxHelpCount,
			})
		}
		respBytes, _ := proto.Marshal(&clientpb.AllianceHelpListResp{
			Code:  clientpb.ErrorCode_ERROR_CODE_OK,
			Items: items,
		})
		return &rpcpb.AllianceActorOpAnswer{Ok: true, Payload: respBytes}, nil

	case ActOpRequestHelp:
		var req struct {
			PlayerID        int64  `json:"playerId"`
			Nickname        string `json:"nickname"`
			CurrentServerID int32  `json:"currentServerId"`
			QueueID         string `json:"queueId"`
			QueueType       int32  `json:"queueType"`
			MaxHelpCount    int32  `json:"maxHelpCount"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		if _, exists := state.MemberMap[req.PlayerID]; !exists {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
		}
		helpID := fmt.Sprintf("%d:%s", req.PlayerID, req.QueueID)
		if _, exists := state.HelpMap[helpID]; exists {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_HELP_ALREADY_SENT)}, nil
		}
		maxHelp := req.MaxHelpCount
		if maxHelp <= 0 {
			maxHelp = 10
		}
		helpDoc := &db.DbAllianceHelp{
			HelpID:          helpID,
			AllianceID:      a.AllianceID,
			PlayerID:        req.PlayerID,
			Nickname:        req.Nickname,
			CurrentServerID: req.CurrentServerID,
			QueueID:         req.QueueID,
			QueueType:       req.QueueType,
			HelpCount:       0,
			MaxHelpCount:    maxHelp,
			CreatedAt:       clock.NowMillis(),
		}
		state.HelpMap[helpID] = helpDoc
		if mongo.Db.DbAllianceHelp != nil {
			_ = mongo.Db.DbAllianceHelp.Replace(helpID, helpDoc)
		}
		return &rpcpb.AllianceActorOpAnswer{Ok: true}, nil

	case ActOpClickHelpAll:
		var req struct {
			HelperID   int64  `json:"helperId"`
			HelperName string `json:"helperName"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		if _, exists := state.MemberMap[req.HelperID]; !exists {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
		}
		var helpedCount int32
		for helpID, h := range state.HelpMap {
			if h.PlayerID == req.HelperID || h.HelpCount >= h.MaxHelpCount {
				continue
			}
			already := false
			for _, hid := range h.HelperIDs {
				if hid == req.HelperID {
					already = true
					break
				}
			}
			if already {
				continue
			}
			h.HelperIDs = append(h.HelperIDs, req.HelperID)
			h.HelpCount++
			helpedCount++

			// 实时查找受助盟友当前所在游戏服（本服或 1001 KvK！）并主动推送减时！
			targetServerID := h.CurrentServerID
			if member, ok := state.MemberMap[h.PlayerID]; ok && member.CurrentServerID > 0 {
				targetServerID = member.CurrentServerID
			}
			allianceManager.notifyGame(targetServerID, &rpcpb.GameAllianceNotifyAsk{
				PlayerId:    h.PlayerID,
				EventType:   4,
				AllianceId:  a.AllianceID,
				AllianceTag: a.Tag,
				QueueId:     h.QueueID,
				HelpCount:   h.HelpCount,
				Notice:      fmt.Sprintf("盟友 %s 帮助你加速了队列", req.HelperName),
			})

			if h.HelpCount >= h.MaxHelpCount {
				delete(state.HelpMap, helpID)
				if mongo.Db.DbAllianceHelp != nil {
					_, _ = mongo.Db.DbAllianceHelp.DeleteOne(helpID)
				}
			} else if mongo.Db.DbAllianceHelp != nil {
				_ = mongo.Db.DbAllianceHelp.Replace(helpID, h)
			}
		}
		payload, _ := json.Marshal(map[string]any{"helpedCount": helpedCount})
		return &rpcpb.AllianceActorOpAnswer{Ok: true, Payload: payload}, nil

	case ActOpDonateTech:
		var req struct {
			PlayerID int64 `json:"playerId"`
			TechID   int32 `json:"techId"`
			ExpGain  int32 `json:"expGain"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		member := state.MemberMap[req.PlayerID]
		if member == nil {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
		}
		techCfg := config.Tables().TbSlgTechConfig.Get(req.TechID)
		if techCfg == nil || techCfg.Category != 3 {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_CONFIG_NOT_FOUND)}, nil
		}
		curLv := a.TechLevels[req.TechID]
		if curLv >= techCfg.MaxLevel {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TECH_MAX_LEVEL)}, nil
		}
		expGain := int64(req.ExpGain)
		if expGain <= 0 {
			expGain = 100
		}
		a.TechExp[req.TechID] += expGain
		member.DonatePoints += expGain
		if mongo.Db.DbAllianceMember != nil {
			_ = mongo.Db.DbAllianceMember.Replace(member.PlayerID, member)
		}

		needExp := int64((curLv + 1) * 500)
		leveledUp := false
		if a.TechExp[req.TechID] >= needExp {
			a.TechExp[req.TechID] -= needExp
			a.TechLevels[req.TechID] = curLv + 1
			leveledUp = true
			allianceManager.appendLog(state, fmt.Sprintf("联盟科技【%s】升至 Lv.%d！", techCfg.Name, curLv+1))
		}
		allianceManager.saveAllianceDoc(a)

		// 科技升级时，主动推送全部在线成员当前所在游戏服（含 KvK 1001）即时重算 SlgAttrTable！
		if leveledUp {
			techSnap := allianceManager.allianceProtoManager.CloneTechLevels(a.TechLevels)
			pushRaw, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
				EventType: 5,
				Notice:    fmt.Sprintf("联盟科技【%s】升至 Lv.%d", techCfg.Name, curLv+1),
				Alliance:  allianceManager.buildDetailProto(state),
			})
			for _, m := range state.MemberMap {
				if state.MemberOnlineMap[m.PlayerID] {
					allianceManager.notifyGame(m.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
						PlayerId:        m.PlayerID,
						EventType:       5,
						AllianceId:      a.AllianceID,
						AllianceTag:     a.Tag,
						TechLevels:      techSnap,
						Notice:          fmt.Sprintf("联盟科技【%s】升至 Lv.%d", techCfg.Name, curLv+1),
						AlliancePushRaw: pushRaw,
					})
				}
			}
		}

		payload, _ := json.Marshal(map[string]any{
			"techLevels": a.TechLevels,
			"techExp":    a.TechExp,
			"leveledUp":  leveledUp,
		})
		return &rpcpb.AllianceActorOpAnswer{Ok: true, Payload: payload}, nil

	case ActOpReserveTerritory:
		var req struct {
			PlayerID int64 `json:"playerId"`
			Delta    int32 `json:"delta"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		member := state.MemberMap[req.PlayerID]
		if member == nil {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
		}
		limit := allianceManager.territoryLimit(a)
		nextCount := a.TerritoryCount + req.Delta
		if req.Delta > 0 && nextCount > limit {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_FLAG_LIMIT_REACHED)}, nil
		}
		if nextCount < 0 {
			nextCount = 0
		}
		a.TerritoryCount = nextCount
		allianceManager.saveAllianceDoc(a)
		payload, _ := json.Marshal(map[string]any{
			"territoryCount": a.TerritoryCount,
			"territoryLimit": limit,
		})
		return &rpcpb.AllianceActorOpAnswer{Ok: true, Payload: payload}, nil

	case ActOpUpdateMember:
		var req struct {
			PlayerID        int64  `json:"playerId"`
			CurrentServerID int32  `json:"currentServerId"`
			Online          bool   `json:"online"`
			Power           int64  `json:"power"`
			Nickname        string `json:"nickname"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		member := state.MemberMap[req.PlayerID]
		if member == nil {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
		}
		state.MemberOnlineMap[req.PlayerID] = req.Online
		changed := false
		if req.CurrentServerID > 0 && member.CurrentServerID != req.CurrentServerID {
			member.CurrentServerID = req.CurrentServerID
			changed = true
		}
		if req.Power > 0 && member.Power != req.Power {
			member.Power = req.Power
			changed = true
		}
		if req.Nickname != "" && member.Nickname != req.Nickname {
			member.Nickname = req.Nickname
			changed = true
		}
		if changed {
			if mongo.Db.DbAllianceMember != nil {
				_ = mongo.Db.DbAllianceMember.Replace(member.PlayerID, member)
			}
			allianceManager.recalcPowerAndSyncSummary(state)
		}
		return &rpcpb.AllianceActorOpAnswer{Ok: true}, nil

	case ActOpGetPlayerInfo:
		var req struct {
			PlayerID int64 `json:"playerId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		member := state.MemberMap[req.PlayerID]
		if member == nil {
			return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
		}
		memberIDs := make([]int64, 0, len(state.MemberMap))
		memberServer := make(map[int64]int32, len(state.MemberMap))
		for _, m := range state.MemberMap {
			memberIDs = append(memberIDs, m.PlayerID)
			memberServer[m.PlayerID] = m.CurrentServerID
		}
		resp := &rpcpb.AllianceRpcGetPlayerAllianceAnswer{
			AllianceId:   a.AllianceID,
			AllianceName: a.Name,
			AllianceTag:  a.Tag,
			SectorId:     a.SectorID,
			Rank:         member.Rank,
			TechLevels:   allianceManager.allianceProtoManager.CloneTechLevels(a.TechLevels),
			MemberIds:    memberIDs,
			MemberServer: memberServer,
		}
		raw, _ := proto.Marshal(resp)
		return &rpcpb.AllianceActorOpAnswer{Ok: true, Payload: raw}, nil
	}

	return &rpcpb.AllianceActorOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM)}, nil
}

/*
功能: HandleAllianceShutdown 停服保存并关闭单个 AllianceActor
*/
func (allianceManager *AllianceManager) HandleAllianceShutdown(allianceActor *allianceactor.AllianceActor) (*rpcpb.AllianceActorShutdownAnswer, error) {
	if allianceActor.State != nil && allianceActor.State.Alliance != nil {
		allianceManager.saveAllianceDoc(allianceActor.State.Alliance)
	}
	allianceActor.Close()
	return &rpcpb.AllianceActorShutdownAnswer{Ok: true}, nil
}
