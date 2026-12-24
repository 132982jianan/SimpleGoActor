package manager

import (
	"fmt"
	"log/slog"
	"strings"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/access"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/db/account"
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
负责协调 SessionActor 同步登录绑定与 AccountActor 串行鉴权、同服/跨服账号互踢及切服票据接管
*/
type AccountManager struct {
	appConfig          *config.AppConfig               `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	idService          *id.IDService                   `inject:""` //生成全局唯一的玩家、联盟、邮件、部队、战局等雪花 ID
	sessionService     *session.SessionService         `inject:""` //在 SessionActor 内直接编码写出加密协议帧
	slgTransferService *slgtransfer.SlgTransferService `inject:""` //查询并核销跨服一次性切服登录 Token
}

/*
功能: HandlePlayerLoginRequest 在 SessionActor 协程内同步调用 AccountActor 完成登录校验、会话身份绑定与首包下发
*/
func (accountManager *AccountManager) HandlePlayerLoginRequest(
	sessionActor *sessionactor.SessionActor,
	playerLoginReq *clientpb.PlayerLoginReq,
) {
	selfServerID := accountManager.appConfig.Node.EffectiveServerID()
	isKvk := accountManager.appConfig.Node.IsKvkMode()

	// 1. 拒绝同一 WebSocket 会话重复登录
	if sessionActor.State.PlayerID > 0 || sessionActor.State.Account != "" {
		accountManager.replySessionLoginError(sessionActor, clientpb.ErrorCode_LOGIN_PLAYER_ALREADY_ONLINE, selfServerID, isKvk)
		return
	}

	// 2. 校验账号名与切服票据，纯票据登录时先解析出真实账号以便精准路由到对应 AccountActor
	accountName := strings.TrimSpace(playerLoginReq.GetAccount())
	transferToken := strings.TrimSpace(playerLoginReq.GetTransferToken())
	if accountName == "" && transferToken == "" {
		accountManager.replySessionLoginError(sessionActor, clientpb.ErrorCode_LOGIN_INVALID_ACCOUNT, selfServerID, isKvk)
		return
	}
	if accountName == "" {
		tokenEntry, ok := accountManager.slgTransferService.CallSlgTransferActorPeekToken(transferToken)
		if !ok || strings.TrimSpace(tokenEntry.Account) == "" {
			accountManager.replySessionLoginError(sessionActor, clientpb.ErrorCode_LOGIN_TRANSFER_TOKEN_INVALID, selfServerID, isKvk)
			return
		}
		accountName = tokenEntry.Account
	}

	// 3. 同步调用 AccountActor 串行执行鉴权、互踢、建档与 PlayerActor 上线
	accountLoginAnswer, err := actor.CallProto[*rpcpb.AccountLoginInternalAnswer](
		accountactor.AccountActorID{Account: accountName},
		&rpcpb.AccountLoginInternalAsk{
			SessionId:     sessionActor.State.SessionID,
			Account:       accountName,
			HomeSectorId:  playerLoginReq.GetHomeSectorId(),
			TransferToken: transferToken,
			Nickname:      playerLoginReq.GetNickname(),
		},
	)
	if err != nil || accountLoginAnswer == nil || !accountLoginAnswer.GetOk() {
		errorCode := clientpb.ErrorCode_ERROR_CODE_UNKNOWN
		if accountLoginAnswer != nil && accountLoginAnswer.GetCode() > 0 {
			errorCode = clientpb.ErrorCode(accountLoginAnswer.GetCode())
		} else if err != nil {
			slog.Warn("sync call AccountActor login failed",
				"sessionId", sessionActor.State.SessionID,
				"account", accountName,
				"error", err,
			)
			errorCode = clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE
		}
		accountManager.replySessionLoginError(sessionActor, errorCode, selfServerID, isKvk)
		return
	}

	// 4. 在当前 SessionActor 状态上直接绑定已认证账号与角色 ID
	sessionActor.State.Account = accountLoginAnswer.GetAccount()
	sessionActor.State.PlayerID = accountLoginAnswer.GetPlayerId()

	// 5. 直接向当前会话下发 PlayerLoginResp + PlayerInfoPush + ClockSyncPush
	var playerBrief clientpb.PlayerBrief
	_ = proto.Unmarshal(accountLoginAnswer.GetBriefRaw(), &playerBrief)

	nowMs := clock.NowMillis()
	accountManager.sessionService.SendProtoDirect(sessionActor, clientpb.MsgId_PLAYER_LOGIN_RESP, &clientpb.PlayerLoginResp{
		Code:            clientpb.ErrorCode_ERROR_CODE_OK,
		Brief:           &playerBrief,
		CurrentServerId: selfServerID,
		IsKvkServer:     isKvk,
		ServerTimeMs:    nowMs,
	})
	accountManager.sessionService.SendProtoDirect(sessionActor, clientpb.MsgId_PLAYER_INFO_PUSH, &clientpb.PlayerInfoPush{
		Brief:        &playerBrief,
		ServerTimeMs: nowMs,
	})
	accountManager.sessionService.SendProtoDirect(sessionActor, clientpb.MsgId_CLOCK_SYNC_PUSH, &clientpb.ClockSyncPush{
		ServerTimeMs: nowMs,
		OffsetMs:     clock.OffsetMillis(),
	})
}

/*
功能: replySessionLoginError 在 SessionActor 协程内直接向客户端回发登录失败错误码
*/
func (accountManager *AccountManager) replySessionLoginError(
	sessionActor *sessionactor.SessionActor,
	code clientpb.ErrorCode,
	selfServerID int32,
	isKvk bool,
) {
	accountManager.sessionService.SendProtoDirect(sessionActor, clientpb.MsgId_PLAYER_LOGIN_RESP, &clientpb.PlayerLoginResp{
		Code:            code,
		CurrentServerId: selfServerID,
		IsKvkServer:     isKvk,
		ServerTimeMs:    clock.NowMillis(),
	})
}

/*
功能: failAccountLogin 组装登录失败响应并在未绑定任何有效会话时关闭空 AccountActor 防止泄漏
*/
func (accountManager *AccountManager) failAccountLogin(
	accountActor *accountactor.AccountActor,
	code clientpb.ErrorCode,
) (*rpcpb.AccountLoginInternalAnswer, error) {
	if accountActor.State.SessionID == 0 && accountActor.State.PlayerID == 0 {
		accountActor.Close()
	}
	return &rpcpb.AccountLoginInternalAnswer{Ok: false, Code: int32(code)}, nil
}

/*
功能: HandleAccountLogin 在 AccountActor 邮箱内串行执行常规登录/创角/跨服互踢与切服 transferToken 接管
*/
func (accountManager *AccountManager) HandleAccountLogin(
	accountActor *accountactor.AccountActor,
	accountLoginAsk *rpcpb.AccountLoginInternalAsk,
) (*rpcpb.AccountLoginInternalAnswer, error) {
	accountName := accountActor.ID.Account
	selfServerID := accountManager.appConfig.Node.EffectiveServerID()
	isKvk := accountManager.appConfig.Node.IsKvkMode()
	nowMs := clock.NowMillis()

	var playerID int64
	homeSectorID := accountLoginAsk.GetHomeSectorId()
	fromTransfer := false

	// 1. 分支 A：切服一次性票据登录（30s TTL，秒级接管新服 PlayerActor）；分支 B：常规选服直连登录与跨服互踢
	if token := strings.TrimSpace(accountLoginAsk.GetTransferToken()); token != "" {
		tokenEntry, ok := accountManager.slgTransferService.CallSlgTransferActorConsumeToken(token)
		if !ok || (accountName != "" && tokenEntry.Account != accountName) {
			return accountManager.failAccountLogin(accountActor, clientpb.ErrorCode_LOGIN_TRANSFER_TOKEN_INVALID)
		}
		accountName = tokenEntry.Account
		playerID = tokenEntry.PlayerID
		homeSectorID = tokenEntry.HomeSectorID
		fromTransfer = true
	} else {
		if homeSectorID <= 0 {
			homeSectorID = selfServerID
		}
		if !isKvk && homeSectorID != selfServerID {
			return accountManager.failAccountLogin(accountActor, clientpb.ErrorCode_LOGIN_SECTOR_NOT_FOUND)
		}

		var dbAccount *db.DbAccount
		if mongo.Db.DbAccount != nil {
			loadedAccount, err := mongo.Db.DbAccount.FindOne(accountName)
			if err != nil {
				return accountManager.failAccountLogin(accountActor, clientpb.ErrorCode_ERROR_CODE_UNKNOWN)
			}
			dbAccount = loadedAccount
			if dbAccount == nil {
				if isKvk {
					return accountManager.failAccountLogin(accountActor, clientpb.ErrorCode_LOGIN_KVK_DIRECT_FORBIDDEN)
				}
				dbAccount = &db.DbAccount{
					Account:   accountName,
					Players:   []account.AccountRole{},
					CreatedAt: nowMs,
					UpdatedAt: nowMs,
				}
				_, _ = mongo.Db.DbAccount.Insert(dbAccount)
			}

			// 跨服互踢：若该账号正在另一台 game 节点在线，先同步 rpc.CallGame 踢掉旧服并等其刷盘释放
			if dbAccount.OnlineServerID > 0 && dbAccount.OnlineServerID != selfServerID {
				slog.Info("triggering cross-server kick for account",
					"account", accountName,
					"oldServerId", dbAccount.OnlineServerID,
					"newServerId", selfServerID,
				)
				_, _ = rpc.CallGame(dbAccount.OnlineServerID, rpcpb.GameRpcServiceClient.KickAccount, &rpcpb.GameKickAccountAsk{
					Account: accountName,
					Reason:  fmt.Sprintf("账号已在 %d 服登录", selfServerID),
				})
			}

			// 查本服角色或首次创角
			if accountRole := accountManager.findRoleByHomeSector(dbAccount.Players, homeSectorID); accountRole != nil {
				if isKvk && accountRole.CurrentServerID != selfServerID {
					return accountManager.failAccountLogin(accountActor, clientpb.ErrorCode_LOGIN_KVK_DIRECT_FORBIDDEN)
				}
				playerID = accountRole.PlayerID
			} else {
				if isKvk {
					return accountManager.failAccountLogin(accountActor, clientpb.ErrorCode_LOGIN_KVK_DIRECT_FORBIDDEN)
				}
				newPlayerID, err := accountManager.idService.NextPlayerID()
				if err != nil {
					return accountManager.failAccountLogin(accountActor, clientpb.ErrorCode_ERROR_CODE_UNKNOWN)
				}
				playerID = newPlayerID
				nickname := strings.TrimSpace(accountLoginAsk.GetNickname())
				if nickname == "" {
					nickname = fmt.Sprintf("%s_%d", accountName, homeSectorID)
				}
				newRole := account.AccountRole{
					PlayerID:        playerID,
					HomeSectorID:    homeSectorID,
					CurrentServerID: selfServerID,
					Nickname:        nickname,
					CastleLevel:     1,
					Power:           5000,
				}
				updatedPlayers := make([]account.AccountRole, 0, len(dbAccount.Players)+1)
				updatedPlayers = append(updatedPlayers, dbAccount.Players...)
				updatedPlayers = append(updatedPlayers, newRole)
				dbAccount.Players = updatedPlayers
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

	// 1.5 校验账号与角色封禁状态及维护期白名单放行（切服返乡不因维护拦截但仍校验封号）
	if blockDoc, err := access.CheckLoginBlocked(accountName, playerID, "", nowMs); err == nil && blockDoc != nil {
		slog.Info("login rejected by active block",
			"account", accountName,
			"playerId", playerID,
			"blockId", blockDoc.BlockID,
			"targetType", blockDoc.TargetType,
		)
		return accountManager.failAccountLogin(accountActor, clientpb.ErrorCode_LOGIN_INVALID_ACCOUNT)
	}
	if !fromTransfer && !isKvk && mongo.Db.DbSector != nil {
		if sectorDoc, err := mongo.Db.DbSector.FindOne(homeSectorID); err == nil && sectorDoc != nil && sectorDoc.Status == access.SectorStatusMaintenance {
			if !access.IsWhitelisted(accountName, "", nowMs) {
				slog.Info("login rejected: sector under maintenance and account not whitelisted",
					"account", accountName,
					"sectorId", homeSectorID,
				)
				return accountManager.failAccountLogin(accountActor, clientpb.ErrorCode_LOGIN_SECTOR_NOT_FOUND)
			}
		}
	}

	// 2. 同服顶号互踢：若本节点已有旧会话登录同一账号，先异步强关旧 SessionActor
	if accountActor.State.SessionID > 0 && accountActor.State.SessionID != accountLoginAsk.GetSessionId() {
		oldSessionID := accountActor.State.SessionID
		accountActor.State.SessionID = 0
		_ = actor.PostProto(
			sessionactor.SessionActorID{SessionID: oldSessionID},
			&rpcpb.SessionForceCloseAsk{
				LogoutReason: int32(clientpb.LogoutReason_LOGOUT_OTHER_LOGIN),
				Message:      "账号在其他设备登录",
			},
		)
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
	onlineAnswer, err := actor.CallProto[*rpcpb.PlayerOnlineAnswer](
		playeractor.PlayerActorID{PlayerID: playerID},
		&rpcpb.PlayerOnlineAsk{
			SessionId:    accountLoginAsk.GetSessionId(),
			Account:      accountName,
			HomeSectorId: homeSectorID,
			Nickname:     accountLoginAsk.GetNickname(),
			FromTransfer: fromTransfer,
		},
	)
	if err != nil || onlineAnswer == nil || !onlineAnswer.GetOk() {
		errorCode := clientpb.ErrorCode_ERROR_CODE_UNKNOWN
		if onlineAnswer != nil && onlineAnswer.GetCode() > 0 {
			errorCode = clientpb.ErrorCode(onlineAnswer.GetCode())
		}
		return accountManager.failAccountLogin(accountActor, errorCode)
	}

	// 5. 绑定当前 AccountActor 在线会话并返回主档摘要由 SessionActor 同步下发
	accountActor.State.Account = accountName
	accountActor.State.SessionID = accountLoginAsk.GetSessionId()
	accountActor.State.PlayerID = playerID
	accountActor.State.ClaimedInDB = true

	return &rpcpb.AccountLoginInternalAnswer{
		Ok:       true,
		Code:     int32(clientpb.ErrorCode_ERROR_CODE_OK),
		PlayerId: playerID,
		Account:  accountName,
		BriefRaw: onlineAnswer.GetBriefRaw(),
	}, nil
}

/*
功能: HandleAccountKick 跨服互踢回调：踢掉本节点旧连接、强制刷盘释放 PlayerActor、释放账号占位
*/
func (accountManager *AccountManager) HandleAccountKick(
	accountActor *accountactor.AccountActor,
	accountKickAsk *rpcpb.AccountKickInternalAsk,
) (*rpcpb.AccountKickInternalAnswer, error) {
	// 1. 强制关闭当前在线会话连接并清空绑定状态
	if accountActor.State.SessionID > 0 {
		_ = actor.PostProto(
			sessionactor.SessionActorID{SessionID: accountActor.State.SessionID},
			&rpcpb.SessionForceCloseAsk{
				LogoutReason: int32(clientpb.LogoutReason_LOGOUT_OTHER_LOGIN),
				Message:      accountKickAsk.GetReason(),
			},
		)
		accountActor.State.SessionID = 0
	}
	// 2. 同步通知对应 PlayerActor 刷盘离线并释放内存实例
	if accountActor.State.PlayerID > 0 {
		_, _ = actor.CallProto[*rpcpb.PlayerOfflineAnswer](
			playeractor.PlayerActorID{PlayerID: accountActor.State.PlayerID},
			&rpcpb.PlayerOfflineAsk{SessionId: 0, Reason: "kicked_by_other_server"},
		)
		accountActor.State.PlayerID = 0
	}
	// 3. 释放全局账号在线占位并关闭 AccountActor
	accountManager.releaseAccountOnlineClaim(accountActor.ID.Account)
	accountActor.Close()
	return &rpcpb.AccountKickInternalAnswer{Ok: true}, nil
}

/*
功能: HandleSessionClosed 底层 WS 会话断开回调：释放对应 PlayerActor 并清理本服在线占位
*/
func (accountManager *AccountManager) HandleSessionClosed(
	accountActor *accountactor.AccountActor,
	accountSessionClosedAsk *rpcpb.AccountSessionClosedAsk,
) (*rpcpb.AccountSessionClosedAnswer, error) {
	// 1. 校验断开的会话是否仍为当前绑定会话，避免旧连接回调误伤新会话
	if accountActor.State.SessionID != accountSessionClosedAsk.GetSessionId() {
		return &rpcpb.AccountSessionClosedAnswer{Ok: true}, nil
	}
	// 2. 同步通知对应 PlayerActor 执行下线刷盘
	if accountActor.State.PlayerID > 0 {
		_, _ = actor.CallProto[*rpcpb.PlayerOfflineAnswer](
			playeractor.PlayerActorID{PlayerID: accountActor.State.PlayerID},
			&rpcpb.PlayerOfflineAsk{SessionId: accountSessionClosedAsk.GetSessionId(), Reason: "session_closed"},
		)
	}
	// 3. 释放账号在线占位并关闭当前 AccountActor
	accountManager.releaseAccountOnlineClaim(accountActor.ID.Account)
	accountActor.Close()
	return &rpcpb.AccountSessionClosedAnswer{Ok: true}, nil
}

/*
功能: HandleAccountShutdown 停服清理在线账号占位
*/
func (accountManager *AccountManager) HandleAccountShutdown(accountActor *accountactor.AccountActor) (*rpcpb.AccountShutdownAnswer, error) {
	accountManager.releaseAccountOnlineClaim(accountActor.ID.Account)
	accountActor.Close()
	return &rpcpb.AccountShutdownAnswer{Ok: true}, nil
}

/*
功能: findRoleByHomeSector 按归属区服从账号角色摘要列表中查找角色
*/
func (accountManager *AccountManager) findRoleByHomeSector(roles []account.AccountRole, homeSectorID int32) *account.AccountRole {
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
	// 1. 校验数据库句柄与账号名有效性
	if mongo.Db.DbAccount == nil || accountName == "" {
		return
	}
	// 2. 按当前服 ID 条件原子清除全局账号在线归属占位，防止误清其他服的新登录占位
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
