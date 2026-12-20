package account

import (
	"context"
	"errors"
	"strings"
	"time"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	accountactor "simplegoactor/server/game/modules/account/actor"
	"simplegoactor/server/game/modules/account/manager"
	"simplegoactor/server/game/modules/network"
	"simplegoactor/server/game/modules/player"
	"simplegoactor/server/game/modules/session"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

// AccountService 账号领域对外唯一服务入口
type AccountService struct {
	actorManager   *actor.ActorManager
	sessionService *session.SessionService
	accountManager *manager.AccountManager
}

// NewAccountService 创建账号领域服务
func NewAccountService(
	selfGameNodeID int32,
	selfStartInstant int64,
	gomokuConfig config.GomokuConfig,
	actorManager *actor.ActorManager,
	dispatcher *network.ClientMsgDispatcher,
	accountRepo *db.AccountRepository,
	playerRepo *db.PlayerRepository,
	idService *db.IDService,
	sessionService *session.SessionService,
	playerService *player.PlayerService,
) *AccountService {
	return &AccountService{
		actorManager:   actorManager,
		sessionService: sessionService,
		accountManager: manager.NewAccountManager(
			selfGameNodeID,
			selfStartInstant,
			gomokuConfig,
			dispatcher,
			accountRepo,
			playerRepo,
			idService,
			sessionService,
			playerService,
		),
	}
}

// Name 返回服务名称
func (accountService *AccountService) Name() string {
	return "AccountService"
}

// Init 无阻塞初始化
func (accountService *AccountService) Init(_ context.Context) error {
	return nil
}

// Start 账号服务就绪
func (accountService *AccountService) Start(_ context.Context) error {
	return nil
}

// Stop 优雅关闭全部在线账号（先保存玩家数据再释放 MongoDB 占位）
func (accountService *AccountService) Stop(ctx context.Context) error {
	stopCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return actor.FinalizeProto[accountactor.AccountActorID](
		stopCtx,
		accountService.actorManager,
		&rpcpb.AccountShutdownAsk{},
	)
}

// 功能：发起账号登录占位；若同服已存在 AccountActor 则立即踢出旧连接并向新连接返回 LoginAlreadyLogin
func (accountService *AccountService) NotifyAccountLogin(sessionID int64, rawAccount string) {
	accountName := strings.TrimSpace(rawAccount)
	if accountName == "" || len(accountName) > 64 {
		accountService.sessionService.NotifySendProto(
			sessionID,
			clientpb.MsgId_ACCOUNT_FAIL_PUSH,
			&clientpb.AccountFailPush{
				Code:    clientpb.ErrorCode_LOGIN_INVALID_ACCOUNT,
				Message: "账号名称不能为空且不超过 64 字符",
			},
		)
		accountService.sessionService.NotifySendProto(
			sessionID,
			clientpb.MsgId_ACCOUNT_LOGIN_RESP,
			&clientpb.AccountLoginResp{Code: clientpb.ErrorCode_LOGIN_INVALID_ACCOUNT},
		)
		return
	}

	// 在独立协程执行，防止阻塞发起调用的 SessionActor 主循环
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		_, err := actor.CallProto[*rpcpb.AccountLoginAnswer](
			ctx,
			accountService.actorManager,
			accountactor.AccountActorID{Account: accountName},
			&rpcpb.AccountLoginAsk{
				Account:   accountName,
				SessionId: sessionID,
			},
		)
		if errors.Is(err, actor.ErrActorAlreadyExists) {
			// 同服已存在 AccountActor：触发踢出旧连接，并向新连接返回 AccountFailPush(LoginAlreadyLogin)
			_, _ = accountService.RequestKickAccount(ctx, &rpcpb.GameKickAccountAsk{
				Account: accountName,
				Reason:  clientpb.LogoutReason_LOGOUT_OTHER_LOGIN,
				Message: "您的账号已在其他设备登录",
			})
			accountService.sessionService.NotifySendProto(
				sessionID,
				clientpb.MsgId_ACCOUNT_FAIL_PUSH,
				&clientpb.AccountFailPush{
					Code:    clientpb.ErrorCode_LOGIN_ALREADY_LOGIN,
					Message: "账号已在其他设备登录，已触发踢出，请重新登录",
				},
			)
			accountService.sessionService.NotifySendProto(
				sessionID,
				clientpb.MsgId_ACCOUNT_LOGIN_RESP,
				&clientpb.AccountLoginResp{Code: clientpb.ErrorCode_LOGIN_ALREADY_LOGIN},
			)
		}
	}()
}

// 功能：在 SessionActor 中受理客户端账号登录请求并触发创建 AccountActor 占位
func (accountService *AccountService) HandleAccountLoginRequest(sessionActor *sessionactor.SessionActor, request *clientpb.AccountLoginReq) {
	accountService.NotifyAccountLogin(sessionActor.State.SessionID, request.GetAccount())
}

// 功能：将客户端上行消息异步投递至对应 AccountActor 邮箱
func (accountService *AccountService) NotifyAccountClientMsg(
	accountName string,
	sessionID int64,
	msgID int32,
	seq int32,
	body []byte,
) {
	if accountName == "" {
		return
	}
	_ = accountService.actorManager.PostProto(
		accountactor.AccountActorID{Account: accountName},
		&rpcpb.AccountClientMsgAsk{
			SessionId: sessionID,
			MsgId:     msgID,
			Seq:       seq,
			Body:      body,
		},
	)
}

// 功能：在 AccountActor 邮箱内路由分发客户端上行请求（本层匹配则执行，否则转发至 PlayerActor）
func (accountService *AccountService) HandleAccountClientMsg(accountActor *accountactor.AccountActor, ask *rpcpb.AccountClientMsgAsk) (*rpcpb.AccountClientMsgAnswer, error) {
	return accountService.accountManager.HandleAccountClientMsg(accountActor, ask)
}

// 功能：在 AccountActor 邮箱内处理区服列表查询
func (accountService *AccountService) HandleSectorList(accountActor *accountactor.AccountActor) {
	accountService.accountManager.HandleSectorList(accountActor)
}

// 功能：在 AccountActor 邮箱内处理 1 服角色登录
func (accountService *AccountService) HandlePlayerLogin(accountActor *accountactor.AccountActor, request *clientpb.PlayerLoginReq) {
	accountService.accountManager.HandlePlayerLogin(accountActor, request)
}

// 功能：通知 AccountActor 对应会话已断开
func (accountService *AccountService) NotifySessionClosed(sessionID int64, accountName string) {
	if accountName == "" {
		return
	}
	_ = accountService.actorManager.PostProto(
		accountactor.AccountActorID{Account: accountName},
		&rpcpb.AccountSessionClosedAsk{SessionId: sessionID},
	)
}

// 功能：同步执行同服或跨服账号互踢
func (accountService *AccountService) RequestKickAccount(
	ctx context.Context,
	ask *rpcpb.GameKickAccountAsk,
) (*rpcpb.GameKickAccountAnswer, error) {
	kickAnswer, err := actor.CallProto[*rpcpb.AccountKickAnswer](
		ctx,
		accountService.actorManager,
		accountactor.AccountActorID{Account: ask.GetAccount()},
		&rpcpb.AccountKickAsk{
			Reason:  ask.GetReason(),
			Message: ask.GetMessage(),
		},
	)
	if errors.Is(err, actor.ErrActorNotFound) {
		return &rpcpb.GameKickAccountAnswer{Kicked: false}, nil
	}
	if err != nil {
		return nil, err
	}
	return &rpcpb.GameKickAccountAnswer{Kicked: kickAnswer.GetKicked()}, nil
}

// 功能：Actor 邮箱内同步处理账号登录占位
func (accountService *AccountService) HandleAccountLogin(accountActor *accountactor.AccountActor, ask *rpcpb.AccountLoginAsk) (*rpcpb.AccountLoginAnswer, error) {
	return accountService.accountManager.HandleAccountLogin(accountActor, ask)
}

// 功能：Actor 邮箱内同步处理账号互踢
func (accountService *AccountService) HandleAccountKick(accountActor *accountactor.AccountActor, ask *rpcpb.AccountKickAsk) (*rpcpb.AccountKickAnswer, error) {
	return accountService.accountManager.HandleAccountKick(accountActor, ask)
}

// 功能：Actor 邮箱内同步处理会话断开
func (accountService *AccountService) HandleAccountSessionClosed(accountActor *accountactor.AccountActor, ask *rpcpb.AccountSessionClosedAsk) (*rpcpb.AccountSessionClosedAnswer, error) {
	return accountService.accountManager.HandleAccountSessionClosed(accountActor, ask)
}

// 功能：Actor 邮箱内同步处理停服关闭
func (accountService *AccountService) HandleAccountShutdown(accountActor *accountactor.AccountActor) (*rpcpb.AccountShutdownAnswer, error) {
	return accountService.accountManager.HandleAccountShutdown(accountActor)
}
