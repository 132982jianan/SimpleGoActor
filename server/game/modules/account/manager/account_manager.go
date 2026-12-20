package manager

import (
	"context"
	"log/slog"
	"time"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	accountactor "simplegoactor/server/game/modules/account/actor"
	"simplegoactor/server/game/modules/network"
	"simplegoactor/server/game/modules/player"
	"simplegoactor/server/game/modules/session"
)

const fixedSectorID int32 = 1

// AccountManager 负责在 AccountActor 邮箱内串行处理账号原子占位、跨服互踢、1服选服与下线释放
type AccountManager struct {
	selfGameNodeID   int32
	selfStartInstant int64
	gomokuConfig     config.GomokuConfig
	dispatcher       *network.ClientMsgDispatcher
	accountRepo      *db.AccountRepository
	playerRepo       *db.PlayerRepository
	idService        *db.IDService
	sessionService   *session.SessionService
	playerService    *player.PlayerService
}

// NewAccountManager 创建账号领域管理器
func NewAccountManager(
	selfGameNodeID int32,
	selfStartInstant int64,
	gomokuConfig config.GomokuConfig,
	dispatcher *network.ClientMsgDispatcher,
	accountRepo *db.AccountRepository,
	playerRepo *db.PlayerRepository,
	idService *db.IDService,
	sessionService *session.SessionService,
	playerService *player.PlayerService,
) *AccountManager {
	return &AccountManager{
		selfGameNodeID:   selfGameNodeID,
		selfStartInstant: selfStartInstant,
		gomokuConfig:     gomokuConfig,
		dispatcher:       dispatcher,
		accountRepo:      accountRepo,
		playerRepo:       playerRepo,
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
	ctx := accountActor.Context()
	accountName := ask.GetAccount()
	sessionID := ask.GetSessionId()
	nowMillis := time.Now().UnixMilli()

	accountDoc, claimed, err := accountManager.accountRepo.ClaimAccount(ctx, accountName, accountManager.selfGameNodeID, nowMillis)
	if err != nil {
		slog.Error("claim account in mongodb failed", "account", accountName, "error", err)
		accountManager.sendAccountLoginFail(sessionID, clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE, "账号服务繁忙，请稍后重试")
		accountActor.Close()
		return &rpcpb.AccountLoginAnswer{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE}, nil
	}

	if !claimed {
		accountManager.handleClaimConflict(ctx, accountName, accountDoc, nowMillis)
		accountManager.sendAccountLoginFail(sessionID, clientpb.ErrorCode_LOGIN_ALREADY_LOGIN, "账号已在其他设备登录，已触发踢出，请重新登录")
		accountActor.Close()
		return &rpcpb.AccountLoginAnswer{Code: clientpb.ErrorCode_LOGIN_ALREADY_LOGIN}, nil
	}

	accountActor.State.Account = accountName
	accountActor.State.SessionID = sessionID
	accountActor.State.PlayerID = accountDoc.PlayerID
	accountActor.State.ClaimedInDB = true

	// 注册兜底 OnClose 钩子：确保先保存 PlayerActor 数据，再释放 db_account 占位
	accountActor.OnClose(func(closeCtx context.Context) {
		if accountActor.State.PlayerID > 0 {
			if logoutErr := accountManager.playerService.RequestPlayerLogout(closeCtx, accountActor.State.PlayerID, "account_closed"); logoutErr != nil {
				slog.Warn("logout player during account close failed", "playerId", accountActor.State.PlayerID, "error", logoutErr)
			}
			accountActor.State.PlayerID = 0
		}
		if accountActor.State.ClaimedInDB {
			if releaseErr := accountManager.accountRepo.ReleaseAccount(closeCtx, accountActor.State.Account, accountManager.selfGameNodeID); releaseErr != nil {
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
	accountManager.sessionService.NotifySendProto(
		accountActor.State.SessionID,
		clientpb.MsgId_SECTOR_LIST_RESP,
		&clientpb.SectorListResp{
			Code: clientpb.ErrorCode_ERROR_CODE_OK,
			Sectors: []*clientpb.SectorInfo{
				{
					SectorId: fixedSectorID,
					Name:     "经典五子棋 1服",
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
	ctx := accountActor.Context()
	if request.GetSectorId() != fixedSectorID {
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
		existingPlayerDoc, err := accountManager.playerRepo.FindByAccountAndSector(ctx, accountActor.State.Account, fixedSectorID)
		if err != nil {
			slog.Error("find player by account failed", "account", accountActor.State.Account, "error", err)
			accountManager.sessionService.NotifySendProto(
				accountActor.State.SessionID,
				clientpb.MsgId_PLAYER_LOGIN_RESP,
				&clientpb.PlayerLoginResp{Code: clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE},
			)
			return
		}
		if existingPlayerDoc != nil {
			playerID = existingPlayerDoc.PlayerID
		} else {
			newPlayerID, allocateErr := accountManager.idService.NextPlayerID(ctx)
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
		_ = accountManager.accountRepo.BindPlayerID(ctx, accountActor.State.Account, playerID)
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

	if _, err := accountManager.playerService.RequestPlayerLogin(ctx, playerID, accountActor.State.Account, accountActor.State.SessionID, fixedSectorID); err != nil {
		slog.Error("spawn PlayerActor failed", "account", accountActor.State.Account, "playerId", playerID, "error", err)
	}
}

// 功能：处理同服或跨服账号互踢（先关闭 PlayerActor 刷盘、释放 DB 占位，再踢断旧连接并销毁 AccountActor）
func (accountManager *AccountManager) HandleAccountKick(
	accountActor *accountactor.AccountActor,
	ask *rpcpb.AccountKickAsk,
) (*rpcpb.AccountKickAnswer, error) {
	ctx := accountActor.Context()
	slog.Info("kicking local account actor",
		"account", accountActor.State.Account,
		"sessionId", accountActor.State.SessionID,
		"reason", ask.GetReason().String(),
	)

	// 1. 先同步登出 PlayerActor，确保玩家脏数据刷入 MongoDB 且排队/在房状态处理完毕
	if accountActor.State.PlayerID > 0 {
		if err := accountManager.playerService.RequestPlayerLogout(ctx, accountActor.State.PlayerID, "account_kicked"); err != nil {
			slog.Warn("logout player during account kick failed", "playerId", accountActor.State.PlayerID, "error", err)
		}
		accountActor.State.PlayerID = 0
	}

	// 2. 立即释放 db_account 占位，确保客户端重试登录时无释放竞态
	if accountActor.State.ClaimedInDB {
		if err := accountManager.accountRepo.ReleaseAccount(ctx, accountActor.State.Account, accountManager.selfGameNodeID); err != nil {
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
	ctx := accountActor.Context()
	slog.Info("account session closed, releasing account", "account", accountActor.State.Account, "sessionId", ask.GetSessionId())
	if accountActor.State.PlayerID > 0 {
		_ = accountManager.playerService.RequestPlayerLogout(ctx, accountActor.State.PlayerID, "session_disconnected")
		accountActor.State.PlayerID = 0
	}
	if accountActor.State.ClaimedInDB {
		_ = accountManager.accountRepo.ReleaseAccount(ctx, accountActor.State.Account, accountManager.selfGameNodeID)
		accountActor.State.ClaimedInDB = false
	}
	accountActor.Close()
	return &rpcpb.AccountSessionClosedAnswer{}, nil
}

// 功能：停服时先保存玩家主档，再释放 db_account 占位并关闭 AccountActor
func (accountManager *AccountManager) HandleAccountShutdown(
	accountActor *accountactor.AccountActor,
) (*rpcpb.AccountShutdownAnswer, error) {
	ctx := accountActor.Context()
	if accountActor.State.PlayerID > 0 {
		_ = accountManager.playerService.RequestPlayerLogout(ctx, accountActor.State.PlayerID, "server_shutdown")
		accountActor.State.PlayerID = 0
	}
	if accountActor.State.ClaimedInDB {
		_ = accountManager.accountRepo.ReleaseAccount(ctx, accountActor.State.Account, accountManager.selfGameNodeID)
		accountActor.State.ClaimedInDB = false
	}
	accountActor.Close()
	return &rpcpb.AccountShutdownAnswer{}, nil
}

func (accountManager *AccountManager) handleClaimConflict(
	ctx context.Context,
	accountName string,
	existingDoc *db.AccountDoc,
	nowMillis int64,
) {
	if existingDoc == nil || existingDoc.GameNodeID <= 0 {
		return
	}

	staleExpireMs := int64(accountManager.gomokuConfig.StaleAccountExpireSec) * 1000
	if staleExpireMs <= 0 {
		staleExpireMs = 60_000
	}

	// 若占用记录指向本节点但本地并无 AccountActor（说明本节点曾异常崩溃重启），原子清理过期占位
	if existingDoc.GameNodeID == accountManager.selfGameNodeID {
		if existingDoc.LoginAt < accountManager.selfStartInstant || (nowMillis-existingDoc.LoginAt) > staleExpireMs {
			cleared, err := accountManager.accountRepo.ClearStaleAccount(ctx, accountName, existingDoc.GameNodeID, existingDoc.LoginAt)
			slog.Warn("cleared stale self-node account lock", "account", accountName, "cleared", cleared, "error", err)
		}
		return
	}

	// 跨服互踢目标 Game 节点
	kickAnswer, err := rpc.CallGame(existingDoc.GameNodeID, rpcpb.GameRpcServiceClient.KickAccount, &rpcpb.GameKickAccountAsk{
		Account: accountName,
		Reason:  clientpb.LogoutReason_LOGOUT_OTHER_LOGIN,
		Message: "您的账号已在其他设备登录",
	})
	if err == nil {
		if !kickAnswer.GetKicked() {
			// 目标节点在线但本地已无该 AccountActor（异常残留占位），直接原子清理
			_, _ = accountManager.accountRepo.ClearStaleAccount(ctx, accountName, existingDoc.GameNodeID, existingDoc.LoginAt)
		}
		return
	}

	slog.Warn("cross-node kick rpc failed",
		"account", accountName,
		"targetGameNodeId", existingDoc.GameNodeID,
		"error", err,
	)

	// 目标 Game 失联且 loginAt 物理时间超过 1 分钟，原子清空过期占位以便重试成功
	if (nowMillis - existingDoc.LoginAt) > staleExpireMs {
		cleared, clearErr := accountManager.accountRepo.ClearStaleAccount(ctx, accountName, existingDoc.GameNodeID, existingDoc.LoginAt)
		slog.Warn("cleared unreachable node stale account lock",
			"account", accountName,
			"targetGameNodeId", existingDoc.GameNodeID,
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
