package manager

import (
	"fmt"
	"log/slog"
	"strings"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	accountsub "simplegoactor/server/common/db/subdoc/account"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	accountactor "simplegoactor/server/game/modules/account/actor"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/session"
	sessionactor "simplegoactor/server/game/modules/session/actor"
	"simplegoactor/server/game/modules/slgtransfer"
)

/*
负责在 AccountActor 邮箱内串行处理直连登录、同服/跨服账号互踢与切服票据无缝接管
*/
type AccountManager struct {
	appConfig          *config.AppConfig               `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	actorManager       *actor.ActorManager             `inject:""` //直接向 PlayerActor 与 SessionActor 发起显式同步/异步邮箱调用
	idService          *id.IDService                   `inject:""` //生成全局唯一的玩家、联盟、邮件、部队、战局等雪花 ID
	sessionService     *session.SessionService         `inject:""` //向在线客户端 Session 编码并发送 Protobuf 下行响应
	slgTransferService *slgtransfer.SlgTransferService `inject:""` //校验并核销跨服一次性切服登录 Token
}

/*
功能: replyLoginError 向客户端回发登录失败错误码并组装 AccountLoginInternalAnswer
*/
func (accountManager *AccountManager) replyLoginError(
	sessionID int64,
	code clientpb.ErrorCode,
	selfServerID int32,
	isKvk bool,
	nowMs int64,
) (*rpcpb.AccountLoginInternalAnswer, error) {
	accountManager.sessionService.NotifySendProto(sessionID, clientpb.MsgId_PLAYER_LOGIN_RESP, &clientpb.PlayerLoginResp{
		Code:            code,
		CurrentServerId: selfServerID,
		IsKvkServer:     isKvk,
		ServerTimeMs:    nowMs,
	})
	return &rpcpb.AccountLoginInternalAnswer{Ok: false, Code: int32(code)}, nil
}

/*
功能: HandleAccountLogin 在 AccountActor 邮箱内串行执行常规登录/创角/跨服互踢与切服 transferToken 接管
*/
func (accountManager *AccountManager) HandleAccountLogin(
	accActor *accountactor.AccountActor,
	ask *rpcpb.AccountLoginInternalAsk,
) (*rpcpb.AccountLoginInternalAnswer, error) {
	accountName := accActor.ID.Account
	selfServerID := accountManager.appConfig.Node.EffectiveServerID()
	isKvk := accountManager.appConfig.Node.IsKvkMode()
	nowMs := clock.NowMillis()

	// 1. 同服顶号互踢：若本节点已有旧会话登录同一账号，先异步强关旧 SessionActor
	if accActor.State.SessionID > 0 && accActor.State.SessionID != ask.GetSessionId() {
		oldSessionID := accActor.State.SessionID
		accActor.State.SessionID = 0
		_ = accountManager.actorManager.PostProto(
			sessionactor.SessionActorID{SessionID: oldSessionID},
			&rpcpb.SessionForceCloseAsk{
				LogoutReason: int32(clientpb.LogoutReason_LOGOUT_OTHER_LOGIN),
				Message:      "账号在其他设备登录",
			},
		)
	}

	var playerID int64
	homeSectorID := ask.GetHomeSectorId()
	fromTransfer := false

	// 2. 分支 A：切服一次性票据登录（30s TTL，秒级接管新服 PlayerActor）；分支 B：常规选服直连登录与跨服互踢
	if token := strings.TrimSpace(ask.GetTransferToken()); token != "" {
		entry, ok := accountManager.slgTransferService.ConsumeTransferToken(token)
		if !ok || (accountName != "" && entry.Account != accountName) {
			return accountManager.replyLoginError(ask.GetSessionId(), clientpb.ErrorCode_LOGIN_TRANSFER_TOKEN_INVALID, selfServerID, isKvk, nowMs)
		}
		accountName = entry.Account
		playerID = entry.PlayerID
		homeSectorID = entry.HomeSectorID
		fromTransfer = true
	} else {
		if homeSectorID <= 0 {
			homeSectorID = selfServerID
		}
		if !isKvk && homeSectorID != selfServerID {
			return accountManager.replyLoginError(ask.GetSessionId(), clientpb.ErrorCode_LOGIN_SECTOR_NOT_FOUND, selfServerID, isKvk, nowMs)
		}

		var dbAcc *db.DbAccount
		if mongo.Db.DbAccount != nil {
			loaded, err := mongo.Db.DbAccount.FindOne(accountName)
			if err != nil {
				return accountManager.replyLoginError(ask.GetSessionId(), clientpb.ErrorCode_ERROR_CODE_UNKNOWN, selfServerID, isKvk, nowMs)
			}
			dbAcc = loaded
			if dbAcc == nil {
				if isKvk {
					return accountManager.replyLoginError(ask.GetSessionId(), clientpb.ErrorCode_LOGIN_KVK_DIRECT_FORBIDDEN, selfServerID, isKvk, nowMs)
				}
				dbAcc = &db.DbAccount{
					Account:   accountName,
					Players:   []accountsub.AccountRole{},
					CreatedAt: nowMs,
					UpdatedAt: nowMs,
				}
				_, _ = mongo.Db.DbAccount.Insert(dbAcc)
			}

			// 跨服互踢：若该账号正在另一台 game 节点在线，先同步 rpc.CallGame 踢掉旧服并等其刷盘释放
			if dbAcc.OnlineServerID > 0 && dbAcc.OnlineServerID != selfServerID {
				slog.Info("triggering cross-server kick for account",
					"account", accountName,
					"oldServerId", dbAcc.OnlineServerID,
					"newServerId", selfServerID,
				)
				_, _ = rpc.CallGame(dbAcc.OnlineServerID, rpcpb.GameRpcServiceClient.KickAccount, &rpcpb.GameKickAccountAsk{
					Account: accountName,
					Reason:  fmt.Sprintf("账号已在 %d 服登录", selfServerID),
				})
			}

			// 查本服角色或首次创角
			if role := accountManager.findRoleByHomeSector(dbAcc.Players, homeSectorID); role != nil {
				if isKvk && role.CurrentServerID != selfServerID {
					return accountManager.replyLoginError(ask.GetSessionId(), clientpb.ErrorCode_LOGIN_KVK_DIRECT_FORBIDDEN, selfServerID, isKvk, nowMs)
				}
				playerID = role.PlayerID
			} else {
				if isKvk {
					return accountManager.replyLoginError(ask.GetSessionId(), clientpb.ErrorCode_LOGIN_KVK_DIRECT_FORBIDDEN, selfServerID, isKvk, nowMs)
				}
				newPID, err := accountManager.idService.NextPlayerID()
				if err != nil {
					return accountManager.replyLoginError(ask.GetSessionId(), clientpb.ErrorCode_ERROR_CODE_UNKNOWN, selfServerID, isKvk, nowMs)
				}
				playerID = newPID
				nick := strings.TrimSpace(ask.GetNickname())
				if nick == "" {
					nick = fmt.Sprintf("%s_%d", accountName, homeSectorID)
				}
				newRole := accountsub.AccountRole{
					PlayerID:        playerID,
					HomeSectorID:    homeSectorID,
					CurrentServerID: selfServerID,
					Nickname:        nick,
					CastleLevel:     1,
					Power:           5000,
				}
				updatedPlayers := make([]accountsub.AccountRole, 0, len(dbAcc.Players)+1)
				updatedPlayers = append(updatedPlayers, dbAcc.Players...)
				updatedPlayers = append(updatedPlayers, newRole)
				dbAcc.Players = updatedPlayers
				dbAccountSchema := mongo.Schema[db.DbAccount]()
				if _, updateErr := mongo.Db.DbAccount.UpdateOne(
					mongo.Eq(dbAccountSchema, &dbAccountSchema.Account, accountName),
					mongo.Set(
						mongo.Assign(dbAccountSchema, &dbAccountSchema.Players, updatedPlayers),
						mongo.Assign(dbAccountSchema, &dbAccountSchema.UpdatedAt, nowMs),
					),
				); updateErr != nil {
					slog.Error("persist new account role failed", "account", accountName, "playerId", playerID, "error", updateErr)
				}
				if mongo.Db.DbSector != nil {
					dbSectorSchema := mongo.Schema[db.DbSector]()
					_, _ = mongo.Db.DbSector.UpdateOne(
						mongo.Eq(dbSectorSchema, &dbSectorSchema.SectorID, homeSectorID),
						mongo.Inc(mongo.Assign(dbSectorSchema, &dbSectorSchema.RegisteredCount, 1)),
					)
				}
			}
		} else {
			playerID, _ = accountManager.idService.NextPlayerID()
		}
	}

	// 3. 更新全局账号在线归属占位
	if mongo.Db.DbAccount != nil {
		dbAccountSchema := mongo.Schema[db.DbAccount]()
		_, _ = mongo.Db.DbAccount.UpdateOne(
			mongo.Eq(dbAccountSchema, &dbAccountSchema.Account, accountName),
			mongo.Set(
				mongo.Assign(dbAccountSchema, &dbAccountSchema.OnlineServerID, selfServerID),
				mongo.Assign(dbAccountSchema, &dbAccountSchema.OnlinePlayerID, playerID),
				mongo.Assign(dbAccountSchema, &dbAccountSchema.LoginAt, nowMs),
				mongo.Assign(dbAccountSchema, &dbAccountSchema.UpdatedAt, nowMs),
			),
		)
	}

	// 4. 显式调用 PlayerActor 上线初始化（自动加载主档、同步联盟科技、幂等自愈主城、结算到期队列）
	onlineAns, err := actor.CallProtoWith[*rpcpb.PlayerOnlineAnswer](
		accountManager.actorManager,
		playeractor.PlayerActorID{PlayerID: playerID},
		&rpcpb.PlayerOnlineAsk{
			SessionId:    ask.GetSessionId(),
			Account:      accountName,
			HomeSectorId: homeSectorID,
			Nickname:     ask.GetNickname(),
			FromTransfer: fromTransfer,
		},
	)
	if err != nil || onlineAns == nil || !onlineAns.GetOk() {
		code := clientpb.ErrorCode_ERROR_CODE_UNKNOWN
		if onlineAns != nil && onlineAns.GetCode() > 0 {
			code = clientpb.ErrorCode(onlineAns.GetCode())
		}
		return accountManager.replyLoginError(ask.GetSessionId(), code, selfServerID, isKvk, nowMs)
	}

	accActor.State.Account = accountName
	accActor.State.SessionID = ask.GetSessionId()
	accActor.State.PlayerID = playerID
	accActor.State.ClaimedInDB = true

	// 5. 显式绑定 SessionActor 身份并下发 PlayerLoginResp + PlayerInfoPush + ClockSyncPush
	_ = accountManager.actorManager.PostProto(
		sessionactor.SessionActorID{SessionID: ask.GetSessionId()},
		&rpcpb.SessionBindAuthAsk{
			Account:  accountName,
			PlayerId: playerID,
		},
	)

	var brief clientpb.PlayerBrief
	_ = proto.Unmarshal(onlineAns.GetBriefRaw(), &brief)

	accountManager.sessionService.NotifySendProto(ask.GetSessionId(), clientpb.MsgId_PLAYER_LOGIN_RESP, &clientpb.PlayerLoginResp{
		Code:            clientpb.ErrorCode_ERROR_CODE_OK,
		Brief:           &brief,
		CurrentServerId: selfServerID,
		IsKvkServer:     isKvk,
		ServerTimeMs:    clock.NowMillis(),
	})
	accountManager.sessionService.NotifySendProto(ask.GetSessionId(), clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
		Brief:        &brief,
		ServerTimeMs: clock.NowMillis(),
	})
	accountManager.sessionService.NotifySendProto(ask.GetSessionId(), clientpb.MsgId_CLOCK_SYNC_PUSH, &clientpb.ClockSyncPush{
		ServerTimeMs: clock.NowMillis(),
		OffsetMs:     clock.OffsetMillis(),
	})

	return &rpcpb.AccountLoginInternalAnswer{
		Ok:       true,
		Code:     int32(clientpb.ErrorCode_ERROR_CODE_OK),
		PlayerId: playerID,
	}, nil
}

/*
功能: HandleAccountKick 跨服互踢回调：踢掉本节点旧连接、强制刷盘释放 PlayerActor、释放账号占位
*/
func (accountManager *AccountManager) HandleAccountKick(
	accActor *accountactor.AccountActor,
	ask *rpcpb.AccountKickInternalAsk,
) (*rpcpb.AccountKickInternalAnswer, error) {
	if accActor.State.SessionID > 0 {
		_ = accountManager.actorManager.PostProto(
			sessionactor.SessionActorID{SessionID: accActor.State.SessionID},
			&rpcpb.SessionForceCloseAsk{
				LogoutReason: int32(clientpb.LogoutReason_LOGOUT_OTHER_LOGIN),
				Message:      ask.GetReason(),
			},
		)
		accActor.State.SessionID = 0
	}
	if accActor.State.PlayerID > 0 {
		_, _ = actor.CallProtoWith[*rpcpb.PlayerOfflineAnswer](
			accountManager.actorManager,
			playeractor.PlayerActorID{PlayerID: accActor.State.PlayerID},
			&rpcpb.PlayerOfflineAsk{SessionId: 0, Reason: "kicked_by_other_server"},
		)
		accActor.State.PlayerID = 0
	}
	accountManager.releaseAccountOnlineClaim(accActor.ID.Account)
	accActor.Close()
	return &rpcpb.AccountKickInternalAnswer{Ok: true}, nil
}

/*
功能: HandleSessionClosed 底层 WS 会话断开回调：释放对应 PlayerActor 并清理本服在线占位
*/
func (accountManager *AccountManager) HandleSessionClosed(
	accActor *accountactor.AccountActor,
	ask *rpcpb.AccountSessionClosedAsk,
) (*rpcpb.AccountSessionClosedAnswer, error) {
	if accActor.State.SessionID != ask.GetSessionId() {
		return &rpcpb.AccountSessionClosedAnswer{Ok: true}, nil
	}
	if accActor.State.PlayerID > 0 {
		_, _ = actor.CallProtoWith[*rpcpb.PlayerOfflineAnswer](
			accountManager.actorManager,
			playeractor.PlayerActorID{PlayerID: accActor.State.PlayerID},
			&rpcpb.PlayerOfflineAsk{SessionId: ask.GetSessionId(), Reason: "session_closed"},
		)
	}
	accountManager.releaseAccountOnlineClaim(accActor.ID.Account)
	accActor.Close()
	return &rpcpb.AccountSessionClosedAnswer{Ok: true}, nil
}

/*
功能: HandleAccountShutdown 停服清理在线账号占位
*/
func (accountManager *AccountManager) HandleAccountShutdown(accActor *accountactor.AccountActor) (*rpcpb.AccountShutdownAnswer, error) {
	accountManager.releaseAccountOnlineClaim(accActor.ID.Account)
	accActor.Close()
	return &rpcpb.AccountShutdownAnswer{Ok: true}, nil
}

/*
功能: findRoleByHomeSector 按归属区服从账号角色摘要列表中查找角色
*/
func (accountManager *AccountManager) findRoleByHomeSector(roles []accountsub.AccountRole, homeSectorID int32) *accountsub.AccountRole {
	for index := range roles {
		if roles[index].HomeSectorID == homeSectorID {
			return &roles[index]
		}
	}
	return nil
}

/*
功能: releaseAccountOnlineClaim 玩家下线或切服时释放全局账号表中的本服在线占位标记
*/
func (accountManager *AccountManager) releaseAccountOnlineClaim(accountName string) {
	if mongo.Db.DbAccount == nil || accountName == "" {
		return
	}
	selfServerID := accountManager.appConfig.Node.EffectiveServerID()
	dbAccountSchema := mongo.Schema[db.DbAccount]()
	_, _ = mongo.Db.DbAccount.UpdateOne(
		mongo.And(
			mongo.Eq(dbAccountSchema, &dbAccountSchema.Account, accountName),
			mongo.Eq(dbAccountSchema, &dbAccountSchema.OnlineServerID, selfServerID),
		),
		mongo.Set(
			mongo.Assign(dbAccountSchema, &dbAccountSchema.OnlineServerID, 0),
			mongo.Assign(dbAccountSchema, &dbAccountSchema.OnlinePlayerID, 0),
		),
	)
}
