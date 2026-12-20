package manager

import (
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	accountactor "simplegoactor/server/game/modules/account/actor"
	"simplegoactor/server/game/modules/network"
	"simplegoactor/server/game/modules/player"
	"simplegoactor/server/game/modules/session"
)

// AccountManager 负责在 AccountActor 邮箱内串行处理账号原子占位、跨服互踢、1服选服与下线释放
type AccountManager struct {
	selfGameNodeID   int32
	selfStartInstant int64
	dispatcher       *network.ClientMsgDispatcher
	idService        *id.IDService
	sessionService   *session.SessionService
	playerService    *player.PlayerService
}

// NewAccountManager 创建账号领域管理器
func NewAccountManager(
	selfGameNodeID int32,
	selfStartInstant int64,
	dispatcher *network.ClientMsgDispatcher,
	idService *id.IDService,
	sessionService *session.SessionService,
	playerService *player.PlayerService,
) *AccountManager {
	return &AccountManager{
		selfGameNodeID:   selfGameNodeID,
		selfStartInstant: selfStartInstant,
		dispatcher:       dispatcher,
		idService:        idService,
		sessionService:   sessionService,
		playerService:    playerService,
	}
}

// 功能：在新建 AccountActor 邮箱内执行 MongoDB db_account 原子占位，冲突时触发跨服互踢或清理失联过期占位
func (accountManager *AccountManager) HandleAccountLogin(
	accountActor *accountactor.AccountActor,
	ask *rpcpb.AccountLoginAsk,
) (*rpcpb.AccountLoginAnswer, error) {
	accountName := ask.GetAccount()
	sessionID := ask.GetSessionId()
	nowMillis := time.Now().UnixMilli()

	dbAccount, claimed, err := accountManager.claimAccount(accountName, nowMillis)
	if err != nil {
		slog.Error("claim account in mongodb failed", "account", accountName, "error", err)
		accountManager.sendAccountLoginFail(sessionID, clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE, "账号服务繁忙，请稍后重试")
		accountActor.Close()
		return &rpcpb.AccountLoginAnswer{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE}, nil
	}

	if !claimed {
		accountManager.handleClaimConflict(accountName, dbAccount, nowMillis)
		accountManager.sendAccountLoginFail(sessionID, clientpb.ErrorCode_LOGIN_ALREADY_LOGIN, "账号已在其他设备登录，已触发踢出，请重新登录")
		accountActor.Close()
		return &rpcpb.AccountLoginAnswer{Code: clientpb.ErrorCode_LOGIN_ALREADY_LOGIN}, nil
	}

	accountActor.State.Account = accountName
	accountActor.State.SessionID = sessionID
	accountActor.State.PlayerID = dbAccount.PlayerID
	accountActor.State.ClaimedInDB = true

	// 注册兜底 OnClose 钩子：确保先保存 PlayerActor 数据，再释放 db_account 占位
	accountActor.OnClose(func() {
		if accountActor.State.PlayerID > 0 {
			if logoutErr := accountManager.playerService.RequestPlayerLogout(accountActor.State.PlayerID, "account_closed"); logoutErr != nil {
				slog.Warn("logout player during account close failed", "playerId", accountActor.State.PlayerID, "error", logoutErr)
			}
			accountActor.State.PlayerID = 0
		}
		if accountActor.State.ClaimedInDB {
			if releaseErr := accountManager.releaseAccount(accountActor.State.Account); releaseErr != nil {
				slog.Error("release account in mongodb failed", "account", accountActor.State.Account, "error", releaseErr)
			}
			accountActor.State.ClaimedInDB = false
		}
	})

	// 绑定会话上的账号信息并回复登录成功
	accountManager.sessionService.NotifyBindAccount(sessionID, accountName, 0)
	accountManager.sessionService.NotifySendProto(
		sessionID,
		clientpb.MsgId_ACCOUNT_LOGIN_RESP,
		&clientpb.AccountLoginResp{
			Code:    clientpb.ErrorCode_ERROR_CODE_OK,
			Account: accountName,
		},
	)

	slog.Info("account login claimed successfully", "account", accountName, "sessionId", sessionID, "gameNodeId", accountManager.selfGameNodeID)
	return &rpcpb.AccountLoginAnswer{Code: clientpb.ErrorCode_ERROR_CODE_OK}, nil
}

// 功能：在 AccountActor 邮箱内分发客户端上行请求（归属 AccountActor 的请求本层执行，其余校验已登录后转发至 PlayerActor）
func (accountManager *AccountManager) HandleAccountClientMsg(
	accountActor *accountactor.AccountActor,
	ask *rpcpb.AccountClientMsgAsk,
) (*rpcpb.AccountClientMsgAnswer, error) {
	if ask.GetSessionId() != accountActor.State.SessionID {
		return &rpcpb.AccountClientMsgAnswer{}, nil
	}
	msgID := clientpb.MsgId(ask.GetMsgId())
	if network.Dispatch(accountManager.dispatcher, accountActor, msgID, ask.GetBody()) {
		return &rpcpb.AccountClientMsgAnswer{}, nil
	}
	if accountActor.State.PlayerID <= 0 {
		slog.Warn("reject player request before player login",
			"account", accountActor.State.Account,
			"sessionId", accountActor.State.SessionID,
			"msgId", msgID.String(),
		)
		return &rpcpb.AccountClientMsgAnswer{}, nil
	}
	accountManager.playerService.NotifyPlayerClientMsg(
		accountActor.State.PlayerID,
		accountActor.State.SessionID,
		ask.GetMsgId(),
		ask.GetSeq(),
		ask.GetBody(),
	)
	return &rpcpb.AccountClientMsgAnswer{}, nil
}

// 功能：在 AccountActor 邮箱内处理固定 1 服区服列表请求
func (accountManager *AccountManager) HandleSectorList(accountActor *accountactor.AccountActor) {
	globalCfg := config.Global()
	accountManager.sessionService.NotifySendProto(
		accountActor.State.SessionID,
		clientpb.MsgId_SECTOR_LIST_RESP,
		&clientpb.SectorListResp{
			Code: clientpb.ErrorCode_ERROR_CODE_OK,
			Sectors: []*clientpb.SectorInfo{
				{
					SectorId: globalCfg.DefaultSectorId,
					Name:     globalCfg.DefaultSectorName,
					Status:   1,
				},
			},
		},
	)
}

// 功能：在 AccountActor 邮箱内进入固定 1 服，查找或分配角色 ID 并创建初始化 PlayerActor
func (accountManager *AccountManager) HandlePlayerLogin(
	accountActor *accountactor.AccountActor,
	request *clientpb.PlayerLoginReq,
) {
	defaultSectorID := config.Global().DefaultSectorId
	if request.GetSectorId() != defaultSectorID {
		accountManager.sessionService.NotifySendProto(
			accountActor.State.SessionID,
			clientpb.MsgId_PLAYER_LOGIN_RESP,
			&clientpb.PlayerLoginResp{Code: clientpb.ErrorCode_LOGIN_SECTOR_NOT_FOUND},
		)
		return
	}

	// 查找或分配 1 服唯一角色 ID
	playerID := accountActor.State.PlayerID
	if playerID <= 0 {
		existingPlayer, err := mongo.Db.DbPlayer.FindFirst(bson.M{
			"account":   accountActor.State.Account,
			"sector_id": defaultSectorID,
		})
		if err != nil {
			slog.Error("find player by account failed", "account", accountActor.State.Account, "error", err)
			accountManager.sessionService.NotifySendProto(
				accountActor.State.SessionID,
				clientpb.MsgId_PLAYER_LOGIN_RESP,
				&clientpb.PlayerLoginResp{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE},
			)
			return
		}
		if existingPlayer != nil {
			playerID = existingPlayer.PlayerID
		} else {
			newPlayerID, allocateErr := accountManager.idService.NextPlayerID()
			if allocateErr != nil {
				slog.Error("allocate playerId failed", "account", accountActor.State.Account, "error", allocateErr)
				accountManager.sessionService.NotifySendProto(
					accountActor.State.SessionID,
					clientpb.MsgId_PLAYER_LOGIN_RESP,
					&clientpb.PlayerLoginResp{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE},
				)
				return
			}
			playerID = newPlayerID
		}
		accountActor.State.PlayerID = playerID
		_, _ = mongo.Db.DbAccount.UpdateOne(
			bson.M{"_id": accountActor.State.Account},
			bson.M{"$set": bson.M{"player_id": playerID}},
		)
	}

	// 先在 Session 上绑定 playerId，再同步回复 PlayerLoginResp，并启动 PlayerActor 完成初始化与重连检查
	accountManager.sessionService.NotifyBindAccount(accountActor.State.SessionID, accountActor.State.Account, playerID)
	accountManager.sessionService.NotifySendProto(
		accountActor.State.SessionID,
		clientpb.MsgId_PLAYER_LOGIN_RESP,
		&clientpb.PlayerLoginResp{
			Code:     clientpb.ErrorCode_ERROR_CODE_OK,
			PlayerId: playerID,
		},
	)

	if _, err := accountManager.playerService.RequestPlayerLogin(playerID, accountActor.State.Account, accountActor.State.SessionID, defaultSectorID); err != nil {
		slog.Error("spawn PlayerActor failed", "account", accountActor.State.Account, "playerId", playerID, "error", err)
	}
}

// 功能：处理同服或跨服账号互踢（先关闭 PlayerActor 刷盘、释放 DB 占位，再踢断旧连接并销毁 AccountActor）
func (accountManager *AccountManager) HandleAccountKick(
	accountActor *accountactor.AccountActor,
	ask *rpcpb.AccountKickAsk,
) (*rpcpb.AccountKickAnswer, error) {
	slog.Info("kicking local account actor",
		"account", accountActor.State.Account,
		"sessionId", accountActor.State.SessionID,
		"reason", ask.GetReason().String(),
	)

	// 1. 先同步登出 PlayerActor，确保玩家脏数据刷入 MongoDB 且排队/在房状态处理完毕
	if accountActor.State.PlayerID > 0 {
		if err := accountManager.playerService.RequestPlayerLogout(accountActor.State.PlayerID, "account_kicked"); err != nil {
			slog.Warn("logout player during account kick failed", "playerId", accountActor.State.PlayerID, "error", err)
		}
		accountActor.State.PlayerID = 0
	}

	// 2. 立即释放 db_account 占位，确保客户端重试登录时无释放竞态
	if accountActor.State.ClaimedInDB {
		if err := accountManager.releaseAccount(accountActor.State.Account); err != nil {
			slog.Error("release account during kick failed", "account", accountActor.State.Account, "error", err)
		}
		accountActor.State.ClaimedInDB = false
	}

	// 3. 向旧会话下发 AccountLogoutPush 并关闭旧连接
	if accountActor.State.SessionID > 0 {
		accountManager.sessionService.NotifyKickClose(accountActor.State.SessionID, ask.GetReason(), ask.GetMessage())
	}

	accountActor.Close()
	return &rpcpb.AccountKickAnswer{Kicked: true}, nil
}

// 功能：底层会话断开时同步下线 PlayerActor 并释放账号占位
func (accountManager *AccountManager) HandleAccountSessionClosed(
	accountActor *accountactor.AccountActor,
	ask *rpcpb.AccountSessionClosedAsk,
) (*rpcpb.AccountSessionClosedAnswer, error) {
	if ask.GetSessionId() != accountActor.State.SessionID {
		return &rpcpb.AccountSessionClosedAnswer{}, nil
	}
	slog.Info("account session closed, releasing account", "account", accountActor.State.Account, "sessionId", ask.GetSessionId())
	if accountActor.State.PlayerID > 0 {
		_ = accountManager.playerService.RequestPlayerLogout(accountActor.State.PlayerID, "session_disconnected")
		accountActor.State.PlayerID = 0
	}
	if accountActor.State.ClaimedInDB {
		_ = accountManager.releaseAccount(accountActor.State.Account)
		accountActor.State.ClaimedInDB = false
	}
	accountActor.Close()
	return &rpcpb.AccountSessionClosedAnswer{}, nil
}

// 功能：停服时先保存玩家主档，再释放 db_account 占位并关闭 AccountActor
func (accountManager *AccountManager) HandleAccountShutdown(
	accountActor *accountactor.AccountActor,
) (*rpcpb.AccountShutdownAnswer, error) {
	if accountActor.State.PlayerID > 0 {
		_ = accountManager.playerService.RequestPlayerLogout(accountActor.State.PlayerID, "server_shutdown")
		accountActor.State.PlayerID = 0
	}
	if accountActor.State.ClaimedInDB {
		_ = accountManager.releaseAccount(accountActor.State.Account)
		accountActor.State.ClaimedInDB = false
	}
	accountActor.Close()
	return &rpcpb.AccountShutdownAnswer{}, nil
}

func (accountManager *AccountManager) claimAccount(accountName string, nowMillis int64) (*db.DbAccount, bool, error) {
	// 1. 尝试原子抢占已存在且空闲（game_node_id == 0）的账号记录
	updatedAccount, err := mongo.Db.DbAccount.FindOneAndUpdate(
		bson.M{"_id": accountName, "game_node_id": int32(0)},
		bson.M{"$set": bson.M{
			"game_node_id": accountManager.selfGameNodeID,
			"login_at":     nowMillis,
		}},
		false,
	)
	if err != nil {
		return nil, false, err
	}
	if updatedAccount != nil {
		return updatedAccount, true, nil
	}

	// 2. 若文档不存在则尝试原子插入新账号占位
	newDbAccount := &db.DbAccount{
		Account:    accountName,
		GameNodeID: accountManager.selfGameNodeID,
		PlayerID:   0,
		LoginAt:    nowMillis,
	}
	inserted, err := mongo.Db.DbAccount.Insert(newDbAccount)
	if err != nil {
		return nil, false, err
	}
	if inserted {
		return newDbAccount, true, nil
	}

	// 3. 主键冲突说明文档存在且 game_node_id != 0，读取最新占用信息供跨服互踢使用
	existingAccount, err := mongo.Db.DbAccount.FindOne(accountName)
	if err != nil {
		return nil, false, err
	}
	return existingAccount, false, nil
}

func (accountManager *AccountManager) clearStaleAccount(accountName string, expectedNodeID int32, expectedLoginAt int64) (bool, error) {
	modifiedCount, err := mongo.Db.DbAccount.UpdateOne(
		bson.M{
			"_id":          accountName,
			"game_node_id": expectedNodeID,
			"login_at":     expectedLoginAt,
		},
		bson.M{"$set": bson.M{"game_node_id": int32(0)}},
	)
	if err != nil {
		return false, err
	}
	return modifiedCount > 0, nil
}

func (accountManager *AccountManager) releaseAccount(accountName string) error {
	_, err := mongo.Db.DbAccount.UpdateOne(
		bson.M{"_id": accountName, "game_node_id": accountManager.selfGameNodeID},
		bson.M{"$set": bson.M{"game_node_id": int32(0)}},
	)
	return err
}

func (accountManager *AccountManager) handleClaimConflict(
	accountName string,
	existingAccount *db.DbAccount,
	nowMillis int64,
) {
	if existingAccount == nil || existingAccount.GameNodeID <= 0 {
		return
	}

	staleExpireMs := int64(config.Global().StaleAccountExpireSec) * 1000
	if staleExpireMs <= 0 {
		staleExpireMs = 60_000
	}

	// 若占用记录指向本节点但本地并无 AccountActor（说明本节点曾异常崩溃重启），原子清理过期占位
	if existingAccount.GameNodeID == accountManager.selfGameNodeID {
		if existingAccount.LoginAt < accountManager.selfStartInstant || (nowMillis-existingAccount.LoginAt) > staleExpireMs {
			cleared, err := accountManager.clearStaleAccount(accountName, existingAccount.GameNodeID, existingAccount.LoginAt)
			slog.Warn("cleared stale self-node account lock", "account", accountName, "cleared", cleared, "error", err)
		}
		return
	}

	// 跨服互踢目标 Game 节点
	kickAnswer, err := rpc.CallGame(existingAccount.GameNodeID, rpcpb.GameRpcServiceClient.KickAccount, &rpcpb.GameKickAccountAsk{
		Account: accountName,
		Reason:  clientpb.LogoutReason_LOGOUT_OTHER_LOGIN,
		Message: "您的账号已在其他设备登录",
	})
	if err == nil {
		if !kickAnswer.GetKicked() {
			// 目标节点在线但本地已无该 AccountActor（异常残留占位），直接原子清理
			_, _ = accountManager.clearStaleAccount(accountName, existingAccount.GameNodeID, existingAccount.LoginAt)
		}
		return
	}

	slog.Warn("cross-node kick rpc failed",
		"account", accountName,
		"targetGameNodeId", existingAccount.GameNodeID,
		"error", err,
	)

	// 目标 Game 失联且 loginAt 物理时间超过 1 分钟，原子清空过期占位以便重试成功
	if (nowMillis - existingAccount.LoginAt) > staleExpireMs {
		cleared, clearErr := accountManager.clearStaleAccount(accountName, existingAccount.GameNodeID, existingAccount.LoginAt)
		slog.Warn("cleared unreachable node stale account lock",
			"account", accountName,
			"targetGameNodeId", existingAccount.GameNodeID,
			"cleared", cleared,
			"error", clearErr,
		)
	}
}

func (accountManager *AccountManager) sendAccountLoginFail(sessionID int64, errorCode clientpb.ErrorCode, message string) {
	accountManager.sessionService.NotifySendProto(
		sessionID,
		clientpb.MsgId_ACCOUNT_FAIL_PUSH,
		&clientpb.AccountFailPush{
			Code:    errorCode,
			Message: message,
		},
	)
	accountManager.sessionService.NotifySendProto(
		sessionID,
		clientpb.MsgId_ACCOUNT_LOGIN_RESP,
		&clientpb.AccountLoginResp{
			Code: errorCode,
		},
	)
}
