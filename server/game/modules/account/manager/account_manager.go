package manager

import (
	"fmt"
	"log/slog"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/protobuf/proto"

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
	"simplegoactor/server/game/modules/player"
	"simplegoactor/server/game/modules/session"
	"simplegoactor/server/game/modules/slgtransfer"
)

/*
负责在 AccountActor 邮箱内串行处理直连登录、同服/跨服账号互踢与切服票据无缝接管
*/
type AccountManager struct {
	appConfig          *config.AppConfig               `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	idService          *id.IDService                   `inject:""` //生成全局唯一的玩家、联盟、邮件、部队、战局等雪花 ID
	sessionService     *session.SessionService         `inject:""` //向在线客户端 Session 下发加密协议帧或执行强制断线
	playerService      *player.PlayerService           `inject:""` //调度 PlayerActor 回发客户端消息、更新数据与持久化主档
	slgTransferService *slgtransfer.SlgTransferService `inject:""` //处理永久迁服、KvK 跨服进出与目标服接档签发 Token 流程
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

	sendFail := func(code clientpb.ErrorCode) (*rpcpb.AccountLoginInternalAnswer, error) {
		accountManager.sessionService.NotifySendProto(ask.GetSessionId(), clientpb.MsgId_PLAYER_LOGIN_RESP, &clientpb.PlayerLoginResp{
			Code:            code,
			CurrentServerId: selfServerID,
			IsKvkServer:     isKvk,
			ServerTimeMs:    nowMs,
		})
		return &rpcpb.AccountLoginInternalAnswer{Ok: false, Code: int32(code)}, nil
	}

	// 1. 同服顶号互踢：若本节点已有旧会话登录同一账号，先踢掉旧连接
	if accActor.State.SessionID > 0 && accActor.State.SessionID != ask.GetSessionId() {
		oldSessionID := accActor.State.SessionID
		accActor.State.SessionID = 0
		accountManager.sessionService.NotifyForceClose(oldSessionID, clientpb.LogoutReason_LOGOUT_OTHER_LOGIN, "账号在其他设备登录")
	}

	var playerID int64
	homeSectorID := ask.GetHomeSectorId()
	fromTransfer := false

	// 2. 分支 A：切服一次性票据登录（30s TTL，秒级接管新服 PlayerActor）
	if token := strings.TrimSpace(ask.GetTransferToken()); token != "" {
		entry, ok := accountManager.slgTransferService.ConsumeTransferToken(token)
		if !ok || (accountName != "" && entry.Account != accountName) {
			return sendFail(clientpb.ErrorCode_LOGIN_TRANSFER_TOKEN_INVALID)
		}
		accountName = entry.Account
		playerID = entry.PlayerID
		homeSectorID = entry.HomeSectorID
		fromTransfer = true
	} else {
		// 分支 B：常规选服直连登录
		if homeSectorID <= 0 {
			homeSectorID = selfServerID
		}
		if !isKvk && homeSectorID != selfServerID {
			return sendFail(clientpb.ErrorCode_LOGIN_SECTOR_NOT_FOUND)
		}

		// 查询或创建 global.db_account，并处理跨服在线互踢
		var dbAcc *db.DbAccount
		if mongo.Db.DbAccount != nil {
			loaded, err := mongo.Db.DbAccount.FindOne(accountName)
			if err != nil {
				return sendFail(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)
			}
			dbAcc = loaded
			if dbAcc == nil {
				if isKvk {
					return sendFail(clientpb.ErrorCode_LOGIN_KVK_DIRECT_FORBIDDEN)
				}
				dbAcc = &db.DbAccount{
					Account:   accountName,
					Players:   []accountsub.AccountRole{},
					CreatedAt: nowMs,
					UpdatedAt: nowMs,
				}
				_, _ = mongo.Db.DbAccount.Insert(dbAcc)
			}

			// 跨服互踢：若该账号正在另一台 game 节点在线，先同步 CallGame 踢掉旧服并等其刷盘释放！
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
			if role := dbAcc.FindRoleByHomeSector(homeSectorID); role != nil {
				if isKvk && role.CurrentServerID != selfServerID {
					return sendFail(clientpb.ErrorCode_LOGIN_KVK_DIRECT_FORBIDDEN)
				}
				playerID = role.PlayerID
			} else {
				if isKvk {
					return sendFail(clientpb.ErrorCode_LOGIN_KVK_DIRECT_FORBIDDEN)
				}
				newPID, err := accountManager.idService.NextPlayerID()
				if err != nil {
					return sendFail(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)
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
				if _, updateErr := mongo.Db.DbAccount.UpdateOne(
					bson.M{"_id": accountName},
					bson.M{
						"$set": bson.M{
							"players":    updatedPlayers,
							"updated_at": nowMs,
						},
					},
				); updateErr != nil {
					slog.Error("persist new account role failed", "account", accountName, "playerId", playerID, "error", updateErr)
				}
				if mongo.Db.DbSector != nil {
					_, _ = mongo.Db.DbSector.UpdateOne(
						bson.M{"_id": homeSectorID},
						bson.M{"$inc": bson.M{"registered_count": int32(1)}},
					)
				}
			}
		} else {
			// 纯单元测试无 MongoDB 兜底
			playerID, _ = accountManager.idService.NextPlayerID()
		}
	}

	// 3. 更新全局账号在线归属占位
	if mongo.Db.DbAccount != nil {
		_, _ = mongo.Db.DbAccount.UpdateOne(
			bson.M{"_id": accountName},
			bson.M{"$set": bson.M{
				"online_server_id": selfServerID,
				"online_player_id": playerID,
				"login_at":         nowMs,
				"updated_at":       nowMs,
			}},
		)
	}

	// 4. 启动/接管 PlayerActor（自动加载主档、同步联盟科技、幂等自愈主城、结算到期队列）
	onlineAns, err := accountManager.playerService.RequestPlayerOnline(playerID, &rpcpb.PlayerOnlineAsk{
		SessionId:    ask.GetSessionId(),
		Account:      accountName,
		HomeSectorId: homeSectorID,
		Nickname:     ask.GetNickname(),
		FromTransfer: fromTransfer,
	})
	if err != nil || onlineAns == nil || !onlineAns.GetOk() {
		code := clientpb.ErrorCode_ERROR_CODE_UNKNOWN
		if onlineAns != nil && onlineAns.GetCode() > 0 {
			code = clientpb.ErrorCode(onlineAns.GetCode())
		}
		return sendFail(code)
	}

	accActor.State.Account = accountName
	accActor.State.SessionID = ask.GetSessionId()
	accActor.State.PlayerID = playerID
	accActor.State.ClaimedInDB = true

	// 5. 绑定 SessionActor 身份并下发 PlayerLoginResp + PlayerInfoPush + ClockSyncPush
	accountManager.sessionService.NotifyBindAuth(ask.GetSessionId(), accountName, playerID)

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
		accountManager.sessionService.NotifyForceClose(accActor.State.SessionID, clientpb.LogoutReason_LOGOUT_OTHER_LOGIN, ask.GetReason())
		accActor.State.SessionID = 0
	}
	if accActor.State.PlayerID > 0 {
		accountManager.playerService.RequestPlayerOffline(accActor.State.PlayerID, 0, "kicked_by_other_server")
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
		accountManager.playerService.RequestPlayerOffline(accActor.State.PlayerID, ask.GetSessionId(), "session_closed")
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
功能: releaseAccountOnlineClaim 玩家下线或切服时释放全局账号表中的本服在线占位标记
*/
func (accountManager *AccountManager) releaseAccountOnlineClaim(accountName string) {
	if mongo.Db.DbAccount == nil || accountName == "" {
		return
	}
	selfServerID := accountManager.appConfig.Node.EffectiveServerID()
	_, _ = mongo.Db.DbAccount.UpdateOne(
		bson.M{"_id": accountName, "online_server_id": selfServerID},
		bson.M{"$set": bson.M{"online_server_id": int32(0), "online_player_id": int64(0)}},
	)
}
