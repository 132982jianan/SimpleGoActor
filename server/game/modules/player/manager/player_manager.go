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
	sessionIDs := make([]int64, 0, len(playerManager.playerID2SessionID))
	for _, sessionID := range playerManager.playerID2SessionID {
		if sessionID > 0 {
			sessionIDs = append(sessionIDs, sessionID)
		}
	}
	return sessionIDs
}

/*
功能: PersistPlayer 将 PlayerActor 内存主档立即落盘至本服独占库 s<serverId>.db_player 并同步全局账号角色摘要
*/
func (playerManager *PlayerManager) PersistPlayer(playerActor *playeractor.PlayerActor) {
	// 1. 校验内存主档有效性并刷新更新时间后整文档替换落盘本服 db_player
	playerModel := playerActor.State.Player
	if playerModel == nil || playerModel.Doc == nil {
		return
	}
	playerModel.Doc.UpdatedAt = clock.NowMillis()
	if mongo.Db.DbPlayer != nil {
		if err := mongo.Db.DbPlayer.Replace(playerModel.Doc.PlayerID, playerModel.Doc); err != nil {
			slog.Error("persist db_player failed", "playerId", playerModel.Doc.PlayerID, "error", err)
		}
	}
	playerActor.State.Dirty = false

	// 2. 同步更新 global.db_account 中的角色等级/战力摘要，便于 Portal 选服展示
	if mongo.Db.DbAccount != nil && playerModel.Doc.Account != "" {
		dbAccountSchema := mongo.Schema[db.DbAccount]()
		accountRoleSchema := mongo.Schema[account.AccountRole]()
		_, _ = mongo.Db.DbAccount.UpdateOne(
			mongo.And(
				mongo.Eq(dbAccountSchema, &dbAccountSchema.Account, playerModel.Doc.Account),
				mongo.EqElem(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.PlayerID, playerModel.Doc.PlayerID),
			),
			mongo.Set(
				mongo.AssignPos(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.Nickname, playerModel.Doc.Nickname),
				mongo.AssignPos(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.CastleLevel, playerModel.CastleLevel()),
				mongo.AssignPos(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.Power, playerModel.Doc.SlgData.Power),
				mongo.AssignPos(dbAccountSchema, &dbAccountSchema.Players, accountRoleSchema, &accountRoleSchema.CurrentServerID, playerModel.Doc.CurrentServerID),
				mongo.Assign(dbAccountSchema, &dbAccountSchema.UpdatedAt, playerModel.Doc.UpdatedAt),
			),
		)
	}
}

/*
功能: SendProtoToActor 向 PlayerActor 当前绑定的客户端会话推送消息
*/
func (playerManager *PlayerManager) SendProtoToActor(playerActor *playeractor.PlayerActor, messageID clientpb.MsgId, message proto.Message) {
	if playerActor.State.SessionID <= 0 {
		return
	}
	playerManager.sessionService.NotifySendProto(playerActor.State.SessionID, messageID, message)
}

/*
功能: SyncPowerAndCityMeta 重算属性战力并同步本服跳表、大地图主城元数据与联盟服战力
*/
func (playerManager *PlayerManager) SyncPowerAndCityMeta(playerActor *playeractor.PlayerActor) {
	// 1. 重算玩家全量属性与总战力，常规服下异步刷新本服战力跳表
	playerModel := playerActor.State.Player
	if playerModel == nil {
		return
	}
	power := playerModel.RecalcAllAttrs()
	if !playerManager.appConfig.Node.IsKvkMode() {
		playerManager.rankService.PostUpdateScore(
			clientpb.RankType_RANK_TYPE_SLG_POWER,
			playerModel.Doc.PlayerID,
			playerModel.Doc.Nickname,
			playerModel.Doc.AllianceTag,
			playerModel.Doc.HomeSectorID,
			power,
		)
	}
	// 2. 同步最新主城等级、护盾、城墙耐久与燃烧状态至大地图实体
	if playerManager.worldCityHooks != nil {
		playerManager.worldCityHooks.SyncPlayerCityMeta(
			playerModel.Doc.PlayerID,
			playerModel.Doc.Nickname,
			playerModel.Doc.AllianceID,
			playerModel.Doc.AllianceTag,
			playerModel.CastleLevel(),
			power,
			playerModel.Doc.SlgData.ShieldEndMs,
			playerModel.Doc.SlgData.WallHP,
			playerModel.Doc.SlgData.MaxWallHP,
			playerModel.Doc.SlgData.BurnEndMs,
		)
	}
	// 3. 若已加入联盟则异步上报成员最新战力、昵称与所在服至独立联盟服
	if playerModel.Doc.AllianceID > 0 {
		rpc.PostAlliance(playerModel.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.UpdateMemberServer, &rpcpb.AllianceRpcUpdateMemberServerAsk{
			SectorId:        playerModel.Doc.HomeSectorID,
			PlayerId:        playerModel.Doc.PlayerID,
			AllianceId:      playerModel.Doc.AllianceID,
			CurrentServerId: playerManager.appConfig.Node.EffectiveServerID(),
			Online:          playerActor.State.SessionID > 0,
			Power:           power,
			Nickname:        playerModel.Doc.Nickname,
		})
	}
}

/*
功能: HandlePlayerOnline PlayerActor 上线（加载本服库或首次建档 -> 同步联盟科技 -> 幂等建城防孤儿城 -> 检查到期队列 -> 推送主档）
*/
func (playerManager *PlayerManager) HandlePlayerOnline(
	playerActor *playeractor.PlayerActor,
	playerOnlineAsk *rpcpb.PlayerOnlineAsk,
) (*rpcpb.PlayerOnlineAnswer, error) {
	playerID := playerActor.ID.PlayerID
	selfServerID := playerManager.appConfig.Node.EffectiveServerID()
	isKvk := playerManager.appConfig.Node.IsKvkMode()

	// 1. 加载本服玩家主档或首次建档（KvK 战场服禁止直接创角），并绑定在线会话索引
	if playerActor.State.Player == nil {
		var playerDoc *db.DbPlayer
		if mongo.Db.DbPlayer != nil {
			loadedPlayerDoc, err := mongo.Db.DbPlayer.FindOne(playerID)
			if err != nil {
				return &rpcpb.PlayerOnlineAnswer{Ok: false, Code: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
			}
			playerDoc = loadedPlayerDoc
		}
		if playerDoc == nil {
			if isKvk {
				return &rpcpb.PlayerOnlineAnswer{Ok: false, Code: int32(clientpb.ErrorCode_LOGIN_KVK_DIRECT_FORBIDDEN)}, nil
			}
			newPlayerModel := model.NewDefaultPlayerModel(playerID, playerOnlineAsk.GetAccount(), playerOnlineAsk.GetNickname(), playerOnlineAsk.GetHomeSectorId(), selfServerID)
			playerActor.State.Player = newPlayerModel
			playerActor.State.Dirty = true
			playerManager.PersistPlayer(playerActor)
		} else {
			playerDoc.CurrentServerID = selfServerID
			playerActor.State.Player = model.WrapPlayerDoc(playerDoc)
		}
	}

	playerModel := playerActor.State.Player
	playerActor.State.SessionID = playerOnlineAsk.GetSessionId()
	playerActor.State.Transferring = false
	playerManager.RegisterOnlineSession(playerID, playerOnlineAsk.GetSessionId())

	// 2. 同步独立联盟服中的最新联盟归属与联盟科技等级，并更新成员当前所在服（支持本服与 KvK 1001 互通）
	if rpc.HasDefaultCluster() {
		if playerAllianceAnswer, err := rpc.CallAlliance(playerModel.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.GetPlayerAlliance, &rpcpb.AllianceRpcGetPlayerAllianceAsk{
			SectorId: playerModel.Doc.HomeSectorID,
			PlayerId: playerID,
		}); err == nil && playerAllianceAnswer != nil {
			playerModel.Doc.AllianceID = playerAllianceAnswer.GetAllianceId()
			playerModel.Doc.AllianceTag = playerAllianceAnswer.GetAllianceTag()
			if playerAllianceAnswer.GetAllianceId() > 0 {
				playerModel.Doc.SlgData.AllianceTechLevels = playerAllianceAnswer.GetTechLevels()
				rpc.PostAlliance(playerModel.Doc.HomeSectorID, rpcpb.AllianceRpcServiceClient.UpdateMemberServer, &rpcpb.AllianceRpcUpdateMemberServerAsk{
					SectorId:        playerModel.Doc.HomeSectorID,
					PlayerId:        playerID,
					AllianceId:      playerAllianceAnswer.GetAllianceId(),
					CurrentServerId: selfServerID,
					Online:          true,
					Power:           playerModel.Doc.SlgData.Power,
					Nickname:        playerModel.Doc.Nickname,
				})
			} else {
				playerModel.Doc.SlgData.AllianceTechLevels = map[int32]int32{}
			}
			playerModel.RecalcAllAttrs()
		}
	}

	// 3. 幂等校验并自愈本服大地图主城坐标（防孤儿态无城、防双城）
	cityObjectID, cityX, cityY := playerModel.ActiveCityCoords(isKvk)
	if playerManager.worldCityHooks != nil {
		ensuredObjectID, ensuredX, ensuredY, ok := playerManager.worldCityHooks.EnsurePlayerCity(
			playerID,
			playerModel.Doc.Nickname,
			playerModel.Doc.AllianceID,
			playerModel.Doc.AllianceTag,
			playerModel.Doc.HomeSectorID,
			playerModel.CastleLevel(),
			playerModel.Doc.SlgData.Power,
			cityObjectID,
		)
		if ok {
			cityObjectID, cityX, cityY = ensuredObjectID, ensuredX, ensuredY
			if isKvk {
				playerModel.Doc.CrossCityObjID = ensuredObjectID
				playerModel.Doc.CrossCityX = ensuredX
				playerModel.Doc.CrossCityY = ensuredY
			} else {
				playerModel.Doc.SlgCityObjID = ensuredObjectID
				playerModel.Doc.SlgCityX = ensuredX
				playerModel.Doc.SlgCityY = ensuredY
			}
			playerActor.State.Dirty = true
		}
	}

	// 4. 结算离线期间已完工的内城队列、刷新体力并同步战力与持久化
	nowMillis := clock.NowMillis()
	playerModel.RefreshStamina(nowMillis)
	playerManager.SettleFinishedQueues(playerActor, nowMillis, false)
	playerManager.SyncPowerAndCityMeta(playerActor)
	if playerActor.State.Dirty {
		playerManager.PersistPlayer(playerActor)
	}

	// 5. 序列化主档摘要、注册关闭清理钩子并返回上线结果
	playerBrief := playerModel.ToBriefProto()
	briefBytes, _ := proto.Marshal(playerBrief)

	playerActor.OnClose(func() {
		playerManager.UnregisterOnlineSession(playerID)
	})

	return &rpcpb.PlayerOnlineAnswer{
		Ok:        true,
		Code:      int32(clientpb.ErrorCode_ERROR_CODE_OK),
		BriefRaw:  briefBytes,
		CityObjId: cityObjectID,
		CityX:     cityX,
		CityY:     cityY,
	}, nil
}

/*
功能: HandlePlayerClientMsg 分发客户端上行协议到各业务模块 Handler（切服冻结中拒绝修改操作）
*/
func (playerManager *PlayerManager) HandlePlayerClientMsg(
	playerActor *playeractor.PlayerActor,
	playerClientMsgAsk *rpcpb.PlayerClientMsgAsk,
) (*rpcpb.PlayerClientMsgAnswer, error) {
	// 1. 校验玩家主档已就绪且未处于跨服迁移冻结状态
	if playerActor.State.Player == nil {
		return &rpcpb.PlayerClientMsgAnswer{Ok: false}, nil
	}
	if playerActor.State.Transferring {
		slog.Warn("ignore client request while player is transferring",
			"playerId", playerActor.ID.PlayerID,
			"msgId", playerClientMsgAsk.GetMsgId(),
		)
		return &rpcpb.PlayerClientMsgAnswer{Ok: false}, nil
	}
	// 2. 执行业务请求前先按逻辑时钟结算已到期队列，再按 MsgId 分发至对应 Handler
	messageID := clientpb.MsgId(playerClientMsgAsk.GetMsgId())
	playerManager.SettleFinishedQueues(playerActor, clock.NowMillis(), true)
	ok := network.Dispatch(playerManager.clientMsgDispatcher, playerActor, messageID, playerClientMsgAsk.GetBody())
	return &rpcpb.PlayerClientMsgAnswer{Ok: ok}, nil
}

/*
功能: SettleFinishedQueues 检查并结算所有已到期（finishTimeMs <= nowMillis）的建筑/科技/造兵/治疗队列
*/
func (playerManager *PlayerManager) SettleFinishedQueues(playerActor *playeractor.PlayerActor, nowMillis int64, pushClient bool) int {
	// 1. 拆分已到期队列与进行中队列，无到期项时直接返回
	playerModel := playerActor.State.Player
	if playerModel == nil || len(playerModel.Doc.SlgData.Queues) == 0 {
		return 0
	}
	isKvk := playerManager.appConfig.Node.IsKvkMode()
	remainingQueues := make([]dbplayer.SlgQueue, 0, len(playerModel.Doc.SlgData.Queues))
	finishedQueues := make([]dbplayer.SlgQueue, 0)
	for _, queue := range playerModel.Doc.SlgData.Queues {
		if queue.FinishTimeMs <= nowMillis {
			finishedQueues = append(finishedQueues, queue)
		} else {
			remainingQueues = append(remainingQueues, queue)
		}
	}
	if len(finishedQueues) == 0 {
		return 0
	}
	// 2. 按队列类型逐项兑现建筑升级、科技研究、练兵与伤兵治疗结果
	playerModel.Doc.SlgData.Queues = remainingQueues
	for _, queue := range finishedQueues {
		switch queue.QueueType {
		case define.SlgQueueTypeBuild:
			if queue.TargetLevel > playerModel.Doc.SlgData.Buildings[queue.TargetID] {
				playerModel.Doc.SlgData.Buildings[queue.TargetID] = queue.TargetLevel
			}
		case define.SlgQueueTypeTech:
			if queue.TargetLevel > playerModel.Doc.SlgData.TechLevels[queue.TargetID] {
				playerModel.Doc.SlgData.TechLevels[queue.TargetID] = queue.TargetLevel
			}
		case define.SlgQueueTypeTrain:
			playerModel.Doc.SlgData.IdleTroops[queue.TargetID] += queue.TargetLevel
		case define.SlgQueueTypeHeal:
			if len(queue.HealTroops) > 0 {
				for unitID, count := range queue.HealTroops {
					playerModel.Doc.SlgData.IdleTroops[unitID] += count
				}
			} else if queue.TargetID > 0 && queue.TargetLevel > 0 {
				playerModel.Doc.SlgData.IdleTroops[queue.TargetID] += queue.TargetLevel
			}
		}
	}
	// 3. 标记脏数据、重算同步战力与主城元数据，并在需要时向在线客户端推送完工与属性面板
	playerActor.State.Dirty = true
	playerManager.SyncPowerAndCityMeta(playerActor)

	if pushClient && playerActor.State.SessionID > 0 {
		citySnapshot := playerModel.ToCitySnapshotProto(isKvk)
		for _, queue := range finishedQueues {
			playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_QUEUE_FINISH_PUSH, &clientpb.SlgQueueFinishPush{
				QueueId:     queue.QueueID,
				QueueType:   queue.QueueType,
				TargetId:    queue.TargetID,
				ResultCount: queue.TargetLevel,
				City:        citySnapshot,
			})
		}
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_ATTR_UPDATE_PUSH, &clientpb.SlgAttrUpdatePush{
			Attrs: citySnapshot.GetAttrs(),
		})
	}
	return len(finishedQueues)
}

/*
功能: HandlePlayerQueueTick 1 秒周期队列到期检查
*/
func (playerManager *PlayerManager) HandlePlayerQueueTick(playerActor *playeractor.PlayerActor, playerQueueTickAsk *rpcpb.PlayerQueueTickAsk) (*rpcpb.PlayerQueueTickAnswer, error) {
	nowMillis := playerQueueTickAsk.GetNowMs()
	if nowMillis <= 0 {
		nowMillis = clock.NowMillis()
	}
	playerManager.SettleFinishedQueues(playerActor, nowMillis, true)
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
func (playerManager *PlayerManager) HandlePlayerOffline(playerActor *playeractor.PlayerActor, playerOfflineAsk *rpcpb.PlayerOfflineAsk) (*rpcpb.PlayerOfflineAnswer, error) {
	// 1. 校验会话 ID 一致性并解除在线会话绑定
	if playerOfflineAsk.GetSessionId() > 0 && playerActor.State.SessionID != playerOfflineAsk.GetSessionId() {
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
	playerAllianceNotifyAsk *rpcpb.PlayerAllianceNotifyInternalAsk,
) (*rpcpb.PlayerAllianceNotifyInternalAnswer, error) {
	// 1. 校验玩家主档已加载并获取当前逻辑时间与模式
	playerModel := playerActor.State.Player
	if playerModel == nil {
		return &rpcpb.PlayerAllianceNotifyInternalAnswer{Ok: false}, nil
	}
	isKvk := playerManager.appConfig.Node.IsKvkMode()
	nowMillis := clock.NowMillis()

	// 2. 按联盟事件类型更新归属信息、扣减队列互助时间或刷新联盟科技属性
	switch playerAllianceNotifyAsk.GetEventType() {
	case define.AllianceEventJoinApproved:
		playerModel.Doc.AllianceID = playerAllianceNotifyAsk.GetAllianceId()
		playerModel.Doc.AllianceTag = playerAllianceNotifyAsk.GetAllianceTag()
		if len(playerAllianceNotifyAsk.GetTechLevels()) > 0 {
			playerModel.Doc.SlgData.AllianceTechLevels = playerAllianceNotifyAsk.GetTechLevels()
		}
		playerActor.State.Dirty = true
		playerManager.SyncPowerAndCityMeta(playerActor)

	case define.AllianceEventKicked:
		playerModel.Doc.AllianceID = 0
		playerModel.Doc.AllianceTag = ""
		playerModel.Doc.SlgData.AllianceTechLevels = map[int32]int32{}
		playerActor.State.Dirty = true
		playerManager.SyncPowerAndCityMeta(playerActor)

	case define.AllianceEventHelpClicked:
		queueID := playerAllianceNotifyAsk.GetQueueId()
		for i := range playerModel.Doc.SlgData.Queues {
			queue := &playerModel.Doc.SlgData.Queues[i]
			if queue.QueueID != queueID {
				continue
			}
			remainingMillis := queue.FinishTimeMs - nowMillis
			if remainingMillis > 0 {
				reduceMillis := int64(math.Max(60_000, float64(remainingMillis)*0.01))
				queue.FinishTimeMs -= reduceMillis
			}
			if playerAllianceNotifyAsk.GetHelpCount() > queue.HelpCount {
				queue.HelpCount = playerAllianceNotifyAsk.GetHelpCount()
			} else {
				queue.HelpCount++
			}
			playerActor.State.Dirty = true
			break
		}
		playerManager.SettleFinishedQueues(playerActor, nowMillis, true)
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: playerModel.ToCitySnapshotProto(isKvk),
		})

	case define.AllianceEventTechUpgraded:
		playerModel.Doc.SlgData.AllianceTechLevels = playerAllianceNotifyAsk.GetTechLevels()
		playerActor.State.Dirty = true
		playerManager.SyncPowerAndCityMeta(playerActor)
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_ATTR_UPDATE_PUSH, &clientpb.SlgAttrUpdatePush{
			Attrs: playerModel.AttrTable.ToAttrPanelProto(playerModel.Doc.SlgData.Power, playerModel.WarehouseProtectCap()),
		})
	}

	// 3. 向在线会话转发联盟推送帧，并在入盟/被踢时补充同步玩家摘要
	if len(playerAllianceNotifyAsk.GetAlliancePushRaw()) > 0 && playerActor.State.SessionID > 0 {
		playerManager.sessionService.NotifySendRaw(playerActor.State.SessionID, int32(clientpb.MsgId_ALLIANCE_UPDATE_PUSH), playerAllianceNotifyAsk.GetAlliancePushRaw())
	}
	if playerAllianceNotifyAsk.GetEventType() == define.AllianceEventJoinApproved || playerAllianceNotifyAsk.GetEventType() == define.AllianceEventKicked {
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
			Brief:        playerModel.ToBriefProto(),
			ServerTimeMs: nowMillis,
		})
	}
	return &rpcpb.PlayerAllianceNotifyInternalAnswer{Ok: true}, nil
}

/*
功能: HandlePlayerMarchReturn 接收大地图部队归城入账（存活兵回营 + 重伤兵按医院容量入医院/超容阵亡 + 采集/打野/掠夺资源入包 + 英雄经验 + 击杀/KvK积分）
*/
func (playerManager *PlayerManager) HandlePlayerMarchReturn(
	playerActor *playeractor.PlayerActor,
	playerMarchReturnAsk *rpcpb.PlayerMarchReturnAsk,
) (*rpcpb.PlayerMarchReturnAnswer, error) {
	playerModel := playerActor.State.Player
	if playerModel == nil {
		return &rpcpb.PlayerMarchReturnAnswer{Ok: false}, nil
	}
	if playerActor.State.ActiveMarchCount > 0 {
		playerActor.State.ActiveMarchCount--
	}

	// 1. 释放英雄并结算实战经验
	for _, heroID := range playerMarchReturnAsk.GetHeroIds() {
		if hero, ok := playerModel.Doc.SlgData.Heroes[heroID]; ok {
			if hero.DeployedTroopID == playerMarchReturnAsk.GetTroopId() {
				hero.DeployedTroopID = 0
			}
			if playerMarchReturnAsk.GetHeroExpGain() > 0 {
				hero.Exp += playerMarchReturnAsk.GetHeroExpGain()
				for hero.Level < 60 {
					needExp := hero.Level * 300
					if hero.Exp < needExp {
						break
					}
					hero.Exp -= needExp
					hero.Level++
				}
			}
		}
	}

	// 2. 存活兵回营
	for unitID, count := range playerMarchReturnAsk.GetSurvivedTroops() {
		if count > 0 {
			playerModel.Doc.SlgData.IdleTroops[unitID] += count
		}
	}

	// 3. 重伤兵进医院（超出医院容量部分转为阵亡）
	hospitalCapacity := int32(playerModel.AttrTable.Sum(7))
	if hospitalCapacity < 2000 {
		hospitalCapacity = 2000
	}
	var currentWounded int32
	for _, woundedCount := range playerModel.Doc.SlgData.WoundedTroops {
		currentWounded += woundedCount
	}
	for unitID, count := range playerMarchReturnAsk.GetWoundedTroops() {
		if count <= 0 {
			continue
		}
		availableCapacity := hospitalCapacity - currentWounded
		if availableCapacity <= 0 {
			break
		}
		admittedCount := count
		if admittedCount > availableCapacity {
			admittedCount = availableCapacity
		}
		playerModel.Doc.SlgData.WoundedTroops[unitID] += admittedCount
		currentWounded += admittedCount
	}

	// 4. 采集/打野/掠夺/商队/奇遇资源与道具入包
	changedItems := make([]*clientpb.ItemStack, 0, len(playerMarchReturnAsk.GetRewardItems()))
	for itemID, delta := range playerMarchReturnAsk.GetRewardItems() {
		if delta > 0 {
			nextCount := playerModel.AddItem(itemID, delta)
			changedItems = append(changedItems, &clientpb.ItemStack{ItemId: itemID, Count: nextCount})
		}
	}

	// 5. 累加击杀并更新本服击杀跳表 / KvK 跨服三榜
	if playerMarchReturnAsk.GetKillsGain() > 0 {
		playerModel.Doc.SlgData.TotalKills += playerMarchReturnAsk.GetKillsGain()
		if !playerManager.appConfig.Node.IsKvkMode() {
			playerManager.rankService.PostUpdateScore(
				clientpb.RankType_RANK_TYPE_SLG_KILL,
				playerModel.Doc.PlayerID,
				playerModel.Doc.Nickname,
				playerModel.Doc.AllianceTag,
				playerModel.Doc.HomeSectorID,
				playerModel.Doc.SlgData.TotalKills,
			)
		}
	}
	if playerMarchReturnAsk.GetKvkScoreGain() > 0 && playerManager.appConfig.Node.IsKvkMode() {
		rpc.PostCenter(rpcpb.CenterRpcServiceClient.KvkReportScore, &rpcpb.CenterKvkReportScoreAsk{
			PlayerId:     playerModel.Doc.PlayerID,
			PlayerName:   playerModel.Doc.Nickname,
			AllianceId:   playerModel.Doc.AllianceID,
			AllianceTag:  playerModel.Doc.AllianceTag,
			AllianceName: playerModel.Doc.AllianceTag,
			HomeSector:   playerModel.Doc.HomeSectorID,
			ScoreDelta:   playerMarchReturnAsk.GetKvkScoreGain(),
			KillsDelta:   playerMarchReturnAsk.GetKillsGain(),
		})
	}

	playerActor.State.Dirty = true
	playerManager.SyncPowerAndCityMeta(playerActor)
	playerManager.PersistPlayer(playerActor)

	if playerActor.State.SessionID > 0 {
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: playerModel.ToCitySnapshotProto(playerManager.appConfig.Node.IsKvkMode()),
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
	playerCityAttackedAsk *rpcpb.PlayerCityAttackedAsk,
) (*rpcpb.PlayerCityAttackedAnswer, error) {
	// 1. 校验玩家主档并结算城墙耐久扣减与失火持续时间
	playerModel := playerActor.State.Player
	if playerModel == nil {
		return &rpcpb.PlayerCityAttackedAnswer{Ok: false}, nil
	}
	if playerCityAttackedAsk.GetWallDamage() > 0 {
		playerModel.Doc.SlgData.WallHP -= playerCityAttackedAsk.GetWallDamage()
		if playerModel.Doc.SlgData.WallHP < 0 {
			playerModel.Doc.SlgData.WallHP = 0
		}
	}
	if playerCityAttackedAsk.GetBurnEndMs() > playerModel.Doc.SlgData.BurnEndMs {
		playerModel.Doc.SlgData.BurnEndMs = playerCityAttackedAsk.GetBurnEndMs()
	}

	// 2. 扣除仓库保护上限以外的可掠夺资源并统计实际掠夺量
	protectCapacity := playerModel.WarehouseProtectCap()
	actualLoot := make(map[int32]int64)
	for itemID, requestedAmount := range playerCityAttackedAsk.GetLootRequest() {
		if requestedAmount <= 0 {
			continue
		}
		availableLoot := playerModel.ItemCount(itemID) - protectCapacity
		if availableLoot <= 0 {
			continue
		}
		takenAmount := requestedAmount
		if takenAmount > availableLoot {
			takenAmount = availableLoot
		}
		playerModel.ConsumeItem(itemID, takenAmount)
		actualLoot[itemID] = takenAmount
	}
	// 3. 标记脏数据、在未破城时同步主城元数据并向在线客户端推送最新内城快照
	// 破城归零时由 SlgMapActor 紧接着原子随机打飞并通过 HandlePlayerCityForcedRelocate 重置坐标与满城防，此处严禁原地把城防同步回满
	playerActor.State.Dirty = true
	if !playerCityAttackedAsk.GetWallBroken() {
		playerManager.SyncPowerAndCityMeta(playerActor)
	}
	if playerActor.State.SessionID > 0 {
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: playerModel.ToCitySnapshotProto(playerManager.appConfig.Node.IsKvkMode()),
		})
	}
	return &rpcpb.PlayerCityAttackedAnswer{Ok: true, ActualLoot: actualLoot}, nil
}

/*
功能: HandlePlayerCityForcedRelocate 城防归零被攻破打飞后同步新主城坐标、重置满城防并投递系统通知邮件
*/
func (playerManager *PlayerManager) HandlePlayerCityForcedRelocate(
	playerActor *playeractor.PlayerActor,
	playerCityForcedRelocateAsk *rpcpb.PlayerCityForcedRelocateAsk,
) (*rpcpb.PlayerCityForcedRelocateAnswer, error) {
	// 1. 更新玩家主城坐标并重置城墙满耐久与熄火状态
	playerModel := playerActor.State.Player
	if playerModel == nil {
		return &rpcpb.PlayerCityForcedRelocateAnswer{Ok: false}, nil
	}
	isKvk := playerManager.appConfig.Node.IsKvkMode()
	if isKvk {
		playerModel.Doc.CrossCityX = playerCityForcedRelocateAsk.GetNewX()
		playerModel.Doc.CrossCityY = playerCityForcedRelocateAsk.GetNewY()
	} else {
		playerModel.Doc.SlgCityX = playerCityForcedRelocateAsk.GetNewX()
		playerModel.Doc.SlgCityY = playerCityForcedRelocateAsk.GetNewY()
	}
	playerModel.Doc.SlgData.WallHP = playerModel.Doc.SlgData.MaxWallHP
	playerModel.Doc.SlgData.BurnEndMs = 0
	playerActor.State.Dirty = true

	// 2. 立即落库、刷新大地图新位置元数据，并向在线玩家推送最新主城快照与系统邮件
	playerManager.PersistPlayer(playerActor)
	playerManager.SyncPowerAndCityMeta(playerActor)
	if playerActor.State.SessionID > 0 {
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: playerModel.ToCitySnapshotProto(isKvk),
		})
	}
	rpc.PostCenter(rpcpb.CenterRpcServiceClient.SendMail, &rpcpb.CenterSendMailAsk{
		ReceiverId:     playerModel.Doc.PlayerID,
		ReceiverServer: playerManager.appConfig.Node.EffectiveServerID(),
		Category:       int32(clientpb.MailCategory_MAIL_CATEGORY_SYSTEM),
		Title:          "主城被攻破强制打飞通知",
		Content:        fmt.Sprintf("您的主城 (%d,%d) 城防耐久归零已被攻破，已自动随机迁飞至 (%d,%d) 并重建城防！", playerCityForcedRelocateAsk.GetOldX(), playerCityForcedRelocateAsk.GetOldY(), playerCityForcedRelocateAsk.GetNewX(), playerCityForcedRelocateAsk.GetNewY()),
	})
	return &rpcpb.PlayerCityForcedRelocateAnswer{Ok: true}, nil
}

/*
功能: HandlePlayerPushRaw 向在线玩家直接下发已序列化推送帧
*/
func (playerManager *PlayerManager) HandlePlayerPushRaw(playerActor *playeractor.PlayerActor, playerPushRawAsk *rpcpb.PlayerPushRawAsk) (*rpcpb.PlayerPushRawAnswer, error) {
	if playerActor.State.SessionID <= 0 {
		return &rpcpb.PlayerPushRawAnswer{Ok: false}, nil
	}
	playerManager.sessionService.NotifySendRaw(playerActor.State.SessionID, playerPushRawAsk.GetMsgId(), playerPushRawAsk.GetBody())
	return &rpcpb.PlayerPushRawAnswer{Ok: true}, nil
}

/*
功能: HandlePlayerGmGrant GM 发奖（资源/道具/兵力/体力）并实时推送前端刷新
*/
func (playerManager *PlayerManager) HandlePlayerGmGrant(playerActor *playeractor.PlayerActor, playerGmGrantAsk *rpcpb.PlayerGmGrantInternalAsk) (*rpcpb.PlayerGmGrantInternalAnswer, error) {
	// 1. 校验玩家主档已加载并依次发放道具、空闲兵力与体力（体力封顶上限）
	playerModel := playerActor.State.Player
	if playerModel == nil {
		return &rpcpb.PlayerGmGrantInternalAnswer{Ok: false}, nil
	}
	changedItems := make([]*clientpb.ItemStack, 0, len(playerGmGrantAsk.GetItems()))
	for itemID, count := range playerGmGrantAsk.GetItems() {
		if count > 0 {
			nextCount := playerModel.AddItem(itemID, count)
			changedItems = append(changedItems, &clientpb.ItemStack{ItemId: itemID, Count: nextCount})
		}
	}
	for unitID, count := range playerGmGrantAsk.GetTroops() {
		if count > 0 {
			playerModel.Doc.SlgData.IdleTroops[unitID] += count
		}
	}
	if playerGmGrantAsk.GetAddStamina() > 0 {
		playerModel.Doc.SlgData.Stamina += playerGmGrantAsk.GetAddStamina()
		maxStamina := config.Global().SlgStaminaMax
		if playerModel.Doc.SlgData.Stamina > maxStamina {
			playerModel.Doc.SlgData.Stamina = maxStamina
		}
	}
	// 2. 重算同步战力、立即落库并向在线客户端推送内城快照与背包增量
	playerActor.State.Dirty = true
	playerManager.SyncPowerAndCityMeta(playerActor)
	playerManager.PersistPlayer(playerActor)
	if playerActor.State.SessionID > 0 {
		playerManager.SendProtoToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: playerModel.ToCitySnapshotProto(playerManager.appConfig.Node.IsKvkMode()),
		})
		if len(changedItems) > 0 {
			playerManager.SendProtoToActor(playerActor, clientpb.MsgId_BAG_UPDATE_PUSH, &clientpb.BagUpdatePush{
				ChangedItems: changedItems,
			})
		}
	}
	return &rpcpb.PlayerGmGrantInternalAnswer{Ok: true}, nil
}

/*
功能: HandlePlayerForceReturnKvk KvK 赛终强制返乡邮箱内执行
*/
func (playerManager *PlayerManager) HandlePlayerForceReturnKvk(playerActor *playeractor.PlayerActor, playerForceReturnKvkAsk *rpcpb.PlayerForceReturnKvkAsk) (*rpcpb.PlayerForceReturnKvkAnswer, error) {
	if playerManager.forceKvkReturnHook == nil {
		return &rpcpb.PlayerForceReturnKvkAnswer{Ok: false}, nil
	}
	ok := playerManager.forceKvkReturnHook.ExecutePlayerKvkExit(playerActor, playerForceReturnKvkAsk.GetOnlineRedirect())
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
func FormatQueueID(queueType int32, targetID int32, nowMillis int64) string {
	return fmt.Sprintf("q-%d-%d-%d", queueType, targetID, nowMillis)
}
