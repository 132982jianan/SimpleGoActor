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
type GameNotifier func(targetServerID int32, gameAllianceNotifyAsk *rpcpb.GameAllianceNotifyAsk)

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
func (allianceManager *AllianceManager) SetNotifier(notifier GameNotifier) {
	allianceManager.notifier = notifier
}

/*
功能: notifyGame 向目标玩家当前所在游戏服异步推送联盟主动通知
*/
func (allianceManager *AllianceManager) notifyGame(targetServerID int32, gameAllianceNotifyAsk *rpcpb.GameAllianceNotifyAsk) {
	if targetServerID <= 0 || gameAllianceNotifyAsk == nil {
		return
	}
	if allianceManager.notifier != nil {
		allianceManager.notifier(targetServerID, gameAllianceNotifyAsk)
		return
	}
	rpc.PostGame(targetServerID, rpcpb.GameRpcServiceClient.AllianceNotify, gameAllianceNotifyAsk)
}

/*
功能: ensureAllianceLoaded 懒加载单个联盟文档及其成员、申请、帮助和日志集合
*/
func (allianceManager *AllianceManager) ensureAllianceLoaded(allianceActor *allianceactor.AllianceActor) bool {
	// 1. 校验是否已加载并初始化内存状态容器
	allianceActorState := allianceActor.State
	if allianceActorState.Loaded {
		return allianceActorState.Alliance != nil
	}
	allianceActorState.Loaded = true
	allianceActorState.MemberMap = make(map[int64]*db.DbAllianceMember)
	allianceActorState.MemberOnlineMap = make(map[int64]bool)
	allianceActorState.ApplyMap = make(map[int64]*db.DbAllianceApply)
	allianceActorState.HelpMap = make(map[string]*db.DbAllianceHelp)

	// 2. 加载联盟主文档并补齐科技映射表
	allianceID := allianceActor.ID.AllianceID
	if mongo.Db.DbAlliance == nil {
		return false
	}
	allianceDoc, err := mongo.Db.DbAlliance.FindOne(allianceID)
	if err != nil || allianceDoc == nil {
		return false
	}
	if allianceDoc.TechLevels == nil {
		allianceDoc.TechLevels = make(map[int32]int32)
	}
	if allianceDoc.TechExp == nil {
		allianceDoc.TechExp = make(map[int32]int64)
	}
	allianceActorState.Alliance = allianceDoc

	// 3. 分表加载联盟成员、入盟申请、联盟帮助与动态日志集合
	if mongo.Db.DbAllianceMember != nil {
		dbAllianceMember := mongo.Schema[db.DbAllianceMember]()
		members, _ := mongo.Db.DbAllianceMember.FindMany(
			mongo.Eq(dbAllianceMember, &dbAllianceMember.AllianceID, allianceID),
			mongo.NoSort[db.DbAllianceMember](),
			500,
		)
		for _, memberDoc := range members {
			allianceActorState.MemberMap[memberDoc.PlayerID] = memberDoc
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
			allianceActorState.ApplyMap[applyDoc.PlayerID] = applyDoc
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
			allianceActorState.HelpMap[helpDoc.HelpID] = helpDoc
		}
	}
	if mongo.Db.DbAllianceLog != nil {
		dbAllianceLog := mongo.Schema[db.DbAllianceLog]()
		logs, _ := mongo.Db.DbAllianceLog.FindMany(
			mongo.Eq(dbAllianceLog, &dbAllianceLog.AllianceID, allianceID),
			mongo.SortBy(mongo.Desc(dbAllianceLog, &dbAllianceLog.CreatedAt)),
			50,
		)
		allianceActorState.Logs = logs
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
func (allianceManager *AllianceManager) appendLog(allianceActorState *allianceactor.AllianceActorState, content string) {
	// 1. 构造新日志记录并头插至内存列表（保留最近 50 条）
	if allianceActorState.Alliance == nil {
		return
	}
	nowMillis := clock.NowMillis()
	allianceLogDoc := &db.DbAllianceLog{
		ID:         fmt.Sprintf("%d:%d:%d", allianceActorState.Alliance.AllianceID, nowMillis, len(allianceActorState.Logs)),
		AllianceID: allianceActorState.Alliance.AllianceID,
		Content:    content,
		CreatedAt:  nowMillis,
	}
	allianceActorState.Logs = append([]*db.DbAllianceLog{allianceLogDoc}, allianceActorState.Logs...)
	if len(allianceActorState.Logs) > 50 {
		allianceActorState.Logs = allianceActorState.Logs[:50]
	}

	// 2. 持久化写入联盟日志集合
	if mongo.Db.DbAllianceLog != nil {
		_, _ = mongo.Db.DbAllianceLog.Insert(allianceLogDoc)
	}
}

/*
功能: recalcPowerAndPostAllianceMgrActorSyncSummary 重算联盟总战力并异步向分服 AllianceMgrActor 投递更新摘要索引
*/
func (allianceManager *AllianceManager) recalcPowerAndPostAllianceMgrActorSyncSummary(allianceActorState *allianceactor.AllianceActorState) {
	// 1. 汇总全盟成员战力并更新保存联盟主文档
	if allianceActorState.Alliance == nil {
		return
	}
	var totalPower int64
	for _, memberDoc := range allianceActorState.MemberMap {
		totalPower += memberDoc.Power
	}
	allianceActorState.Alliance.Power = totalPower
	allianceManager.saveAllianceDoc(allianceActorState.Alliance)

	// 2. 异步推送最新联盟摘要至所属分服 AllianceMgrActor
	_ = actor.PostProto(
		mgractor.AllianceMgrActorID{SectorID: allianceActorState.Alliance.SectorID},
		&rpcpb.AllianceMgrUpdateSummaryAsk{
			AllianceId:  allianceActorState.Alliance.AllianceID,
			SectorId:    allianceActorState.Alliance.SectorID,
			Name:        allianceActorState.Alliance.Name,
			Tag:         allianceActorState.Alliance.Tag,
			Notice:      allianceActorState.Alliance.Notice,
			LeaderId:    allianceActorState.Alliance.LeaderID,
			LeaderName:  allianceActorState.Alliance.LeaderName,
			MemberCount: int32(len(allianceActorState.MemberMap)),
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
func (allianceManager *AllianceManager) buildDetailProto(allianceActorState *allianceactor.AllianceActorState) *clientpb.AllianceDetail {
	return allianceManager.allianceProtoManager.BuildDetailProto(allianceActorState, int32(allianceManager.maxAllianceMembers()), allianceManager.territoryLimit(allianceActorState.Alliance))
}

/*
功能: HandleInitNewAlliance 初始化新建联盟内存状态、持久化盟主与联盟文档并返回详情快照
*/
func (allianceManager *AllianceManager) HandleInitNewAlliance(
	allianceActor *allianceactor.AllianceActor,
	allianceActorInitNewAsk *rpcpb.AllianceActorInitNewAsk,
) (*rpcpb.AllianceActorInitNewAnswer, error) {
	// 1. 初始化单联盟 Actor 内存集合与默认联盟公告
	allianceActorState := allianceActor.State
	nowMillis := clock.NowMillis()
	notice := strings.TrimSpace(allianceActorInitNewAsk.GetNotice())
	if notice == "" {
		notice = "欢迎加入联盟，齐心征战王国！"
	}
	allianceActorState.Loaded = true
	allianceActorState.MemberMap = make(map[int64]*db.DbAllianceMember)
	allianceActorState.MemberOnlineMap = make(map[int64]bool)
	allianceActorState.ApplyMap = make(map[int64]*db.DbAllianceApply)
	allianceActorState.HelpMap = make(map[string]*db.DbAllianceHelp)
	allianceActorState.Alliance = &db.DbAlliance{
		AllianceID: allianceActorInitNewAsk.GetAllianceId(),
		SectorID:   allianceActorInitNewAsk.GetSectorId(),
		Name:       allianceActorInitNewAsk.GetName(),
		Tag:        allianceActorInitNewAsk.GetTag(),
		LeaderID:   allianceActorInitNewAsk.GetPlayerId(),
		LeaderName: allianceActorInitNewAsk.GetNickname(),
		Notice:     notice,
		Level:      1,
		Power:      allianceActorInitNewAsk.GetPower(),
		TechLevels: map[int32]int32{301: 0, 302: 0, 303: 0},
		TechExp:    map[int32]int64{301: 0, 302: 0, 303: 0},
		CreatedAt:  nowMillis,
		UpdatedAt:  nowMillis,
	}

	// 2. 创建 R5 盟主成员记录并落盘联盟主文档与建盟日志
	leaderMemberDoc := &db.DbAllianceMember{
		PlayerID:        allianceActorInitNewAsk.GetPlayerId(),
		AllianceID:      allianceActorInitNewAsk.GetAllianceId(),
		SectorID:        allianceActorInitNewAsk.GetSectorId(),
		Nickname:        allianceActorInitNewAsk.GetNickname(),
		Rank:            5,
		Power:           allianceActorInitNewAsk.GetPower(),
		CurrentServerID: allianceActorInitNewAsk.GetCurrentServerId(),
		JoinedAt:        nowMillis,
	}
	allianceActorState.MemberMap[allianceActorInitNewAsk.GetPlayerId()] = leaderMemberDoc
	allianceActorState.MemberOnlineMap[allianceActorInitNewAsk.GetPlayerId()] = true
	allianceManager.saveAllianceDoc(allianceActorState.Alliance)
	if mongo.Db.DbAllianceMember != nil {
		_ = mongo.Db.DbAllianceMember.Replace(leaderMemberDoc.PlayerID, leaderMemberDoc)
	}
	allianceManager.appendLog(allianceActorState, fmt.Sprintf("%s 创建了联盟 [%s]%s", allianceActorInitNewAsk.GetNickname(), allianceActorInitNewAsk.GetTag(), allianceActorInitNewAsk.GetName()))

	// 3. 序列化联盟完整详情并返回
	detailBytes, _ := proto.Marshal(allianceManager.buildDetailProto(allianceActorState))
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
	allianceActorApplyAsk *rpcpb.AllianceActorApplyAsk,
) (*rpcpb.AllianceActorApplyAnswer, error) {
	// 1. 懒加载联盟数据并校验同区服、未入盟与人数上限
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorApplyAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	allianceActorState := allianceActor.State
	allianceDoc := allianceActorState.Alliance
	if allianceActorApplyAsk.GetSectorId() != allianceDoc.SectorID {
		return &rpcpb.AllianceActorApplyAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_CROSS_SECTOR_FORBIDDEN)}, nil
	}
	if _, exists := allianceActorState.MemberMap[allianceActorApplyAsk.GetPlayerId()]; exists {
		return &rpcpb.AllianceActorApplyAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_ALREADY_IN)}, nil
	}
	if len(allianceActorState.MemberMap) >= allianceManager.maxAllianceMembers() {
		return &rpcpb.AllianceActorApplyAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_FULL)}, nil
	}

	// 2. 写入入盟申请缓存并持久化
	applyDoc := &db.DbAllianceApply{
		ID:         fmt.Sprintf("%d:%d", allianceDoc.AllianceID, allianceActorApplyAsk.GetPlayerId()),
		AllianceID: allianceDoc.AllianceID,
		PlayerID:   allianceActorApplyAsk.GetPlayerId(),
		Nickname:   allianceActorApplyAsk.GetNickname(),
		Power:      allianceActorApplyAsk.GetPower(),
		Message:    strings.TrimSpace(allianceActorApplyAsk.GetMessage()),
		AppliedAt:  clock.NowMillis(),
	}
	allianceActorState.ApplyMap[allianceActorApplyAsk.GetPlayerId()] = applyDoc
	if mongo.Db.DbAllianceApply != nil {
		_ = mongo.Db.DbAllianceApply.Replace(applyDoc.ID, applyDoc)
	}

	// 3. 主动通知所有在线的 R4/R5 审批官所在游戏服
	detailBytes, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
		EventType: define.AllianceEventNewApply,
		Notice:    fmt.Sprintf("%s 申请加入联盟", allianceActorApplyAsk.GetNickname()),
		Alliance:  allianceManager.buildDetailProto(allianceActorState),
	})
	for _, memberDoc := range allianceActorState.MemberMap {
		if memberDoc.Rank >= define.AllianceRankOfficer && allianceActorState.MemberOnlineMap[memberDoc.PlayerID] {
			allianceManager.notifyGame(memberDoc.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
				PlayerId:        memberDoc.PlayerID,
				EventType:       define.AllianceEventNewApply,
				AllianceId:      allianceDoc.AllianceID,
				AllianceTag:     allianceDoc.Tag,
				Notice:          fmt.Sprintf("%s 申请加入联盟", allianceActorApplyAsk.GetNickname()),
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
	allianceActorApproveAsk *rpcpb.AllianceActorApproveAsk,
) (*rpcpb.AllianceActorApproveAnswer, error) {
	// 1. 懒加载联盟数据并校验审批官权限与申请记录存在性
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorApproveAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	allianceActorState := allianceActor.State
	allianceDoc := allianceActorState.Alliance
	operatorMemberDoc := allianceActorState.MemberMap[allianceActorApproveAsk.GetOperatorId()]
	if operatorMemberDoc == nil || operatorMemberDoc.Rank < 4 {
		return &rpcpb.AllianceActorApproveAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NO_PERMISSION)}, nil
	}
	applyDoc, exists := allianceActorState.ApplyMap[allianceActorApproveAsk.GetApplicantId()]
	if !exists {
		return &rpcpb.AllianceActorApproveAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_APPLY_NOT_FOUND)}, nil
	}
	delete(allianceActorState.ApplyMap, allianceActorApproveAsk.GetApplicantId())
	if mongo.Db.DbAllianceApply != nil {
		_, _ = mongo.Db.DbAllianceApply.DeleteOne(applyDoc.ID)
	}

	// 2. 若拒绝申请则直接返回最新详情
	if !allianceActorApproveAsk.GetApprove() {
		detailBytes, _ := proto.Marshal(allianceManager.buildDetailProto(allianceActorState))
		return &rpcpb.AllianceActorApproveAnswer{Ok: true, PayloadRaw: detailBytes}, nil
	}

	// 3. 批准入盟：校验人数上限并经 AllianceMgrService 原子绑定玩家归属防并发双盟
	if len(allianceActorState.MemberMap) >= allianceManager.maxAllianceMembers() {
		return &rpcpb.AllianceActorApproveAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_FULL)}, nil
	}
	allianceMgrBindPlayerAnswer, bindError := actor.CallProto[*rpcpb.AllianceMgrBindPlayerAnswer](
		mgractor.AllianceMgrActorID{SectorID: allianceDoc.SectorID},
		&rpcpb.AllianceMgrBindPlayerAsk{PlayerId: allianceActorApproveAsk.GetApplicantId(), AllianceId: allianceDoc.AllianceID},
	)
	if bindError != nil || allianceMgrBindPlayerAnswer == nil || !allianceMgrBindPlayerAnswer.GetOk() {
		errorCode := int32(clientpb.ErrorCode_ALLIANCE_ALREADY_IN)
		if allianceMgrBindPlayerAnswer != nil && allianceMgrBindPlayerAnswer.GetErrorCode() > 0 {
			errorCode = allianceMgrBindPlayerAnswer.GetErrorCode()
		}
		return &rpcpb.AllianceActorApproveAnswer{Ok: false, ErrorCode: errorCode}, nil
	}

	// 4. 创建成员文档落库、重算总战力并推送新成员游戏服刷新联盟归属与科技加成
	newMemberDoc := &db.DbAllianceMember{
		PlayerID:        applyDoc.PlayerID,
		AllianceID:      allianceDoc.AllianceID,
		SectorID:        allianceDoc.SectorID,
		Nickname:        applyDoc.Nickname,
		Rank:            1,
		Power:           applyDoc.Power,
		CurrentServerID: allianceDoc.SectorID,
		JoinedAt:        clock.NowMillis(),
	}
	allianceActorState.MemberMap[newMemberDoc.PlayerID] = newMemberDoc
	allianceActorState.MemberOnlineMap[newMemberDoc.PlayerID] = true
	if mongo.Db.DbAllianceMember != nil {
		_ = mongo.Db.DbAllianceMember.Replace(newMemberDoc.PlayerID, newMemberDoc)
	}
	allianceManager.appendLog(allianceActorState, fmt.Sprintf("%s 批准了 %s 加入联盟", operatorMemberDoc.Nickname, newMemberDoc.Nickname))
	allianceManager.recalcPowerAndPostAllianceMgrActorSyncSummary(allianceActorState)

	allianceDetail := allianceManager.buildDetailProto(allianceActorState)
	allianceUpdatePushBytes, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
		EventType: define.AllianceEventJoinApproved,
		Notice:    fmt.Sprintf("你已加入联盟 [%s]%s", allianceDoc.Tag, allianceDoc.Name),
		Alliance:  allianceDetail,
	})
	allianceManager.notifyGame(newMemberDoc.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
		PlayerId:        newMemberDoc.PlayerID,
		EventType:       define.AllianceEventJoinApproved,
		AllianceId:      allianceDoc.AllianceID,
		AllianceTag:     allianceDoc.Tag,
		TechLevels:      allianceManager.allianceProtoManager.CloneTechLevels(allianceDoc.TechLevels),
		Notice:          fmt.Sprintf("你已加入联盟 [%s]%s", allianceDoc.Tag, allianceDoc.Name),
		AlliancePushRaw: allianceUpdatePushBytes,
	})
	detailBytes, _ := proto.Marshal(allianceDetail)
	return &rpcpb.AllianceActorApproveAnswer{Ok: true, PayloadRaw: detailBytes}, nil
}

/*
功能: HandleLeaveOrKickMember 处理主动退盟或高职级踢出成员（最后一名成员退出时自动解散联盟）
*/
func (allianceManager *AllianceManager) HandleLeaveOrKickMember(
	allianceActor *allianceactor.AllianceActor,
	allianceActorLeaveOrKickAsk *rpcpb.AllianceActorLeaveOrKickAsk,
) (*rpcpb.AllianceActorLeaveOrKickAnswer, error) {
	// 1. 懒加载联盟数据并校验操作者与目标成员身份及职级权限
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorLeaveOrKickAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	allianceActorState := allianceActor.State
	allianceDoc := allianceActorState.Alliance
	operatorMemberDoc := allianceActorState.MemberMap[allianceActorLeaveOrKickAsk.GetOperatorId()]
	if operatorMemberDoc == nil {
		return &rpcpb.AllianceActorLeaveOrKickAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	targetID := allianceActorLeaveOrKickAsk.GetTargetId()
	if targetID <= 0 {
		targetID = allianceActorLeaveOrKickAsk.GetOperatorId()
	}
	targetMemberDoc := allianceActorState.MemberMap[targetID]
	if targetMemberDoc == nil {
		return &rpcpb.AllianceActorLeaveOrKickAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	isSelf := targetID == allianceActorLeaveOrKickAsk.GetOperatorId()
	if !isSelf {
		if operatorMemberDoc.Rank < define.AllianceRankOfficer || operatorMemberDoc.Rank <= targetMemberDoc.Rank {
			return &rpcpb.AllianceActorLeaveOrKickAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NO_PERMISSION)}, nil
		}
	} else if targetMemberDoc.Rank == define.AllianceRankLeader && len(allianceActorState.MemberMap) > 1 {
		return &rpcpb.AllianceActorLeaveOrKickAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_LEADER_CANNOT_LEAVE)}, nil
	}

	// 2. 移除成员、清理其未完成求助并异步解绑区服归属索引
	delete(allianceActorState.MemberMap, targetID)
	delete(allianceActorState.MemberOnlineMap, targetID)
	for helpID, helpDoc := range allianceActorState.HelpMap {
		if helpDoc.PlayerID == targetID {
			delete(allianceActorState.HelpMap, helpID)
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
		allianceManager.appendLog(allianceActorState, fmt.Sprintf("%s 将 %s 移出了联盟", operatorMemberDoc.Nickname, targetMemberDoc.Nickname))
		allianceUpdatePushBytes, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
			EventType: define.AllianceEventKicked,
			Notice:    fmt.Sprintf("你已被移出联盟 [%s]%s", allianceDoc.Tag, allianceDoc.Name),
		})
		allianceManager.notifyGame(targetMemberDoc.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
			PlayerId:        targetID,
			EventType:       define.AllianceEventKicked,
			AllianceId:      0,
			AllianceTag:     "",
			TechLevels:      map[int32]int32{},
			Notice:          fmt.Sprintf("你已被移出联盟 [%s]%s", allianceDoc.Tag, allianceDoc.Name),
			AlliancePushRaw: allianceUpdatePushBytes,
		})
	} else {
		allianceManager.appendLog(allianceActorState, fmt.Sprintf("%s 退出了联盟", targetMemberDoc.Nickname))
	}

	// 4. 若联盟已空则删除联盟文档、释放名称并关闭 Actor，否则重算总战力并刷新摘要
	if len(allianceActorState.MemberMap) == 0 {
		if mongo.Db.DbAlliance != nil {
			_, _ = mongo.Db.DbAlliance.DeleteOne(allianceDoc.AllianceID)
		}
		_ = actor.PostProto(
			mgractor.AllianceMgrActorID{SectorID: allianceDoc.SectorID},
			&rpcpb.AllianceMgrDeleteAllianceAsk{AllianceId: allianceDoc.AllianceID},
		)
		allianceActor.Close()
	} else {
		allianceManager.recalcPowerAndPostAllianceMgrActorSyncSummary(allianceActorState)
	}
	return &rpcpb.AllianceActorLeaveOrKickAnswer{Ok: true}, nil
}

/*
功能: HandleChangeMemberRank 调整联盟成员职级（含 R5 盟主禅让）与官职并推送通知
*/
func (allianceManager *AllianceManager) HandleChangeMemberRank(
	allianceActor *allianceactor.AllianceActor,
	allianceActorSetRankAsk *rpcpb.AllianceActorSetRankAsk,
) (*rpcpb.AllianceActorSetRankAnswer, error) {
	// 1. 懒加载联盟数据并校验盟主权限与职级参数合法性
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorSetRankAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	allianceActorState := allianceActor.State
	allianceDoc := allianceActorState.Alliance
	operatorMemberDoc := allianceActorState.MemberMap[allianceActorSetRankAsk.GetOperatorId()]
	targetMemberDoc := allianceActorState.MemberMap[allianceActorSetRankAsk.GetTargetId()]
	if operatorMemberDoc == nil || targetMemberDoc == nil {
		return &rpcpb.AllianceActorSetRankAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	if operatorMemberDoc.Rank < define.AllianceRankLeader || allianceActorSetRankAsk.GetRank() < define.AllianceRankMin || allianceActorSetRankAsk.GetRank() > define.AllianceRankLeader || allianceActorSetRankAsk.GetOperatorId() == allianceActorSetRankAsk.GetTargetId() {
		return &rpcpb.AllianceActorSetRankAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NO_PERMISSION)}, nil
	}

	// 2. 更新成员职级与官职（任命 R5 时同步完成盟主禅让）并持久化
	if allianceActorSetRankAsk.GetRank() == define.AllianceRankLeader {
		operatorMemberDoc.Rank = define.AllianceRankOfficer
		targetMemberDoc.Rank = define.AllianceRankLeader
		allianceDoc.LeaderID = targetMemberDoc.PlayerID
		allianceDoc.LeaderName = targetMemberDoc.Nickname
		if mongo.Db.DbAllianceMember != nil {
			_ = mongo.Db.DbAllianceMember.Replace(operatorMemberDoc.PlayerID, operatorMemberDoc)
		}
	} else {
		targetMemberDoc.Rank = allianceActorSetRankAsk.GetRank()
	}
	targetMemberDoc.OfficialType = allianceActorSetRankAsk.GetOfficialType()
	if mongo.Db.DbAllianceMember != nil {
		_ = mongo.Db.DbAllianceMember.Replace(targetMemberDoc.PlayerID, targetMemberDoc)
	}
	allianceManager.appendLog(allianceActorState, fmt.Sprintf("%s 将 %s 任命为 R%d", operatorMemberDoc.Nickname, targetMemberDoc.Nickname, targetMemberDoc.Rank))
	allianceManager.recalcPowerAndPostAllianceMgrActorSyncSummary(allianceActorState)

	// 3. 推送目标成员所在游戏服更新职级并返回最新联盟详情
	allianceDetail := allianceManager.buildDetailProto(allianceActorState)
	allianceUpdatePushBytes, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
		EventType: define.AllianceEventRankChanged,
		Notice:    fmt.Sprintf("你的联盟职级已调整为 R%d", targetMemberDoc.Rank),
		Alliance:  allianceDetail,
	})
	allianceManager.notifyGame(targetMemberDoc.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
		PlayerId:        targetMemberDoc.PlayerID,
		EventType:       define.AllianceEventRankChanged,
		AllianceId:      allianceDoc.AllianceID,
		AllianceTag:     allianceDoc.Tag,
		Notice:          fmt.Sprintf("你的联盟职级已调整为 R%d", targetMemberDoc.Rank),
		AlliancePushRaw: allianceUpdatePushBytes,
	})
	detailBytes, _ := proto.Marshal(allianceDetail)
	return &rpcpb.AllianceActorSetRankAnswer{Ok: true, PayloadRaw: detailBytes}, nil
}

/*
功能: HandleQueryAllianceHelpList 查询当前玩家可协助的盟友待帮助队列列表
*/
func (allianceManager *AllianceManager) HandleQueryAllianceHelpList(
	allianceActor *allianceactor.AllianceActor,
	allianceActorListHelpAsk *rpcpb.AllianceActorListHelpAsk,
) (*rpcpb.AllianceActorListHelpAnswer, error) {
	// 1. 懒加载联盟数据并过滤出当前玩家可协助的盟友队列
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorListHelpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	allianceActorState := allianceActor.State
	helpItems := make([]*clientpb.AllianceHelpItem, 0, len(allianceActorState.HelpMap))
	for _, helpDoc := range allianceActorState.HelpMap {
		if helpDoc.PlayerID == allianceActorListHelpAsk.GetPlayerId() || helpDoc.HelpCount >= helpDoc.MaxHelpCount {
			continue
		}
		alreadyHelped := false
		for _, helperID := range helpDoc.HelperIDs {
			if helperID == allianceActorListHelpAsk.GetPlayerId() {
				alreadyHelped = true
				break
			}
		}
		if alreadyHelped {
			continue
		}
		helpItems = append(helpItems, &clientpb.AllianceHelpItem{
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
	allianceHelpListRespBytes, _ := proto.Marshal(&clientpb.AllianceHelpListResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Items: helpItems,
	})
	return &rpcpb.AllianceActorListHelpAnswer{Ok: true, PayloadRaw: allianceHelpListRespBytes}, nil
}

/*
功能: HandleSubmitAllianceHelp 发布玩家内城队列联盟求助
*/
func (allianceManager *AllianceManager) HandleSubmitAllianceHelp(
	allianceActor *allianceactor.AllianceActor,
	allianceActorRequestHelpAsk *rpcpb.AllianceActorRequestHelpAsk,
) (*rpcpb.AllianceActorRequestHelpAnswer, error) {
	// 1. 懒加载联盟数据并校验成员身份及队列未重复求助
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorRequestHelpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	allianceActorState := allianceActor.State
	allianceDoc := allianceActorState.Alliance
	if _, exists := allianceActorState.MemberMap[allianceActorRequestHelpAsk.GetPlayerId()]; !exists {
		return &rpcpb.AllianceActorRequestHelpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	helpID := fmt.Sprintf("%d:%s", allianceActorRequestHelpAsk.GetPlayerId(), allianceActorRequestHelpAsk.GetQueueId())
	if _, exists := allianceActorState.HelpMap[helpID]; exists {
		return &rpcpb.AllianceActorRequestHelpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_HELP_ALREADY_SENT)}, nil
	}

	// 2. 写入求助记录并落盘
	maxHelpCount := allianceActorRequestHelpAsk.GetMaxHelpCount()
	if maxHelpCount <= 0 {
		maxHelpCount = 10
	}
	helpDoc := &db.DbAllianceHelp{
		HelpID:          helpID,
		AllianceID:      allianceDoc.AllianceID,
		PlayerID:        allianceActorRequestHelpAsk.GetPlayerId(),
		Nickname:        allianceActorRequestHelpAsk.GetNickname(),
		CurrentServerID: allianceActorRequestHelpAsk.GetCurrentServerId(),
		QueueID:         allianceActorRequestHelpAsk.GetQueueId(),
		QueueType:       allianceActorRequestHelpAsk.GetQueueType(),
		HelpCount:       0,
		MaxHelpCount:    maxHelpCount,
		CreatedAt:       clock.NowMillis(),
	}
	allianceActorState.HelpMap[helpID] = helpDoc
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
	allianceActorClickHelpAllAsk *rpcpb.AllianceActorClickHelpAllAsk,
) (*rpcpb.AllianceActorClickHelpAllAnswer, error) {
	// 1. 懒加载联盟数据并校验施助者成员身份
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorClickHelpAllAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	allianceActorState := allianceActor.State
	allianceDoc := allianceActorState.Alliance
	if _, exists := allianceActorState.MemberMap[allianceActorClickHelpAllAsk.GetHelperId()]; !exists {
		return &rpcpb.AllianceActorClickHelpAllAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 遍历所有可帮助队列，累加帮助次数并向受助人当前游戏服推送加速通知
	var helpedCount int32
	for helpID, helpDoc := range allianceActorState.HelpMap {
		if helpDoc.PlayerID == allianceActorClickHelpAllAsk.GetHelperId() || helpDoc.HelpCount >= helpDoc.MaxHelpCount {
			continue
		}
		alreadyHelped := false
		for _, helperID := range helpDoc.HelperIDs {
			if helperID == allianceActorClickHelpAllAsk.GetHelperId() {
				alreadyHelped = true
				break
			}
		}
		if alreadyHelped {
			continue
		}
		helpDoc.HelperIDs = append(helpDoc.HelperIDs, allianceActorClickHelpAllAsk.GetHelperId())
		helpDoc.HelpCount++
		helpedCount++

		targetServerID := helpDoc.CurrentServerID
		if memberDoc, ok := allianceActorState.MemberMap[helpDoc.PlayerID]; ok && memberDoc.CurrentServerID > 0 {
			targetServerID = memberDoc.CurrentServerID
		}
		allianceManager.notifyGame(targetServerID, &rpcpb.GameAllianceNotifyAsk{
			PlayerId:    helpDoc.PlayerID,
			EventType:   define.AllianceEventHelpClicked,
			AllianceId:  allianceDoc.AllianceID,
			AllianceTag: allianceDoc.Tag,
			QueueId:     helpDoc.QueueID,
			HelpCount:   helpDoc.HelpCount,
			Notice:      fmt.Sprintf("盟友 %s 帮助你加速了队列", allianceActorClickHelpAllAsk.GetHelperName()),
		})

		if helpDoc.HelpCount >= helpDoc.MaxHelpCount {
			delete(allianceActorState.HelpMap, helpID)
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
	allianceActorDonateTechAsk *rpcpb.AllianceActorDonateTechAsk,
) (*rpcpb.AllianceActorDonateTechAnswer, error) {
	// 1. 懒加载联盟数据并校验成员身份、联盟科技配置与满级上限
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorDonateTechAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	allianceActorState := allianceActor.State
	allianceDoc := allianceActorState.Alliance
	memberDoc := allianceActorState.MemberMap[allianceActorDonateTechAsk.GetPlayerId()]
	if memberDoc == nil {
		return &rpcpb.AllianceActorDonateTechAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}
	slgTechConfig := config.Tables().TbSlgTechConfig.Get(allianceActorDonateTechAsk.GetTechId())
	if slgTechConfig == nil || slgTechConfig.Category != define.TechCategoryAlliance {
		return &rpcpb.AllianceActorDonateTechAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_CONFIG_NOT_FOUND)}, nil
	}
	currentLevel := allianceDoc.TechLevels[allianceActorDonateTechAsk.GetTechId()]
	if currentLevel >= slgTechConfig.MaxLevel {
		return &rpcpb.AllianceActorDonateTechAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TECH_MAX_LEVEL)}, nil
	}

	// 2. 累加科技经验与个人捐献贡献，达标则升级科技并持久化
	expGain := int64(allianceActorDonateTechAsk.GetExpGain())
	if expGain <= 0 {
		expGain = 100
	}
	allianceDoc.TechExp[allianceActorDonateTechAsk.GetTechId()] += expGain
	memberDoc.DonatePoints += expGain
	if mongo.Db.DbAllianceMember != nil {
		_ = mongo.Db.DbAllianceMember.Replace(memberDoc.PlayerID, memberDoc)
	}
	needExp := int64((currentLevel + 1) * 500)
	leveledUp := false
	if allianceDoc.TechExp[allianceActorDonateTechAsk.GetTechId()] >= needExp {
		allianceDoc.TechExp[allianceActorDonateTechAsk.GetTechId()] -= needExp
		allianceDoc.TechLevels[allianceActorDonateTechAsk.GetTechId()] = currentLevel + 1
		leveledUp = true
		allianceManager.appendLog(allianceActorState, fmt.Sprintf("联盟科技【%s】升至 Lv.%d！", slgTechConfig.Name, currentLevel+1))
	}
	allianceManager.saveAllianceDoc(allianceDoc)

	// 3. 科技升级时推送全部在线成员当前所在游戏服（含 1001 KvK）即时重算属性
	techLevelsSnapshot := allianceManager.allianceProtoManager.CloneTechLevels(allianceDoc.TechLevels)
	if leveledUp {
		allianceUpdatePushBytes, _ := proto.Marshal(&clientpb.AllianceUpdatePush{
			EventType: define.AllianceEventTechUpgraded,
			Notice:    fmt.Sprintf("联盟科技【%s】升至 Lv.%d", slgTechConfig.Name, currentLevel+1),
			Alliance:  allianceManager.buildDetailProto(allianceActorState),
		})
		for _, memberItem := range allianceActorState.MemberMap {
			if allianceActorState.MemberOnlineMap[memberItem.PlayerID] {
				allianceManager.notifyGame(memberItem.CurrentServerID, &rpcpb.GameAllianceNotifyAsk{
					PlayerId:        memberItem.PlayerID,
					EventType:       define.AllianceEventTechUpgraded,
					AllianceId:      allianceDoc.AllianceID,
					AllianceTag:     allianceDoc.Tag,
					TechLevels:      techLevelsSnapshot,
					Notice:          fmt.Sprintf("联盟科技【%s】升至 Lv.%d", slgTechConfig.Name, currentLevel+1),
					AlliancePushRaw: allianceUpdatePushBytes,
				})
			}
		}
	}

	techExpSnapshot := make(map[int32]int64, len(allianceDoc.TechExp))
	for techID, techExpValue := range allianceDoc.TechExp {
		techExpSnapshot[techID] = techExpValue
	}
	return &rpcpb.AllianceActorDonateTechAnswer{
		Ok:         true,
		TechLevels: techLevelsSnapshot,
		TechExp:    techExpSnapshot,
		LeveledUp:  leveledUp,
	}, nil
}

/*
功能: HandleReserveAllianceTerritory 校验并增减联盟领地旗帜与要塞配额
*/
func (allianceManager *AllianceManager) HandleReserveAllianceTerritory(
	allianceActor *allianceactor.AllianceActor,
	allianceActorReserveTerritoryAsk *rpcpb.AllianceActorReserveTerritoryAsk,
) (*rpcpb.AllianceActorReserveTerritoryAnswer, error) {
	// 1. 懒加载联盟数据并校验成员身份
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorReserveTerritoryAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	allianceActorState := allianceActor.State
	allianceDoc := allianceActorState.Alliance
	if allianceActorState.MemberMap[allianceActorReserveTerritoryAsk.GetPlayerId()] == nil {
		return &rpcpb.AllianceActorReserveTerritoryAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 校验领地旗帜上限并更新落盘配额
	territoryLimit := allianceManager.territoryLimit(allianceDoc)
	nextCount := allianceDoc.TerritoryCount + allianceActorReserveTerritoryAsk.GetDelta()
	if allianceActorReserveTerritoryAsk.GetDelta() > 0 && nextCount > territoryLimit {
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
		TerritoryLimit: territoryLimit,
	}, nil
}

/*
功能: HandleSyncAllianceMemberState 同步成员当前所在游戏服、在线状态、战力与昵称
*/
func (allianceManager *AllianceManager) HandleSyncAllianceMemberState(
	allianceActor *allianceactor.AllianceActor,
	allianceActorUpdateMemberAsk *rpcpb.AllianceActorUpdateMemberAsk,
) (*rpcpb.AllianceActorUpdateMemberAnswer, error) {
	// 1. 懒加载联盟数据并校验成员记录存在
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorUpdateMemberAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	allianceActorState := allianceActor.State
	memberDoc := allianceActorState.MemberMap[allianceActorUpdateMemberAsk.GetPlayerId()]
	if memberDoc == nil {
		return &rpcpb.AllianceActorUpdateMemberAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 更新在线标记以及所在服、战力和昵称变更
	allianceActorState.MemberOnlineMap[allianceActorUpdateMemberAsk.GetPlayerId()] = allianceActorUpdateMemberAsk.GetOnline()
	changed := false
	if allianceActorUpdateMemberAsk.GetCurrentServerId() > 0 && memberDoc.CurrentServerID != allianceActorUpdateMemberAsk.GetCurrentServerId() {
		memberDoc.CurrentServerID = allianceActorUpdateMemberAsk.GetCurrentServerId()
		changed = true
	}
	if allianceActorUpdateMemberAsk.GetPower() > 0 && memberDoc.Power != allianceActorUpdateMemberAsk.GetPower() {
		memberDoc.Power = allianceActorUpdateMemberAsk.GetPower()
		changed = true
	}
	if allianceActorUpdateMemberAsk.GetNickname() != "" && memberDoc.Nickname != allianceActorUpdateMemberAsk.GetNickname() {
		memberDoc.Nickname = allianceActorUpdateMemberAsk.GetNickname()
		changed = true
	}

	// 3. 字段有变化时落盘成员文档并同步重算联盟总战力
	if changed {
		if mongo.Db.DbAllianceMember != nil {
			_ = mongo.Db.DbAllianceMember.Replace(memberDoc.PlayerID, memberDoc)
		}
		allianceManager.recalcPowerAndPostAllianceMgrActorSyncSummary(allianceActorState)
	}
	return &rpcpb.AllianceActorUpdateMemberAnswer{Ok: true}, nil
}

/*
功能: HandleQueryPlayerAllianceInfo 查询玩家所属联盟简要信息、科技等级与全盟成员分布
*/
func (allianceManager *AllianceManager) HandleQueryPlayerAllianceInfo(
	allianceActor *allianceactor.AllianceActor,
	allianceActorGetPlayerInfoAsk *rpcpb.AllianceActorGetPlayerInfoAsk,
) (*rpcpb.AllianceActorGetPlayerInfoAnswer, error) {
	// 1. 懒加载联盟数据并校验玩家为联盟成员
	if !allianceManager.ensureAllianceLoaded(allianceActor) {
		return &rpcpb.AllianceActorGetPlayerInfoAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_FOUND)}, nil
	}
	allianceActorState := allianceActor.State
	allianceDoc := allianceActorState.Alliance
	memberDoc := allianceActorState.MemberMap[allianceActorGetPlayerInfoAsk.GetPlayerId()]
	if memberDoc == nil {
		return &rpcpb.AllianceActorGetPlayerInfoAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ALLIANCE_NOT_IN)}, nil
	}

	// 2. 收集全盟成员ID与当前所在服分布
	memberIDs := make([]int64, 0, len(allianceActorState.MemberMap))
	memberServer := make(map[int64]int32, len(allianceActorState.MemberMap))
	for _, memberItem := range allianceActorState.MemberMap {
		memberIDs = append(memberIDs, memberItem.PlayerID)
		memberServer[memberItem.PlayerID] = memberItem.CurrentServerID
	}

	// 3. 组装联盟简要信息与科技快照并序列化返回
	allianceRpcGetPlayerAllianceAnswer := &rpcpb.AllianceRpcGetPlayerAllianceAnswer{
		AllianceId:   allianceDoc.AllianceID,
		AllianceName: allianceDoc.Name,
		AllianceTag:  allianceDoc.Tag,
		SectorId:     allianceDoc.SectorID,
		Rank:         memberDoc.Rank,
		TechLevels:   allianceManager.allianceProtoManager.CloneTechLevels(allianceDoc.TechLevels),
		MemberIds:    memberIDs,
		MemberServer: memberServer,
	}
	payloadBytes, _ := proto.Marshal(allianceRpcGetPlayerAllianceAnswer)
	return &rpcpb.AllianceActorGetPlayerInfoAnswer{Ok: true, PayloadRaw: payloadBytes}, nil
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
