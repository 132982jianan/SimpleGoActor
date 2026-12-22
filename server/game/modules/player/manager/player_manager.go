package manager

import (
	"fmt"
	"log/slog"
	"math"
	"sync"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/db/account"
	dbplayer "simplegoactor/server/common/db/player"
	"simplegoactor/server/common/define"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/game/modules/network"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/player/model"
	"simplegoactor/server/game/modules/rank"
	"simplegoactor/server/game/modules/session"
)

/*
进程内大地图主城回调接口（由 SlgWorldService 实现，避免 player <-> slgworld 循环导入）
*/
type WorldCityHooks interface {
	EnsurePlayerCity(playerID int64, nickname string, allianceID int64, allianceTag string, homeSectorID int32, castleLevel int32, power int64, existingCityObjID int64) (int64, int32, int32, bool)
	SyncPlayerCityMeta(playerID int64, nickname string, allianceID int64, allianceTag string, castleLevel int32, power int64, shieldEndMs int64, wallHP int32, maxWallHP int32, burnEndMs int64)
}

/*
KvK 赛终强制返乡回调接口（由 SlgTransferService 实现）
*/
type ForceKvkReturnHook interface {
	ExecutePlayerKvkExit(playerActor *playeractor.PlayerActor, onlineRedirect bool) bool
}

/*
负责在 PlayerActor 邮箱内串行管理玩家生命周期、队列自动完工、联盟通知生效、归城入账、定时存盘
*/
type PlayerManager struct {
	appConfig           *config.AppConfig            `inject:""`         //读取当前节点配置、业务服号、监听端口与运行模式
	clientMsgDispatcher *network.ClientMsgDispatcher `inject:""`         //按客户端上行 MsgId 路由并反射调用对应协议 Handler
	sessionService      *session.SessionService      `inject:""`         //向在线客户端 Session 下发加密协议帧或执行强制断线
	rankService         *rank.RankService            `inject:""`         //维护本服内存跳表三榜并代理查询 KvK 跨服三榜
	worldCityHooks      WorldCityHooks               `inject:"optional"` //玩家建城/摘城/迁城等大地图联动回调接口
	forceKvkReturnHook  ForceKvkReturnHook           `inject:"optional"` //在 PlayerActor 内触发 KvK 赛季结束强制离开战场返乡逻辑

	onlineMu           sync.RWMutex    //保护在线玩家与 Session 映射并发读写的读写锁
	playerID2SessionID map[int64]int64 //在线玩家 ID 到当前活跃 WebSocket 会话 ID 的实时路由表
}

/*
功能: ensureOnlineMap 确保在线玩家与 Session 映射表已初始化
*/
func (playerManager *PlayerManager) ensureOnlineMap() {
	playerManager.onlineMu.Lock()
	if playerManager.playerID2SessionID == nil {
		playerManager.playerID2SessionID = make(map[int64]int64)
	}
	playerManager.onlineMu.Unlock()
}

/*
功能: RegisterOnlineSession 记录在线玩家对应的会话 ID（供广播与下推使用）
*/
func (playerManager *PlayerManager) RegisterOnlineSession(playerID int64, sessionID int64) {
	playerManager.ensureOnlineMap()
	playerManager.onlineMu.Lock()
	playerManager.playerID2SessionID[playerID] = sessionID
	playerManager.onlineMu.Unlock()
}

/*
功能: UnregisterOnlineSession 移除玩家在线会话索引
*/
func (playerManager *PlayerManager) UnregisterOnlineSession(playerID int64) {
	playerManager.onlineMu.Lock()
	delete(playerManager.playerID2SessionID, playerID)
	playerManager.onlineMu.Unlock()
}

/*
功能: GetOnlineSessionID 查询玩家当前在线会话 ID（离线返回 0）
*/
func (playerManager *PlayerManager) GetOnlineSessionID(playerID int64) int64 {
	playerManager.onlineMu.RLock()
	defer playerManager.onlineMu.RUnlock()
	return playerManager.playerID2SessionID[playerID]
}

/*
功能: OnlinePlayerCount 返回本服当前在线玩家总数
*/
func (playerManager *PlayerManager) OnlinePlayerCount() int32 {
	playerManager.onlineMu.RLock()
	defer playerManager.onlineMu.RUnlock()
	return int32(len(playerManager.playerID2SessionID))
}

/*
功能: AllOnlineSessions 返回所有在线玩家对应的会话 ID 列表快照
*/
func (playerManager *PlayerManager) AllOnlineSessions() []int64 {
	playerManager.onlineMu.RLock()
	defer playerManager.onlineMu.RUnlock()
	out := make([]int64, 0, len(playerManager.playerID2SessionID))
	for _, sid := range playerManager.playerID2SessionID {
		if sid > 0 {
			out = append(out, sid)
		}
	}
	return out
}

/*
功能: PersistPlayer 将 PlayerActor 内存主档立即落盘至本服独占库 s<serverId>.db_player 并同步全局账号角色摘要
*/
func (playerManager *PlayerManager) PersistPlayer(playerActor *playeractor.PlayerActor) {
	// 1. 校验内存主档有效性并刷新更新时间后整文档替换落盘本服 db_player
	player := playerActor.State.Player
	if player == nil || player.Doc == nil {
		return
	}
	player.Doc.UpdatedAt = clock.NowMillis()
	if mongo.Db.DbPlayer != nil {
		if err := mongo.Db.DbPlayer.Replace(player.Doc.PlayerID, player.Doc); err != nil {
			slog.Error("persist db_player failed", "playerId", player.Doc.PlayerID, "error", err)
		}
	}
	playerActor.State.Dirty = false

	// 2. 同步更新 global.db_account 中的角色等级/战力摘要，便于 Portal 选服展示
	if mongo.Db.DbAccount != nil && player.Doc.Account != "" {
		dbAccountSchema := mongo.Schema[db.DbAccount]()
		accountRoleSchema := mongo.Schema[account.AccountRole]()
		_, _ = mongo.Db.DbAccount.UpdateOne(
			mongo.And(
				mongo.Eq(dbAccountSchema, &dbAccountSchema.Account, player.Doc.Account),
				mongo.EqElem(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.PlayerID, player.Doc.PlayerID),
			),
			mongo.Set(
				mongo.AssignPos(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.Nickname, player.Doc.Nickname),
				mongo.AssignPos(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.CastleLevel, player.CastleLevel()),
				mongo.AssignPos(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.Power, player.Doc.SlgData.Power),
				mongo.AssignPos(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.CurrentServerID, player.Doc.CurrentServerID),
				mongo.Assign(dbAccountSchema, &dbAccountSchema.UpdatedAt, player.Doc.UpdatedAt),
			),
		)
	}
}

/*
功能: SendProtoToActor 向 PlayerActor 当前绑定的客户端会话推送消息
*/
func (playerManager *PlayerManager) SendProtoToActor(playerActor *playeractor.PlayerActor, msgID clientpb.MsgId, msg proto.Message) {
	if playerActor.State.SessionID <= 0 {
		return
	}
	playerManager.sessionService.NotifySendProto(playerActor.State.SessionID, msgID, msg)
}

/*
功能: SyncPowerAndCityMeta 重算属性战力并同步本服跳表、大地图主城元数据与联盟服战力
*/
func (playerManager *PlayerManager) SyncPowerAndCityMeta(playerActor *playeractor.PlayerActor) {
	// 1. 重算玩家全量属性与总战力，常规服下异步刷新本服战力跳表
	player := playerActor.State.Player
	if player == nil {
		return
	}
	power := player.RecalcAllAttrs()
	if !playerManager.appConfig.Node.IsKvkMode() {
		playerManager.rankService.PostUpdateScore(
			clientpb.RankType_RANK_TYPE_SLG_POWER,
			player.Doc.PlayerID,
			player.Doc.Nickname,
			player.Doc.AllianceTag,
			player.Doc.HomeSectorID,
			power,
		)
	}
	// 2. 同步最新主城等级、护盾、城墙耐久与燃烧状态至大地图实体
	if playerManager.worldCityHooks != nil {
		playerManager.worldCityHooks.SyncPlayerCityMeta(
			player.Doc.PlayerID,
			player.Doc.Nickname,
			player.Doc.AllianceID,
			player.Doc.AllianceTag,
			player.CastleLevel(),
			power,
			player.Doc.SlgData.ShieldEndMs,
			player.Doc.SlgData.WallHP,
			player.Doc.SlgData.MaxWallHP,
			player.Doc.SlgData.BurnEndMs,
		)
	}
	// 3. 若已加入联盟则异步上报成员最新战力、昵称与所在服至独立联盟服
	if player.Doc.AllianceID > 0 {
		rpc.PostAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.UpdateMemberServer, &rpcpb.AllianceRpcUpdateMemberServerAsk{
			SectorId:        player.Doc.HomeSectorID,
			PlayerId:        player.Doc.PlayerID,
			AllianceId:      player.Doc.AllianceID,
			CurrentServerId: playerManager.appConfig.Node.EffectiveServerID(),
			Online:          playerActor.State.SessionID > 0,
			Power:           power,
			Nickname:        player.Doc.Nickname,
		})
	}
}

/*
功能: HandlePlayerOnline PlayerActor 上线（加载本服库或首次建档 -> 同步联盟科技 -> 幂等建城防孤儿城 -> 检查到期队列 -> 推送主档）
*/
func (playerManager *PlayerManager) HandlePlayerOnline(
	playerActor *playeractor.PlayerActor,
	ask *rpcpb.PlayerOnlineAsk,
) (*rpcpb.PlayerOnlineAnswer, error) {
	playerID := playerActor.ID.PlayerID
	selfServerID := playerManager.appConfig.Node.EffectiveServerID()
	isKvk := playerManager.appConfig.Node.IsKvkMode()

	// 1. 加载本服玩家主档或首次建档（KvK 战场服禁止直接创角），并绑定在线会话索引
	if playerActor.State.Player == nil {
		var doc *db.DbPlayer
		if mongo.Db.DbPlayer != nil {
			loaded, err := mongo.Db.DbPlayer.FindOne(playerID)
			if err != nil {
				return &rpcpb.PlayerOnlineAnswer{Ok: false, Code: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
			}
			doc = loaded
		}
		if doc == nil {
			if isKvk {
				return &rpcpb.PlayerOnlineAnswer{Ok: false, Code: int32(clientpb.ErrorCode_LOGIN_KVK_DIRECT_FORBIDDEN)}, nil
			}
			player := model.NewDefaultPlayerModel(playerID, ask.GetAccount(), ask.GetNickname(), ask.GetHomeSectorId(), selfServerID)
			playerActor.State.Player = player
			playerActor.State.Dirty = true
			playerManager.PersistPlayer(playerActor)
		} else {
			doc.CurrentServerID = selfServerID
			playerActor.State.Player = model.WrapPlayerDoc(doc)
		}
	}

	player := playerActor.State.Player
	playerActor.State.SessionID = ask.GetSessionId()
	playerActor.State.Transferring = false
	playerManager.RegisterOnlineSession(playerID, ask.GetSessionId())

	// 2. 同步独立联盟服中的最新联盟归属与联盟科技等级，并更新成员当前所在服（支持本服与 KvK 1001 互通）
	if rpc.HasDefaultCluster() {
		if aInfo, err := rpc.CallAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.GetPlayerAlliance, &rpcpb.AllianceRpcGetPlayerAllianceAsk{
			SectorId: player.Doc.HomeSectorID,
			PlayerId: playerID,
		}); err == nil && aInfo != nil {
			player.Doc.AllianceID = aInfo.GetAllianceId()
			player.Doc.AllianceTag = aInfo.GetAllianceTag()
			if aInfo.GetAllianceId() > 0 {
				player.Doc.SlgData.AllianceTechLevels = aInfo.GetTechLevels()
				rpc.PostAlliance(player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.UpdateMemberServer, &rpcpb.AllianceRpcUpdateMemberServerAsk{
					SectorId:        player.Doc.HomeSectorID,
					PlayerId:        playerID,
					AllianceId:      aInfo.GetAllianceId(),
					CurrentServerId: selfServerID,
					Online:          true,
					Power:           player.Doc.SlgData.Power,
					Nickname:        player.Doc.Nickname,
				})
			} else {
				player.Doc.SlgData.AllianceTechLevels = map[int32]int32{}
			}
			player.RecalcAllAttrs()
		}
	}

	// 3. 幂等校验并自愈本服大地图主城坐标（防孤儿态无城、防双城）
	cityObjID, cityX, cityY := player.ActiveCityCoords(isKvk)
	if playerManager.worldCityHooks != nil {
		ensuredObjID, ensuredX, ensuredY, ok := playerManager.worldCityHooks.EnsurePlayerCity(
			playerID,
			player.Doc.Nickname,
			player.Doc.AllianceID,
			player.Doc.AllianceTag,
			player.Doc.HomeSectorID,
			player.CastleLevel(),
			player.Doc.SlgData.Power,
			cityObjID,
		)
		if ok {
			cityObjID, cityX, cityY = ensuredObjID, ensuredX, ensuredY
			if isKvk {
				player.Doc.CrossCityObjID = ensuredObjID
				player.Doc.CrossCityX = ensuredX
				player.Doc.CrossCityY = ensuredY
			} else {
				player.Doc.SlgCityObjID = ensuredObjID
				player.Doc.SlgCityX = ensuredX
				player.Doc.SlgCityY = ensuredY
			}
			playerActor.State.Dirty = true
		}
	}

	// 4. 结算离线期间已完工的内城队列、刷新体力并同步战力与持久化
	nowMs := clock.NowMillis()
	player.RefreshStamina(nowMs)
	playerManager.SettleFinishedQueues(playerActor, nowMs, false)
	playerManager.SyncPowerAndCityMeta(playerActor)
	if playerActor.State.Dirty {
		playerManager.PersistPlayer(playerActor)
	}

	// 5. 序列化主档摘要、注册关闭清理钩子并返回上线结果
	brief := player.ToBriefProto()
	briefRaw, _ := proto.Marshal(brief)

	playerActor.OnClose(func() {
		playerManager.UnregisterOnlineSession(playerID)
	})

	return &rpcpb.PlayerOnlineAnswer{
		Ok:        true,
		Code:      int32(clientpb.ErrorCode_ERROR_CODE_OK),
		BriefRaw:  briefRaw,
		CityObjId: cityObjID,
		CityX:     cityX,
		CityY:     cityY,
	}, nil
}

/*
功能: HandlePlayerClientMsg 分发客户端上行协议到各业务模块 Handler（切服冻结中拒绝修改操作）
*/
func (playerManager *PlayerManager) HandlePlayerClientMsg(
	playerActor *playeractor.PlayerActor,
	ask *rpcpb.PlayerClientMsgAsk,
) (*rpcpb.PlayerClientMsgAnswer, error) {
	// 1. 校验玩家主档已就绪且未处于跨服迁移冻结状态
	if playerActor.State.Player == nil {
		return &rpcpb.PlayerClientMsgAnswer{Ok: false}, nil
	}
	if playerActor.State.Transferring {
		slog.Warn("ignore client request while player is transferring",
			"playerId", playerActor.ID.PlayerID,
			"msgId", ask.GetMsgId(),
		)
		return &rpcpb.PlayerClientMsgAnswer{Ok: false}, nil
	}
	// 2. 执行业务请求前先按逻辑时钟结算已到期队列，再按 MsgId 分发至对应 Handler
	msgID := clientpb.MsgId(ask.GetMsgId())
	playerManager.SettleFinishedQueues(playerActor, clock.NowMillis(), true)
	ok := network.Dispatch(playerManager.clientMsgDispatcher, playerActor, msgID, ask.GetBody())
	return &rpcpb.PlayerClientMsgAnswer{Ok: ok}, nil
}

/*
功能: SettleFinishedQueues 检查并结算所有已到期（finishTimeMs <= nowMs）的建筑/科技/造兵/治疗队列
*/
func (playerManager *PlayerManager) SettleFinishedQueues(playerActor *playeractor.PlayerActor, nowMs int64, pushClient bool) int {
	// 1. 拆分已到期队列与进行中队列，无到期项时直接返回
	player := playerActor.State.Player
	if player == nil || len(player.Doc.SlgData.Queues) == 0 {
		return 0
	}
	isKvk := playerManager.appConfig.Node.IsKvkMode()
	remaining := make([]dbplayer.SlgQueue, 0, len(player.Doc.SlgData.Queues))
	finished := make([]dbplayer.SlgQueue, 0)
	for _, q := range player.Doc.SlgData.Queues {
		if q.FinishTimeMs <= nowMs {
			finished = append(finished, q)
		} else {
			remaining = append(remaining, q)
		}
	}
	if len(finished) == 0 {
		return 0
	}
	// 2. 按队列类型逐项兑现建筑升级、科技研究、练兵与伤兵治疗结果
	player.Doc.SlgData.Queues = remaining
	for _, q := range finished {
		switch q.QueueType {
		case define.SlgQueueTypeBuild:
			if q.TargetLevel > player.Doc.SlgData.Buildings[q.TargetID] {
				player.Doc.SlgData.Buildings[q.TargetID] = q.TargetLevel
			}
		case define.SlgQueueTypeTech:
			if q.TargetLevel > player.Doc.SlgData.TechLevels[q.TargetID] {
				player.Doc.SlgData.TechLevels[q.TargetID] = q.TargetLevel
			}
		case define.SlgQueueTypeTrain:
			player.Doc.SlgData.IdleTroops[q.TargetID] += q.TargetLevel
		case define.SlgQueueTypeHeal:
			if len(q.HealTroops) > 0 {
				for uID, cnt := range q.HealTroops {
					player.Doc.SlgData.IdleTroops[uID] += cnt
				}
			} else if q.TargetID > 0 && q.TargetLevel > 0 {
				player.Doc.SlgData.IdleTroops[q.TargetID] += q.TargetLevel
			}
		}
	}
	// 3. 标记脏数据、重算同步战力与主城元数据，并在需要时向在线客户端推送完工与属性面板
	playerActor.State.Dirty = true
	playerManager.SyncPowerAndCityMeta(playerActor)

	if pushClient && playerActor.State.SessionID > 0 {
		citySnap := player.ToCitySnapshotProto(isKvk)
		for _, q := range finished {
			playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_QUEUE_FINISH_PUSH, &clientpb.SlgQueueFinishPush{
				QueueId:     q.QueueID,
				QueueType:   q.QueueType,
				TargetId:    q.TargetID,
				ResultCount: q.TargetLevel,
				City:        citySnap,
			})
		}
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_ATTR_UPDATE_PUSH, &clientpb.SlgAttrUpdatePush{
			Attrs: citySnap.GetAttrs(),
		})
	}
	return len(finished)
}

/*
功能: HandlePlayerQueueTick 1 秒周期队列到期检查
*/
func (playerManager *PlayerManager) HandlePlayerQueueTick(playerActor *playeractor.PlayerActor, ask *rpcpb.PlayerQueueTickAsk) (*rpcpb.PlayerQueueTickAnswer, error) {
	nowMs := ask.GetNowMs()
	if nowMs <= 0 {
		nowMs = clock.NowMillis()
	}
	playerManager.SettleFinishedQueues(playerActor, nowMs, true)
	return &rpcpb.PlayerQueueTickAnswer{Ok: true}, nil
}

/*
功能: HandlePlayerSaveTick 5 分钟周期脏数据定时存盘
*/
func (playerManager *PlayerManager) HandlePlayerSaveTick(playerActor *playeractor.PlayerActor) (*rpcpb.PlayerSaveTickAnswer, error) {
	if playerActor.State.Dirty {
		playerManager.PersistPlayer(playerActor)
	}
	return &rpcpb.PlayerSaveTickAnswer{Ok: true}, nil
}

/*
功能: HandlePlayerOffline 向下线玩家会话解绑并保存档案（注意：断线绝不销毁地图城池与外出行军，保活档案！）
*/
func (playerManager *PlayerManager) HandlePlayerOffline(playerActor *playeractor.PlayerActor, ask *rpcpb.PlayerOfflineAsk) (*rpcpb.PlayerOfflineAnswer, error) {
	// 1. 校验会话 ID 一致性并解除在线会话绑定
	if ask.GetSessionId() > 0 && playerActor.State.SessionID != ask.GetSessionId() {
		return &rpcpb.PlayerOfflineAnswer{Ok: true}, nil
	}
	playerActor.State.SessionID = 0
	playerManager.UnregisterOnlineSession(playerActor.ID.PlayerID)
	// 2. 若已加入联盟则异步向联盟服上报成员离线状态
	if playerActor.State.Player != nil && playerActor.State.Player.Doc.AllianceID > 0 {
		rpc.PostAlliance(playerActor.State.Player.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.UpdateMemberServer, &rpcpb.AllianceRpcUpdateMemberServerAsk{
			SectorId:        playerActor.State.Player.Doc.HomeSectorID,
			PlayerId:        playerActor.ID.PlayerID,
			AllianceId:      playerActor.State.Player.Doc.AllianceID,
			CurrentServerId: playerManager.appConfig.Node.EffectiveServerID(),
			Online:          false,
		})
	}
	// 3. 刷盘持久化玩家主档并关闭 PlayerActor
	playerManager.PersistPlayer(playerActor)
	playerActor.Close()
	return &rpcpb.PlayerOfflineAnswer{Ok: true}, nil
}

/*
功能: HandlePlayerAllianceNotify 处理独立联盟服主动推送通知（帮助减时 max(1分钟, 1%) / 科技升级重算属性 / 入盟与踢出）
*/
func (playerManager *PlayerManager) HandlePlayerAllianceNotify(
	playerActor *playeractor.PlayerActor,
	ask *rpcpb.PlayerAllianceNotifyInternalAsk,
) (*rpcpb.PlayerAllianceNotifyInternalAnswer, error) {
	// 1. 校验玩家主档已加载并获取当前逻辑时间与模式
	player := playerActor.State.Player
	if player == nil {
		return &rpcpb.PlayerAllianceNotifyInternalAnswer{Ok: false}, nil
	}
	isKvk := playerManager.appConfig.Node.IsKvkMode()
	nowMs := clock.NowMillis()

	// 2. 按联盟事件类型更新归属信息、扣减队列互助时间或刷新联盟科技属性
	switch ask.GetEventType() {
	case define.AllianceEventJoinApproved:
		player.Doc.AllianceID = ask.GetAllianceId()
		player.Doc.AllianceTag = ask.GetAllianceTag()
		if len(ask.GetTechLevels()) > 0 {
			player.Doc.SlgData.AllianceTechLevels = ask.GetTechLevels()
		}
		playerActor.State.Dirty = true
		playerManager.SyncPowerAndCityMeta(playerActor)

	case define.AllianceEventKicked:
		player.Doc.AllianceID = 0
		player.Doc.AllianceTag = ""
		player.Doc.SlgData.AllianceTechLevels = map[int32]int32{}
		playerActor.State.Dirty = true
		playerManager.SyncPowerAndCityMeta(playerActor)

	case define.AllianceEventHelpClicked:
		queueID := ask.GetQueueId()
		for i := range player.Doc.SlgData.Queues {
			q := &player.Doc.SlgData.Queues[i]
			if q.QueueID != queueID {
				continue
			}
			remainMs := q.FinishTimeMs - nowMs
			if remainMs > 0 {
				reduceMs := int64(math.Max(60_000, float64(remainMs)*0.01))
				q.FinishTimeMs -= reduceMs
			}
			if ask.GetHelpCount() > q.HelpCount {
				q.HelpCount = ask.GetHelpCount()
			} else {
				q.HelpCount++
			}
			playerActor.State.Dirty = true
			break
		}
		playerManager.SettleFinishedQueues(playerActor, nowMs, true)
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: player.ToCitySnapshotProto(isKvk),
		})

	case define.AllianceEventTechUpgraded:
		player.Doc.SlgData.AllianceTechLevels = ask.GetTechLevels()
		playerActor.State.Dirty = true
		playerManager.SyncPowerAndCityMeta(playerActor)
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_ATTR_UPDATE_PUSH, &clientpb.SlgAttrUpdatePush{
			Attrs: player.AttrTable.ToAttrPanelProto(player.Doc.SlgData.Power, player.WarehouseProtectCap()),
		})
	}

	// 3. 向在线会话转发联盟推送帧，并在入盟/被踢时补充同步玩家摘要
	if len(ask.GetAlliancePushRaw()) > 0 && playerActor.State.SessionID > 0 {
		playerManager.sessionService.NotifySendRaw(playerActor.State.SessionID, int32(clientpb.MsgId_ALLIANCE_UPDATE_PUSH), ask.GetAlliancePushRaw())
	}
	if ask.GetEventType() == define.AllianceEventJoinApproved || ask.GetEventType() == define.AllianceEventKicked {
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
			Brief:        player.ToBriefProto(),
			ServerTimeMs: nowMs,
		})
	}
	return &rpcpb.PlayerAllianceNotifyInternalAnswer{Ok: true}, nil
}

/*
功能: HandlePlayerMarchReturn 接收大地图部队归城入账（存活兵回营 + 重伤兵按医院容量入医院/超容阵亡 + 采集/打野/掠夺资源入包 + 英雄经验 + 击杀/KvK积分）
*/
func (playerManager *PlayerManager) HandlePlayerMarchReturn(
	playerActor *playeractor.PlayerActor,
	ask *rpcpb.PlayerMarchReturnAsk,
) (*rpcpb.PlayerMarchReturnAnswer, error) {
	player := playerActor.State.Player
	if player == nil {
		return &rpcpb.PlayerMarchReturnAnswer{Ok: false}, nil
	}
	if playerActor.State.ActiveMarchCount > 0 {
		playerActor.State.ActiveMarchCount--
	}

	// 1. 释放英雄并结算实战经验
	for _, heroID := range ask.GetHeroIds() {
		if h, ok := player.Doc.SlgData.Heroes[heroID]; ok {
			if h.DeployedTroopID == ask.GetTroopId() {
				h.DeployedTroopID = 0
			}
			if ask.GetHeroExpGain() > 0 {
				h.Exp += ask.GetHeroExpGain()
				for h.Level < 60 {
					needExp := h.Level * 300
					if h.Exp < needExp {
						break
					}
					h.Exp -= needExp
					h.Level++
				}
			}
		}
	}

	// 2. 存活兵回营
	for unitID, cnt := range ask.GetSurvivedTroops() {
		if cnt > 0 {
			player.Doc.SlgData.IdleTroops[unitID] += cnt
		}
	}

	// 3. 重伤兵进医院（超出医院容量部分转为阵亡）
	hospitalCap := int32(player.AttrTable.Sum(7))
	if hospitalCap < 2000 {
		hospitalCap = 2000
	}
	var currentWounded int32
	for _, c := range player.Doc.SlgData.WoundedTroops {
		currentWounded += c
	}
	for unitID, cnt := range ask.GetWoundedTroops() {
		if cnt <= 0 {
			continue
		}
		avail := hospitalCap - currentWounded
		if avail <= 0 {
			break
		}
		admit := cnt
		if admit > avail {
			admit = avail
		}
		player.Doc.SlgData.WoundedTroops[unitID] += admit
		currentWounded += admit
	}

	// 4. 采集/打野/掠夺/商队/奇遇资源与道具入包
	changedItems := make([]*clientpb.ItemStack, 0, len(ask.GetRewardItems()))
	for itemID, delta := range ask.GetRewardItems() {
		if delta > 0 {
			next := player.AddItem(itemID, delta)
			changedItems = append(changedItems, &clientpb.ItemStack{ItemId: itemID, Count: next})
		}
	}

	// 5. 累加击杀并更新本服击杀跳表 / KvK 跨服三榜
	if ask.GetKillsGain() > 0 {
		player.Doc.SlgData.TotalKills += ask.GetKillsGain()
		if !playerManager.appConfig.Node.IsKvkMode() {
			playerManager.rankService.PostUpdateScore(
				clientpb.RankType_RANK_TYPE_SLG_KILL,
				player.Doc.PlayerID,
				player.Doc.Nickname,
				player.Doc.AllianceTag,
				player.Doc.HomeSectorID,
				player.Doc.SlgData.TotalKills,
			)
		}
	}
	if ask.GetKvkScoreGain() > 0 && playerManager.appConfig.Node.IsKvkMode() {
		rpc.PostCenter(rpcpb.CenterRpcServiceClient.KvkReportScore, &rpcpb.CenterKvkReportScoreAsk{
			PlayerId:     player.Doc.PlayerID,
			PlayerName:   player.Doc.Nickname,
			AllianceId:   player.Doc.AllianceID,
			AllianceTag:  player.Doc.AllianceTag,
			AllianceName: player.Doc.AllianceTag,
			HomeSector:   player.Doc.HomeSectorID,
			ScoreDelta:   ask.GetKvkScoreGain(),
			KillsDelta:   ask.GetKillsGain(),
		})
	}

	playerActor.State.Dirty = true
	playerManager.SyncPowerAndCityMeta(playerActor)
	playerManager.PersistPlayer(playerActor)

	if playerActor.State.SessionID > 0 {
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: player.ToCitySnapshotProto(playerManager.appConfig.Node.IsKvkMode()),
		})
		if len(changedItems) > 0 {
			playerManager.SendProtoToActor(playerActor, clientpb.MsgId_BAG_UPDATE_PUSH, &clientpb.BagUpdatePush{
				ChangedItems: changedItems,
			})
		}
	}
	return &rpcpb.PlayerMarchReturnAnswer{Ok: true}, nil
}

/*
功能: HandlePlayerCityAttacked 主城遭攻城战结算城墙燃烧与非保护资源掠夺
*/
func (playerManager *PlayerManager) HandlePlayerCityAttacked(
	playerActor *playeractor.PlayerActor,
	ask *rpcpb.PlayerCityAttackedAsk,
) (*rpcpb.PlayerCityAttackedAnswer, error) {
	// 1. 校验玩家主档并结算城墙耐久扣减与失火持续时间
	player := playerActor.State.Player
	if player == nil {
		return &rpcpb.PlayerCityAttackedAnswer{Ok: false}, nil
	}
	if ask.GetWallDamage() > 0 {
		player.Doc.SlgData.WallHP -= ask.GetWallDamage()
		if player.Doc.SlgData.WallHP < 0 {
			player.Doc.SlgData.WallHP = 0
		}
	}
	if ask.GetBurnEndMs() > player.Doc.SlgData.BurnEndMs {
		player.Doc.SlgData.BurnEndMs = ask.GetBurnEndMs()
	}

	// 2. 扣除仓库保护上限以外的可掠夺资源并统计实际掠夺量
	protectCap := player.WarehouseProtectCap()
	actualLoot := make(map[int32]int64)
	for itemID, reqAmt := range ask.GetLootRequest() {
		if reqAmt <= 0 {
			continue
		}
		avail := player.ItemCount(itemID) - protectCap
		if avail <= 0 {
			continue
		}
		take := reqAmt
		if take > avail {
			take = avail
		}
		player.ConsumeItem(itemID, take)
		actualLoot[itemID] = take
	}
	// 3. 标记脏数据、在未破城时同步主城元数据并向在线客户端推送最新内城快照
	// 破城归零时由 SlgMapActor 紧接着原子随机打飞并通过 HandlePlayerCityForcedRelocate 重置坐标与满城防，此处严禁原地把城防同步回满
	playerActor.State.Dirty = true
	if !ask.GetWallBroken() {
		playerManager.SyncPowerAndCityMeta(playerActor)
	}
	if playerActor.State.SessionID > 0 {
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: player.ToCitySnapshotProto(playerManager.appConfig.Node.IsKvkMode()),
		})
	}
	return &rpcpb.PlayerCityAttackedAnswer{Ok: true, ActualLoot: actualLoot}, nil
}

/*
功能: HandlePlayerCityForcedRelocate 城防归零被攻破打飞后同步新主城坐标、重置满城防并投递系统通知邮件
*/
func (playerManager *PlayerManager) HandlePlayerCityForcedRelocate(
	playerActor *playeractor.PlayerActor,
	ask *rpcpb.PlayerCityForcedRelocateAsk,
) (*rpcpb.PlayerCityForcedRelocateAnswer, error) {
	// 1. 更新玩家主城坐标并重置城墙满耐久与熄火状态
	player := playerActor.State.Player
	if player == nil {
		return &rpcpb.PlayerCityForcedRelocateAnswer{Ok: false}, nil
	}
	isKvk := playerManager.appConfig.Node.IsKvkMode()
	if isKvk {
		player.Doc.CrossCityX = ask.GetNewX()
		player.Doc.CrossCityY = ask.GetNewY()
	} else {
		player.Doc.SlgCityX = ask.GetNewX()
		player.Doc.SlgCityY = ask.GetNewY()
	}
	player.Doc.SlgData.WallHP = player.Doc.SlgData.MaxWallHP
	player.Doc.SlgData.BurnEndMs = 0
	playerActor.State.Dirty = true

	// 2. 立即落库、刷新大地图新位置元数据，并向在线玩家推送最新主城快照与系统邮件
	playerManager.PersistPlayer(playerActor)
	playerManager.SyncPowerAndCityMeta(playerActor)
	if playerActor.State.SessionID > 0 {
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: player.ToCitySnapshotProto(isKvk),
		})
	}
	rpc.PostCenter(rpcpb.CenterRpcServiceClient.SendMail, &rpcpb.CenterSendMailAsk{
		ReceiverId:     player.Doc.PlayerID,
		ReceiverServer: playerManager.appConfig.Node.EffectiveServerID(),
		Category:       int32(clientpb.MailCategory_MAIL_CATEGORY_SYSTEM),
		Title:          "主城被攻破强制打飞通知",
		Content:        fmt.Sprintf("您的主城 (%d,%d) 城防耐久归零已被攻破，已自动随机迁飞至 (%d,%d) 并重建城防！", ask.GetOldX(), ask.GetOldY(), ask.GetNewX(), ask.GetNewY()),
	})
	return &rpcpb.PlayerCityForcedRelocateAnswer{Ok: true}, nil
}

/*
功能: HandlePlayerPushRaw 向在线玩家直接下发已序列化推送帧
*/
func (playerManager *PlayerManager) HandlePlayerPushRaw(playerActor *playeractor.PlayerActor, ask *rpcpb.PlayerPushRawAsk) (*rpcpb.PlayerPushRawAnswer, error) {
	if playerActor.State.SessionID <= 0 {
		return &rpcpb.PlayerPushRawAnswer{Ok: false}, nil
	}
	playerManager.sessionService.NotifySendRaw(playerActor.State.SessionID, ask.GetMsgId(), ask.GetBody())
	return &rpcpb.PlayerPushRawAnswer{Ok: true}, nil
}

/*
功能: HandlePlayerGmGrant GM 发奖（资源/道具/兵力/体力）并实时推送前端刷新
*/
func (playerManager *PlayerManager) HandlePlayerGmGrant(playerActor *playeractor.PlayerActor, ask *rpcpb.PlayerGmGrantInternalAsk) (*rpcpb.PlayerGmGrantInternalAnswer, error) {
	// 1. 校验玩家主档已加载并依次发放道具、空闲兵力与体力（体力封顶上限）
	player := playerActor.State.Player
	if player == nil {
		return &rpcpb.PlayerGmGrantInternalAnswer{Ok: false}, nil
	}
	changed := make([]*clientpb.ItemStack, 0, len(ask.GetItems()))
	for itemID, cnt := range ask.GetItems() {
		if cnt > 0 {
			next := player.AddItem(itemID, cnt)
			changed = append(changed, &clientpb.ItemStack{ItemId: itemID, Count: next})
		}
	}
	for unitID, cnt := range ask.GetTroops() {
		if cnt > 0 {
			player.Doc.SlgData.IdleTroops[unitID] += cnt
		}
	}
	if ask.GetAddStamina() > 0 {
		player.Doc.SlgData.Stamina += ask.GetAddStamina()
		maxS := config.Global().SlgStaminaMax
		if player.Doc.SlgData.Stamina > maxS {
			player.Doc.SlgData.Stamina = maxS
		}
	}
	// 2. 重算同步战力、立即落库并向在线客户端推送内城快照与背包增量
	playerActor.State.Dirty = true
	playerManager.SyncPowerAndCityMeta(playerActor)
	playerManager.PersistPlayer(playerActor)
	if playerActor.State.SessionID > 0 {
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: player.ToCitySnapshotProto(playerManager.appConfig.Node.IsKvkMode()),
		})
		if len(changed) > 0 {
			playerManager.SendProtoToActor(playerActor, clientpb.MsgId_BAG_UPDATE_PUSH, &clientpb.BagUpdatePush{
				ChangedItems: changed,
			})
		}
	}
	return &rpcpb.PlayerGmGrantInternalAnswer{Ok: true}, nil
}

/*
功能: HandlePlayerForceReturnKvk KvK 赛终强制返乡邮箱内执行
*/
func (playerManager *PlayerManager) HandlePlayerForceReturnKvk(playerActor *playeractor.PlayerActor, ask *rpcpb.PlayerForceReturnKvkAsk) (*rpcpb.PlayerForceReturnKvkAnswer, error) {
	if playerManager.forceKvkReturnHook == nil {
		return &rpcpb.PlayerForceReturnKvkAnswer{Ok: false}, nil
	}
	ok := playerManager.forceKvkReturnHook.ExecutePlayerKvkExit(playerActor, ask.GetOnlineRedirect())
	return &rpcpb.PlayerForceReturnKvkAnswer{Ok: ok}, nil
}

/*
功能: HandlePlayerShutdown 停服全量刷盘并关闭 PlayerActor
*/
func (playerManager *PlayerManager) HandlePlayerShutdown(playerActor *playeractor.PlayerActor) (*rpcpb.PlayerShutdownAnswer, error) {
	playerManager.PersistPlayer(playerActor)
	playerActor.Close()
	return &rpcpb.PlayerShutdownAnswer{Ok: true}, nil
}

/*
功能: FormatQueueID 生成内城唯一队列 ID
*/
func FormatQueueID(queueType int32, targetID int32, nowMs int64) string {
	return fmt.Sprintf("q-%d-%d-%d", queueType, targetID, nowMs)
}
