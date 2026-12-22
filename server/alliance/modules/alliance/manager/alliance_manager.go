package manager

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/proto"

	allianceactor "simplegoactor/server/alliance/modules/alliance/actor"
	mgractor "simplegoactor/server/alliance/modules/alliancemgr/actor"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/define"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
)

// GameNotifier 主动推送游戏服的抽象函数（生产环境默认调用 rpc.PostGame，单元测试可注入记录器验证）
type GameNotifier func(targetServerID int32, ask *rpcpb.GameAllianceNotifyAsk)

/*
负责在单联盟 AllianceActor 邮箱内串行处理成员/审批/帮助/科技/领地业务
*/
type AllianceManager struct {
	allianceProtoManager *AllianceProtoManager `inject:""` //将联盟状态快照组装为客户端 AllianceDetail Protobuf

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
	// 1. 校验是否已加载并初始化内存状态容器
	state := allianceActor.State
	if state.Loaded {
		return state.Alliance != nil
	}
	state.Loaded = true
	state.MemberMap = make(map[int64]*db.DbAllianceMember)
	state.MemberOnlineMap = make(map[int64]bool)
	state.ApplyMap = make(map[int64]*db.DbAllianceApply)
	state.HelpMap = make(map[string]*db.DbAllianceHelp)

	// 2. 加载联盟主文档并补齐科技映射表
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

	// 3. 分表加载联盟成员、入盟申请、联盟帮助与动态日志集合
	if mongo.Db.DbAllianceMember != nil {
		dbAllianceMember := mongo.Schema[db.DbAllianceMember]()
		members, _ := mongo.Db.DbAllianceMember.FindMany(
			mongo.Eq(dbAllianceMember, &dbAllianceMember.AllianceID, allianceID),
			mongo.NoSort[db.DbAllianceMember](),
			500,
		)
		for _, memberDoc := range members {
			state.MemberMap[memberDoc.PlayerID] = memberDoc
		}
	}
	if mongo.Db.DbAllianceApply != nil {
		dbAllianceApply := mongo.Schema[db.DbAllianceApply]()
		applies, _ := mongo.Db.DbAllianceApply.FindMany(
			mongo.Eq(dbAllianceApply, &dbAllianceApply.AllianceID, allianceID),
			mongo.NoSort[db.DbAllianceApply](),
			200,
		)
		for _, applyDoc := range applies {
			state.ApplyMap[applyDoc.PlayerID] = applyDoc
		}
	}
	if mongo.Db.DbAllianceHelp != nil {
		dbAllianceHelp := mongo.Schema[db.DbAllianceHelp]()
		helps, _ := mongo.Db.DbAllianceHelp.FindMany(
			mongo.Eq(dbAllianceHelp, &dbAllianceHelp.AllianceID, allianceID),
			mongo.NoSort[db.DbAllianceHelp](),
			500,
		)
		for _, helpDoc := range helps {
			state.HelpMap[helpDoc.HelpID] = helpDoc
		}
	}
	if mongo.Db.DbAllianceLog != nil {
		dbAllianceLog := mongo.Schema[db.DbAllianceLog]()
		logs, _ := mongo.Db.DbAllianceLog.FindMany(
			mongo.Eq(dbAllianceLog, &dbAllianceLog.AllianceID, allianceID),
			mongo.SortBy(mongo.Desc(dbAllianceLog, &dbAllianceLog.CreatedAt)),
			50,
		)
		state.Logs = logs
	}
	return true
}

/*
功能: saveAllianceDoc 保存联盟主文档持久化数据至独立联盟库
*/
func (allianceManager *AllianceManager) saveAllianceDoc(allianceDoc *db.DbAlliance) {
	if mongo.Db.DbAlliance == nil || allianceDoc == nil {
		return
	}
	allianceDoc.UpdatedAt = clock.NowMillis()
	_ = mongo.Db.DbAlliance.Replace(allianceDoc.AllianceID, allianceDoc)
}

/*
功能: appendLog 向联盟动态日志列表追加记录并持久化保存
*/
func (allianceManager *AllianceManager) appendLog(state *allianceactor.AllianceActorState, content string) {
	// 1. 构造新日志记录并头插至内存列表（保留最近 50 条）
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

	// 2. 持久化写入联盟日志集合
	if mongo.Db.DbAllianceLog != nil {
		_, _ = mongo.Db.DbAllianceLog.Insert(entry)
	}
}

/*
功能: recalcPowerAndSyncSummary 重算联盟总战力并异步同步摘要索引至所属分服 AllianceMgrActor
*/
func (allianceManager *AllianceManager) recalcPowerAndSyncSummary(state *allianceactor.AllianceActorState) {
	// 1. 汇总全盟成员战力并更新保存联盟主文档
	if state.Alliance == nil {
		return
	}
	var totalPower int64
	for _, memberDoc := range state.MemberMap {
		totalPower += memberDoc.Power
	}
	state.Alliance.Power = totalPower
	allianceManager.saveAllianceDoc(state.Alliance)

	// 2. 异步推送最新联盟摘要至所属分服 AllianceMgrActor
	_ = actor.PostProto(
		mgractor.AllianceMgrActorID{SectorID: state.Alliance.SectorID},
		&rpcpb.AllianceMgrUpdateSummaryAsk{
			AllianceId:  state.Alliance.AllianceID,
			SectorId:    state.Alliance.SectorID,
			Name:        state.Alliance.Name,
			Tag:         state.Alliance.Tag,
			Notice:      state.Alliance.Notice,
			LeaderId:    state.Alliance.LeaderID,
			LeaderName:  state.Alliance.LeaderName,
			MemberCount: int32(len(state.MemberMap)),
			Power:       totalPower,
		},
	)
}

/*
功能: territoryLimit 依据联盟领地科技等级计算当前允许放置的领地旗帜与要塞上限
*/
func (allianceManager *AllianceManager) territoryLimit(allianceDoc *db.DbAlliance) int32 {
	if allianceDoc == nil {
		return 5
	}
	return 5 + allianceDoc.TechLevels[301]*3
}

/*
功能: maxAllianceMembers 读取配置的联盟成员上限
*/
func (allianceManager *AllianceManager) maxAllianceMembers() int {
	maxMembers := int(config.Global().AllianceMaxMembers)
	if maxMembers <= 0 {
		return 50
	}
	return maxMembers
}

/*
功能: buildDetailProto 委托 AllianceProtoManager 组装当前联盟的完整客户端详情视图
*/
func (allianceManager *AllianceManager) buildDetailProto(state *allianceactor.AllianceActorState) *clientpb.AllianceDetail {
	return allianceManager.allianceProtoManager.BuildDetailProto(state, int32(allianceManager.maxAllianceMembers()), allianceManager.territoryLimit(state.Alliance))
}

/*
功能: HandleInitNewAlliance 初始化新建联盟内存状态、持久化盟主与联盟文档并返回详情快照
*/
func (allianceManager *AllianceManager) HandleInitNewAlliance(
	allianceActor *allianceactor.AllianceActor,
	ask *rpcpb.AllianceActorInitNewAsk,
) (*rpcpb.AllianceActorInitNewAnswer, error) {
	// 1. 初始化单联盟 Actor 内存集合与默认联盟公告
	state := allianceActor.State
	nowMs := clock.NowMillis()
	notice := strings.TrimSpace(ask.GetNotice())
	if notice == "" {
		notice = "欢迎加入联盟，齐心征战王国！"
	}
	state.Loaded = true
	state.MemberMap = make(map[int64]*db.DbAllianceMember)
	state.MemberOnlineMap = make(map[int64]bool)
	state.ApplyMap = make(map[int64]*db.DbAllianceApply)
	state.HelpMap = make(map[string]*db.DbAllianceHelp)
	state.Alliance = &db.DbAlliance{
		AllianceID: ask.GetAllianceId(),
		SectorID:   ask.GetSectorId(),
		Name:       ask.GetName(),
		Tag:        ask.GetTag(),
		LeaderID:   ask.GetPlayerId(),
		LeaderName: ask.GetNickname(),
		Notice:     notice,
		Level:      1,
		Power:      ask.GetPower(),
		TechLevels: map[int32]int32{301: 0, 302: 0, 303: 0},
		TechExp:    map[int32]int64{301: 0, 302: 0, 303: 0},
		CreatedAt:  nowMs,
		UpdatedAt:  nowMs,
	}

	// 2. 创建 R5 盟主成员记录并落盘联盟主文档与建盟日志
	leader := &db.DbAllianceMember{
		PlayerID:        ask.GetPlayerId(),
		AllianceID:      ask.GetAllianceId(),
		SectorID:        ask.GetSectorId(),
		Nickname:        ask.GetNickname(),
		Rank:            5,
		Power:           ask.GetPower(),
		CurrentServerID: ask.GetCurrentServerId(),
		JoinedAt:        nowMs,
	}
	state.MemberMap[ask.GetPlayerId()] = leader
	state.MemberOnlineMap[ask.GetPlayerId()] = true
	allianceManager.saveAllianceDoc(state.Alliance)
	if mongo.Db.DbAllianceMember != nil {
		_ = mongo.Db.DbAllianceMember.Replace(leader.PlayerID, leader)
	}
	allianceManager.appendLog(state, fmt.Sprintf("%s 创建了联盟 [%s]%s", ask.GetNickname(), ask.GetTag(), ask.GetName()))

	// 3. 序列化联盟完整详情并返回
	detailBytes, _ := proto.Marshal(allianceManager.buildDetailProto(state))
	return &rpcpb.AllianceActorInitNewAnswer{Ok: true, PayloadRaw: detailBytes}, nil
}

/*
功能: HandleQueryAllianceDetail 查询单联盟完整详情快照
*/
func (allianceManager *AllianceManager) HandleQueryAllianceDetail(
	allianceActor *allianceactor.AllianceActor,
	_ *rpcpb.AllianceActorGetDetailAsk,
) (*rpcpb.AllianceActorGetDetailAnswer, error) {
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorGetDetailAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	detailBytes, _ := proto.Marshal(allianceManager.buildDetailProto(allianceActor.State))
	return &rpcpb.AllianceActorGetDetailAnswer{Ok: true, PayloadRaw: detailBytes}, nil
}

/*
功能: HandleSubmitAllianceApply 处理玩家提交入盟申请并推送在线管理官审批提醒
*/
func (allianceManager *AllianceManager) HandleSubmitAllianceApply(
	allianceActor *allianceactor.AllianceActor,
	ask *rpcpb.AllianceActorApplyAsk,
) (*rpcpb.AllianceActorApplyAnswer, error) {
	// 1. 懒加载联盟数据并校验同区服、未入盟与人数上限
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorApplyAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	state := allianceActor.State
	allianceDoc := state.Alliance
	if ask.GetSectorId() != allianceDoc.SectorID {
		return &rpcpb.AllianceActorApplyAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_CROSS_SECTOR_FORBIDDEN)}, nil
	}
	if _, exists := state.MemberMap[ask.GetPlayerId()]; exists {
		return &rpcpb.AllianceActorApplyAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_ALREADY_IN)}, nil
	}
	if len(state.MemberMap) >= allianceManager.maxAllianceMembers() {
		return &rpcpb.AllianceActorApplyAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_FULL)}, nil
	}

	// 2. 写入入盟申请缓存并持久化
	applyDoc := &db.DbAllianceApply{
		ID:         fmt.Sprintf("%d:%d", allianceDoc.AllianceID, ask.GetPlayerId()),
		AllianceID: allianceDoc.AllianceID,
		PlayerID:   ask.GetPlayerId(),
		Nickname:   ask.GetNickname(),
		Power:      ask.GetPower(),
		Message:    strings.TrimSpace(ask.GetMessage()),
		AppliedAt:  clock.NowMillis(),
	}
	state.ApplyMap[ask.GetPlayerId()] = applyDoc
	if mongo.Db.DbAllianceApply != nil {
		_ = mongo.Db.DbAllianceApply.Replace(applyDoc.ID, applyDoc)
	}

	// 3. 主动通知所有在线的 R4/R5 审批官所在游戏服
	detailBytes, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
		EventType: define.AllianceEventNewApply,
		Notice:    fmt.Sprintf("%s 申请加入联盟", ask.GetNickname()),
		Alliance:  allianceManager.buildDetailProto(state),
	})
	for _, memberDoc := range state.MemberMap {
		if memberDoc.Rank >= define.AllianceRankOfficer && state.MemberOnlineMap[memberDoc.PlayerID] {
			allianceManager.notifyGame(memberDoc.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
				PlayerId:        memberDoc.PlayerID,
				EventType:       define.AllianceEventNewApply,
				AllianceId:      allianceDoc.AllianceID,
				AllianceTag:     allianceDoc.Tag,
				Notice:          fmt.Sprintf("%s 申请加入联盟", ask.GetNickname()),
				AlliancePushRaw: detailBytes,
			})
		}
	}
	return &rpcpb.AllianceActorApplyAnswer{Ok: true}, nil
}

/*
功能: HandleReviewAllianceApply 审批玩家入盟申请（批准时原子绑定区服归属索引并推送新成员游戏服生效科技）
*/
func (allianceManager *AllianceManager) HandleReviewAllianceApply(
	allianceActor *allianceactor.AllianceActor,
	ask *rpcpb.AllianceActorApproveAsk,
) (*rpcpb.AllianceActorApproveAnswer, error) {
	// 1. 懒加载联盟数据并校验审批官权限与申请记录存在性
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorApproveAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	state := allianceActor.State
	allianceDoc := state.Alliance
	operator := state.MemberMap[ask.GetOperatorId()]
	if operator == nil || operator.Rank < 4 {
		return &rpcpb.AllianceActorApproveAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NO_PERMISSION)}, nil
	}
	applyDoc, exists := state.ApplyMap[ask.GetApplicantId()]
	if !exists {
		return &rpcpb.AllianceActorApproveAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_APPLY_NOT_FOUND)}, nil
	}
	delete(state.ApplyMap, ask.GetApplicantId())
	if mongo.Db.DbAllianceApply != nil {
		_, _ = mongo.Db.DbAllianceApply.DeleteOne(applyDoc.ID)
	}

	// 2. 若拒绝申请则直接返回最新详情
	if !ask.GetApprove() {
		detailBytes, _ := proto.Marshal(allianceManager.buildDetailProto(state))
		return &rpcpb.AllianceActorApproveAnswer{Ok: true, PayloadRaw: detailBytes}, nil
	}

	// 3. 批准入盟：校验人数上限并经 AllianceMgrService 原子绑定玩家归属防并发双盟
	if len(state.MemberMap) >= allianceManager.maxAllianceMembers() {
		return &rpcpb.AllianceActorApproveAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_FULL)}, nil
	}
	bindAns, bindErr := actor.CallProto[*rpcpb.AllianceMgrBindPlayerAnswer](
		mgractor.AllianceMgrActorID{SectorID: allianceDoc.SectorID},
		&rpcpb.AllianceMgrBindPlayerAsk{PlayerId: ask.GetApplicantId(), AllianceId: allianceDoc.AllianceID},
	)
	if bindErr != nil || bindAns == nil || !bindAns.GetOk() {
		code := int32(clientpb.ErrorCode_ALLIANCE_ALREADY_IN)
		if bindAns != nil && bindAns.GetErrorCode() > 0 {
			code = bindAns.GetErrorCode()
		}
		return &rpcpb.AllianceActorApproveAnswer{Ok: false, ErrorCode: code}, nil
	}

	// 4. 创建成员文档落库、重算总战力并推送新成员游戏服刷新联盟归属与科技加成
	member := &db.DbAllianceMember{
		PlayerID:        applyDoc.PlayerID,
		AllianceID:      allianceDoc.AllianceID,
		SectorID:        allianceDoc.SectorID,
		Nickname:        applyDoc.Nickname,
		Rank:            1,
		Power:           applyDoc.Power,
		CurrentServerID: allianceDoc.SectorID,
		JoinedAt:        clock.NowMillis(),
	}
	state.MemberMap[member.PlayerID] = member
	state.MemberOnlineMap[member.PlayerID] = true
	if mongo.Db.DbAllianceMember != nil {
		_ = mongo.Db.DbAllianceMember.Replace(member.PlayerID, member)
	}
	allianceManager.appendLog(state, fmt.Sprintf("%s 批准了 %s 加入联盟", operator.Nickname, member.Nickname))
	allianceManager.recalcPowerAndSyncSummary(state)

	detail := allianceManager.buildDetailProto(state)
	pushRaw, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
		EventType: define.AllianceEventJoinApproved,
		Notice:    fmt.Sprintf("你已加入联盟 [%s]%s", allianceDoc.Tag, allianceDoc.Name),
		Alliance:  detail,
	})
	allianceManager.notifyGame(member.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
		PlayerId:        member.PlayerID,
		EventType:       define.AllianceEventJoinApproved,
		AllianceId:      allianceDoc.AllianceID,
		AllianceTag:     allianceDoc.Tag,
		TechLevels:      allianceManager.allianceProtoManager.CloneTechLevels(allianceDoc.TechLevels),
		Notice:          fmt.Sprintf("你已加入联盟 [%s]%s", allianceDoc.Tag, allianceDoc.Name),
		AlliancePushRaw: pushRaw,
	})
	detailBytes, _ := proto.Marshal(detail)
	return &rpcpb.AllianceActorApproveAnswer{Ok: true, PayloadRaw: detailBytes}, nil
}

/*
功能: HandleLeaveOrKickMember 处理主动退盟或高职级踢出成员（最后一名成员退出时自动解散联盟）
*/
func (allianceManager *AllianceManager) HandleLeaveOrKickMember(
	allianceActor *allianceactor.AllianceActor,
	ask *rpcpb.AllianceActorLeaveOrKickAsk,
) (*rpcpb.AllianceActorLeaveOrKickAnswer, error) {
	// 1. 懒加载联盟数据并校验操作者与目标成员身份及职级权限
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorLeaveOrKickAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	state := allianceActor.State
	allianceDoc := state.Alliance
	operator := state.MemberMap[ask.GetOperatorId()]
	if operator == nil {
		return &rpcpb.AllianceActorLeaveOrKickAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	targetID := ask.GetTargetId()
	if targetID <= 0 {
		targetID = ask.GetOperatorId()
	}
	target := state.MemberMap[targetID]
	if target == nil {
		return &rpcpb.AllianceActorLeaveOrKickAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	isSelf := targetID == ask.GetOperatorId()
	if !isSelf {
		if operator.Rank < define.AllianceRankOfficer || operator.Rank <= target.Rank {
			return &rpcpb.AllianceActorLeaveOrKickAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NO_PERMISSION)}, nil
		}
	} else if target.Rank == define.AllianceRankLeader && len(state.MemberMap) > 1 {
		return &rpcpb.AllianceActorLeaveOrKickAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_LEADER_CANNOT_LEAVE)}, nil
	}

	// 2. 移除成员、清理其未完成求助并异步解绑区服归属索引
	delete(state.MemberMap, targetID)
	delete(state.MemberOnlineMap, targetID)
	for helpID, helpDoc := range state.HelpMap {
		if helpDoc.PlayerID == targetID {
			delete(state.HelpMap, helpID)
			if mongo.Db.DbAllianceHelp != nil {
				_, _ = mongo.Db.DbAllianceHelp.DeleteOne(helpID)
			}
		}
	}
	if mongo.Db.DbAllianceMember != nil {
		_, _ = mongo.Db.DbAllianceMember.DeleteOne(targetID)
	}
	_ = actor.PostProto(
		mgractor.AllianceMgrActorID{SectorID: allianceDoc.SectorID},
		&rpcpb.AllianceMgrUnbindPlayerAsk{PlayerId: targetID},
	)

	// 3. 记录退盟/踢出日志，踢出场景下主动推送被踢成员所在游戏服清除联盟状态
	if !isSelf {
		allianceManager.appendLog(state, fmt.Sprintf("%s 将 %s 移出了联盟", operator.Nickname, target.Nickname))
		pushRaw, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
			EventType: define.AllianceEventKicked,
			Notice:    fmt.Sprintf("你已被移出联盟 [%s]%s", allianceDoc.Tag, allianceDoc.Name),
		})
		allianceManager.notifyGame(target.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
			PlayerId:        targetID,
			EventType:       define.AllianceEventKicked,
			AllianceId:      0,
			AllianceTag:     "",
			TechLevels:      map[int32]int32{},
			Notice:          fmt.Sprintf("你已被移出联盟 [%s]%s", allianceDoc.Tag, allianceDoc.Name),
			AlliancePushRaw: pushRaw,
		})
	} else {
		allianceManager.appendLog(state, fmt.Sprintf("%s 退出了联盟", target.Nickname))
	}

	// 4. 若联盟已空则删除联盟文档、释放名称并关闭 Actor，否则重算总战力并刷新摘要
	if len(state.MemberMap) == 0 {
		if mongo.Db.DbAlliance != nil {
			_, _ = mongo.Db.DbAlliance.DeleteOne(allianceDoc.AllianceID)
		}
		_ = actor.PostProto(
			mgractor.AllianceMgrActorID{SectorID: allianceDoc.SectorID},
			&rpcpb.AllianceMgrDeleteAllianceAsk{AllianceId: allianceDoc.AllianceID},
		)
		allianceActor.Close()
	} else {
		allianceManager.recalcPowerAndSyncSummary(state)
	}
	return &rpcpb.AllianceActorLeaveOrKickAnswer{Ok: true}, nil
}

/*
功能: HandleChangeMemberRank 调整联盟成员职级（含 R5 盟主禅让）与官职并推送通知
*/
func (allianceManager *AllianceManager) HandleChangeMemberRank(
	allianceActor *allianceactor.AllianceActor,
	ask *rpcpb.AllianceActorSetRankAsk,
) (*rpcpb.AllianceActorSetRankAnswer, error) {
	// 1. 懒加载联盟数据并校验盟主权限与职级参数合法性
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorSetRankAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	state := allianceActor.State
	allianceDoc := state.Alliance
	operator := state.MemberMap[ask.GetOperatorId()]
	target := state.MemberMap[ask.GetTargetId()]
	if operator == nil || target == nil {
		return &rpcpb.AllianceActorSetRankAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	if operator.Rank < define.AllianceRankLeader || ask.GetRank() < define.AllianceRankMin || ask.GetRank() > define.AllianceRankLeader || ask.GetOperatorId() == ask.GetTargetId() {
		return &rpcpb.AllianceActorSetRankAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NO_PERMISSION)}, nil
	}

	// 2. 更新成员职级与官职（任命 R5 时同步完成盟主禅让）并持久化
	if ask.GetRank() == define.AllianceRankLeader {
		operator.Rank = define.AllianceRankOfficer
		target.Rank = define.AllianceRankLeader
		allianceDoc.LeaderID = target.PlayerID
		allianceDoc.LeaderName = target.Nickname
		if mongo.Db.DbAllianceMember != nil {
			_ = mongo.Db.DbAllianceMember.Replace(operator.PlayerID, operator)
		}
	} else {
		target.Rank = ask.GetRank()
	}
	target.OfficialType = ask.GetOfficialType()
	if mongo.Db.DbAllianceMember != nil {
		_ = mongo.Db.DbAllianceMember.Replace(target.PlayerID, target)
	}
	allianceManager.appendLog(state, fmt.Sprintf("%s 将 %s 任命为 R%d", operator.Nickname, target.Nickname, target.Rank))
	allianceManager.recalcPowerAndSyncSummary(state)

	// 3. 推送目标成员所在游戏服更新职级并返回最新联盟详情
	detail := allianceManager.buildDetailProto(state)
	pushRaw, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
		EventType: define.AllianceEventRankChanged,
		Notice:    fmt.Sprintf("你的联盟职级已调整为 R%d", target.Rank),
		Alliance:  detail,
	})
	allianceManager.notifyGame(target.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
		PlayerId:        target.PlayerID,
		EventType:       define.AllianceEventRankChanged,
		AllianceId:      allianceDoc.AllianceID,
		AllianceTag:     allianceDoc.Tag,
		Notice:          fmt.Sprintf("你的联盟职级已调整为 R%d", target.Rank),
		AlliancePushRaw: pushRaw,
	})
	detailBytes, _ := proto.Marshal(detail)
	return &rpcpb.AllianceActorSetRankAnswer{Ok: true, PayloadRaw: detailBytes}, nil
}

/*
功能: HandleQueryAllianceHelpList 查询当前玩家可协助的盟友待帮助队列列表
*/
func (allianceManager *AllianceManager) HandleQueryAllianceHelpList(
	allianceActor *allianceactor.AllianceActor,
	ask *rpcpb.AllianceActorListHelpAsk,
) (*rpcpb.AllianceActorListHelpAnswer, error) {
	// 1. 懒加载联盟数据并过滤出当前玩家可协助的盟友队列
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorListHelpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	state := allianceActor.State
	items := make([]*clientpb.AllianceHelpItem, 0, len(state.HelpMap))
	for _, helpDoc := range state.HelpMap {
		if helpDoc.PlayerID == ask.GetPlayerId() || helpDoc.HelpCount >= helpDoc.MaxHelpCount {
			continue
		}
		alreadyHelped := false
		for _, helperID := range helpDoc.HelperIDs {
			if helperID == ask.GetPlayerId() {
				alreadyHelped = true
				break
			}
		}
		if alreadyHelped {
			continue
		}
		items = append(items, &clientpb.AllianceHelpItem{
			HelpId:       helpDoc.HelpID,
			PlayerId:     helpDoc.PlayerID,
			Nickname:     helpDoc.Nickname,
			QueueId:      helpDoc.QueueID,
			QueueType:    helpDoc.QueueType,
			HelpCount:    helpDoc.HelpCount,
			MaxHelpCount: helpDoc.MaxHelpCount,
		})
	}

	// 2. 序列化待帮助队列列表并返回
	respBytes, _ := proto.Marshal(&clientpb.AllianceHelpListResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Items: items,
	})
	return &rpcpb.AllianceActorListHelpAnswer{Ok: true, PayloadRaw: respBytes}, nil
}

/*
功能: HandleSubmitAllianceHelp 发布玩家内城队列联盟求助
*/
func (allianceManager *AllianceManager) HandleSubmitAllianceHelp(
	allianceActor *allianceactor.AllianceActor,
	ask *rpcpb.AllianceActorRequestHelpAsk,
) (*rpcpb.AllianceActorRequestHelpAnswer, error) {
	// 1. 懒加载联盟数据并校验成员身份及队列未重复求助
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorRequestHelpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	state := allianceActor.State
	allianceDoc := state.Alliance
	if _, exists := state.MemberMap[ask.GetPlayerId()]; !exists {
		return &rpcpb.AllianceActorRequestHelpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	helpID := fmt.Sprintf("%d:%s", ask.GetPlayerId(), ask.GetQueueId())
	if _, exists := state.HelpMap[helpID]; exists {
		return &rpcpb.AllianceActorRequestHelpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_HELP_ALREADY_SENT)}, nil
	}

	// 2. 写入求助记录并落盘
	maxHelp := ask.GetMaxHelpCount()
	if maxHelp <= 0 {
		maxHelp = 10
	}
	helpDoc := &db.DbAllianceHelp{
		HelpID:          helpID,
		AllianceID:      allianceDoc.AllianceID,
		PlayerID:        ask.GetPlayerId(),
		Nickname:        ask.GetNickname(),
		CurrentServerID: ask.GetCurrentServerId(),
		QueueID:         ask.GetQueueId(),
		QueueType:       ask.GetQueueType(),
		HelpCount:       0,
		MaxHelpCount:    maxHelp,
		CreatedAt:       clock.NowMillis(),
	}
	state.HelpMap[helpID] = helpDoc
	if mongo.Db.DbAllianceHelp != nil {
		_ = mongo.Db.DbAllianceHelp.Replace(helpID, helpDoc)
	}
	return &rpcpb.AllianceActorRequestHelpAnswer{Ok: true}, nil
}

/*
功能: HandleHelpAllAllianceMembers 一键帮助全部盟友并向受助人当前所在游戏服（含 1001 KvK）实时推送减时
*/
func (allianceManager *AllianceManager) HandleHelpAllAllianceMembers(
	allianceActor *allianceactor.AllianceActor,
	ask *rpcpb.AllianceActorClickHelpAllAsk,
) (*rpcpb.AllianceActorClickHelpAllAnswer, error) {
	// 1. 懒加载联盟数据并校验施助者成员身份
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorClickHelpAllAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	state := allianceActor.State
	allianceDoc := state.Alliance
	if _, exists := state.MemberMap[ask.GetHelperId()]; !exists {
		return &rpcpb.AllianceActorClickHelpAllAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 遍历所有可帮助队列，累加帮助次数并向受助人当前游戏服推送加速通知
	var helpedCount int32
	for helpID, helpDoc := range state.HelpMap {
		if helpDoc.PlayerID == ask.GetHelperId() || helpDoc.HelpCount >= helpDoc.MaxHelpCount {
			continue
		}
		alreadyHelped := false
		for _, helperID := range helpDoc.HelperIDs {
			if helperID == ask.GetHelperId() {
				alreadyHelped = true
				break
			}
		}
		if alreadyHelped {
			continue
		}
		helpDoc.HelperIDs = append(helpDoc.HelperIDs, ask.GetHelperId())
		helpDoc.HelpCount++
		helpedCount++

		targetServerID := helpDoc.CurrentServerID
		if memberDoc, ok := state.MemberMap[helpDoc.PlayerID]; ok && memberDoc.CurrentServerID > 0 {
			targetServerID = memberDoc.CurrentServerID
		}
		allianceManager.notifyGame(targetServerID, &rpcpb.GameAllianceNotifyAsk{
			PlayerId:    helpDoc.PlayerID,
			EventType:   define.AllianceEventHelpClicked,
			AllianceId:  allianceDoc.AllianceID,
			AllianceTag: allianceDoc.Tag,
			QueueId:     helpDoc.QueueID,
			HelpCount:   helpDoc.HelpCount,
			Notice:      fmt.Sprintf("盟友 %s 帮助你加速了队列", ask.GetHelperName()),
		})

		if helpDoc.HelpCount >= helpDoc.MaxHelpCount {
			delete(state.HelpMap, helpID)
			if mongo.Db.DbAllianceHelp != nil {
				_, _ = mongo.Db.DbAllianceHelp.DeleteOne(helpID)
			}
		} else if mongo.Db.DbAllianceHelp != nil {
			_ = mongo.Db.DbAllianceHelp.Replace(helpID, helpDoc)
		}
	}
	return &rpcpb.AllianceActorClickHelpAllAnswer{Ok: true, HelpedCount: helpedCount}, nil
}

/*
功能: HandleDonateAllianceTech 捐献联盟科技并在升级时推送全部在线成员当前所在游戏服重算属性
*/
func (allianceManager *AllianceManager) HandleDonateAllianceTech(
	allianceActor *allianceactor.AllianceActor,
	ask *rpcpb.AllianceActorDonateTechAsk,
) (*rpcpb.AllianceActorDonateTechAnswer, error) {
	// 1. 懒加载联盟数据并校验成员身份、联盟科技配置与满级上限
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorDonateTechAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	state := allianceActor.State
	allianceDoc := state.Alliance
	memberDoc := state.MemberMap[ask.GetPlayerId()]
	if memberDoc == nil {
		return &rpcpb.AllianceActorDonateTechAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	techCfg := config.Tables().TbSlgTechConfig.Get(ask.GetTechId())
	if techCfg == nil || techCfg.Category != define.TechCategoryAlliance {
		return &rpcpb.AllianceActorDonateTechAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_CONFIG_NOT_FOUND)}, nil
	}
	curLv := allianceDoc.TechLevels[ask.GetTechId()]
	if curLv >= techCfg.MaxLevel {
		return &rpcpb.AllianceActorDonateTechAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TECH_MAX_LEVEL)}, nil
	}

	// 2. 累加科技经验与个人捐献贡献，达标则升级科技并持久化
	expGain := int64(ask.GetExpGain())
	if expGain <= 0 {
		expGain = 100
	}
	allianceDoc.TechExp[ask.GetTechId()] += expGain
	memberDoc.DonatePoints += expGain
	if mongo.Db.DbAllianceMember != nil {
		_ = mongo.Db.DbAllianceMember.Replace(memberDoc.PlayerID, memberDoc)
	}
	needExp := int64((curLv + 1) * 500)
	leveledUp := false
	if allianceDoc.TechExp[ask.GetTechId()] >= needExp {
		allianceDoc.TechExp[ask.GetTechId()] -= needExp
		allianceDoc.TechLevels[ask.GetTechId()] = curLv + 1
		leveledUp = true
		allianceManager.appendLog(state, fmt.Sprintf("联盟科技【%s】升至 Lv.%d！", techCfg.Name, curLv+1))
	}
	allianceManager.saveAllianceDoc(allianceDoc)

	// 3. 科技升级时推送全部在线成员当前所在游戏服（含 1001 KvK）即时重算属性
	techSnap := allianceManager.allianceProtoManager.CloneTechLevels(allianceDoc.TechLevels)
	if leveledUp {
		pushRaw, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
			EventType: define.AllianceEventTechUpgraded,
			Notice:    fmt.Sprintf("联盟科技【%s】升至 Lv.%d", techCfg.Name, curLv+1),
			Alliance:  allianceManager.buildDetailProto(state),
		})
		for _, memberItem := range state.MemberMap {
			if state.MemberOnlineMap[memberItem.PlayerID] {
				allianceManager.notifyGame(memberItem.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
					PlayerId:        memberItem.PlayerID,
					EventType:       define.AllianceEventTechUpgraded,
					AllianceId:      allianceDoc.AllianceID,
					AllianceTag:     allianceDoc.Tag,
					TechLevels:      techSnap,
					Notice:          fmt.Sprintf("联盟科技【%s】升至 Lv.%d", techCfg.Name, curLv+1),
					AlliancePushRaw: pushRaw,
				})
			}
		}
	}

	techExpSnap := make(map[int32]int64, len(allianceDoc.TechExp))
	for techID, expVal := range allianceDoc.TechExp {
		techExpSnap[techID] = expVal
	}
	return &rpcpb.AllianceActorDonateTechAnswer{
		Ok:         true,
		TechLevels: techSnap,
		TechExp:    techExpSnap,
		LeveledUp:  leveledUp,
	}, nil
}

/*
功能: HandleReserveAllianceTerritory 校验并增减联盟领地旗帜与要塞配额
*/
func (allianceManager *AllianceManager) HandleReserveAllianceTerritory(
	allianceActor *allianceactor.AllianceActor,
	ask *rpcpb.AllianceActorReserveTerritoryAsk,
) (*rpcpb.AllianceActorReserveTerritoryAnswer, error) {
	// 1. 懒加载联盟数据并校验成员身份
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorReserveTerritoryAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	state := allianceActor.State
	allianceDoc := state.Alliance
	if state.MemberMap[ask.GetPlayerId()] == nil {
		return &rpcpb.AllianceActorReserveTerritoryAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 校验领地旗帜上限并更新落盘配额
	limit := allianceManager.territoryLimit(allianceDoc)
	nextCount := allianceDoc.TerritoryCount + ask.GetDelta()
	if ask.GetDelta() > 0 && nextCount > limit {
		return &rpcpb.AllianceActorReserveTerritoryAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_FLAG_LIMIT_REACHED)}, nil
	}
	if nextCount < 0 {
		nextCount = 0
	}
	allianceDoc.TerritoryCount = nextCount
	allianceManager.saveAllianceDoc(allianceDoc)
	return &rpcpb.AllianceActorReserveTerritoryAnswer{
		Ok:             true,
		TerritoryCount: allianceDoc.TerritoryCount,
		TerritoryLimit: limit,
	}, nil
}

/*
功能: HandleSyncAllianceMemberState 同步成员当前所在游戏服、在线状态、战力与昵称
*/
func (allianceManager *AllianceManager) HandleSyncAllianceMemberState(
	allianceActor *allianceactor.AllianceActor,
	ask *rpcpb.AllianceActorUpdateMemberAsk,
) (*rpcpb.AllianceActorUpdateMemberAnswer, error) {
	// 1. 懒加载联盟数据并校验成员记录存在
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorUpdateMemberAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	state := allianceActor.State
	memberDoc := state.MemberMap[ask.GetPlayerId()]
	if memberDoc == nil {
		return &rpcpb.AllianceActorUpdateMemberAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 更新在线标记以及所在服、战力和昵称变更
	state.MemberOnlineMap[ask.GetPlayerId()] = ask.GetOnline()
	changed := false
	if ask.GetCurrentServerId() > 0 && memberDoc.CurrentServerID != ask.GetCurrentServerId() {
		memberDoc.CurrentServerID = ask.GetCurrentServerId()
		changed = true
	}
	if ask.GetPower() > 0 && memberDoc.Power != ask.GetPower() {
		memberDoc.Power = ask.GetPower()
		changed = true
	}
	if ask.GetNickname() != "" && memberDoc.Nickname != ask.GetNickname() {
		memberDoc.Nickname = ask.GetNickname()
		changed = true
	}

	// 3. 字段有变化时落盘成员文档并同步重算联盟总战力
	if changed {
		if mongo.Db.DbAllianceMember != nil {
			_ = mongo.Db.DbAllianceMember.Replace(memberDoc.PlayerID, memberDoc)
		}
		allianceManager.recalcPowerAndSyncSummary(state)
	}
	return &rpcpb.AllianceActorUpdateMemberAnswer{Ok: true}, nil
}

/*
功能: HandleQueryPlayerAllianceInfo 查询玩家所属联盟简要信息、科技等级与全盟成员分布
*/
func (allianceManager *AllianceManager) HandleQueryPlayerAllianceInfo(
	allianceActor *allianceactor.AllianceActor,
	ask *rpcpb.AllianceActorGetPlayerInfoAsk,
) (*rpcpb.AllianceActorGetPlayerInfoAnswer, error) {
	// 1. 懒加载联盟数据并校验玩家为联盟成员
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorGetPlayerInfoAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	state := allianceActor.State
	allianceDoc := state.Alliance
	memberDoc := state.MemberMap[ask.GetPlayerId()]
	if memberDoc == nil {
		return &rpcpb.AllianceActorGetPlayerInfoAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 收集全盟成员ID与当前所在服分布
	memberIDs := make([]int64, 0, len(state.MemberMap))
	memberServer := make(map[int64]int32, len(state.MemberMap))
	for _, memberItem := range state.MemberMap {
		memberIDs = append(memberIDs, memberItem.PlayerID)
		memberServer[memberItem.PlayerID] = memberItem.CurrentServerID
	}

	// 3. 组装联盟简要信息与科技快照并序列化返回
	resp := &rpcpb.AllianceRpcGetPlayerAllianceAnswer{
		AllianceId:   allianceDoc.AllianceID,
		AllianceName: allianceDoc.Name,
		AllianceTag:  allianceDoc.Tag,
		SectorId:     allianceDoc.SectorID,
		Rank:         memberDoc.Rank,
		TechLevels:   allianceManager.allianceProtoManager.CloneTechLevels(allianceDoc.TechLevels),
		MemberIds:    memberIDs,
		MemberServer: memberServer,
	}
	raw, _ := proto.Marshal(resp)
	return &rpcpb.AllianceActorGetPlayerInfoAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleShutdownAlliance 停服保存并关闭单个 AllianceActor
*/
func (allianceManager *AllianceManager) HandleShutdownAlliance(allianceActor *allianceactor.AllianceActor) (*rpcpb.AllianceActorShutdownAnswer, error) {
	if allianceActor.State != nil && allianceActor.State.Alliance != nil {
		allianceManager.saveAllianceDoc(allianceActor.State.Alliance)
	}
	allianceActor.Close()
	return &rpcpb.AllianceActorShutdownAnswer{Ok: true}, nil
}
