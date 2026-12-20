package account

import (
	"errors"
	"strings"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	accountactor "simplegoactor/server/game/modules/account/actor"
	"simplegoactor/server/game/modules/account/manager"
	"simplegoactor/server/game/modules/session"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

// AccountService 账号领域对外唯一服务入口（同时实现 session/manager.SessionEventListener）
type AccountService struct {
	sessionService *session.SessionService `inject:""`
	accountManager *manager.AccountManager `inject:""`
}

// Name 返回服务名称
func (accountService *AccountService) Name() string {
	return "AccountService"
}

// Order 返回账号服务启动优先级（在 Player 之后启动、在 Session 之后停服释放占位）
func (accountService *AccountService) Order() int {
	return di.OrderAccount
}

// Init 无阻塞初始化
func (accountService *AccountService) Init() error {
	return nil
}

// Start 账号服务就绪
func (accountService *AccountService) Start() error {
	return nil
}

// Stop 优雅关闭全部在线账号（先保存玩家数据再释放 MongoDB 占位）
func (accountService *AccountService) Stop() error {
	return actor.FinalizeProto[accountactor.AccountActorID](
		&rpcpb.AccountShutdownAsk{},
	)
}

// 功能：在 SessionActor 邮箱内同步调用 AccountActor 完成账号登录占位（零野生协程，严格遵循 Call/Post 模型）
func (accountService *AccountService) HandleAccountLoginRequest(
	sessionActor *sessionactor.SessionActor,
	accountLoginReq *clientpb.AccountLoginReq,
) {
	sessionID := sessionActor.State.SessionID
	accountName := strings.TrimSpace(accountLoginReq.GetAccount())
	if accountName == "" || len(accountName) > 64 {
		accountService.sendLoginFail(sessionID, clientpb.ErrorCode_LOGIN_INVALID_ACCOUNT, "账号名称不能为空且不超过 64 字符")
		return
	}
	if sessionActor.State.Account != "" {
		accountService.sendLoginFail(sessionID, clientpb.ErrorCode_LOGIN_ALREADY_LOGIN, "当前连接已登录账号")
		return
	}

	accountLoginAnswer, err := actor.CallProto[*rpcpb.AccountLoginAnswer](
		accountactor.AccountActorID{Account: accountName},
		&rpcpb.AccountLoginAsk{
			Account:   accountName,
			SessionId: sessionID,
		},
	)
	if err != nil {
		accountService.sendLoginFail(sessionID, clientpb.ErrorCode_ERROR_CODE_SERVICE_UNAVAILABLE, "账号服务繁忙，请稍后重试")
		return
	}
	if accountLoginAnswer.GetCode() != clientpb.ErrorCode_ERROR_CODE_OK {
		failMessage := "账号登录失败，请稍后重试"
		if accountLoginAnswer.GetCode() == clientpb.ErrorCode_LOGIN_ALREADY_LOGIN {
			failMessage = "账号已在其他设备登录，已触发踢出，请重新登录"
		}
		accountService.sendLoginFail(sessionID, accountLoginAnswer.GetCode(), failMessage)
		return
	}

	// 在当前 SessionActor 邮箱内直接绑定账号，确保后续上行消息无竞态窗口
	sessionActor.State.Account = accountName
	accountService.sessionService.NotifySendProto(
		sessionID,
		clientpb.MsgId_ACCOUNT_LOGIN_RESP,
		&clientpb.AccountLoginResp{
			Code:    clientpb.ErrorCode_ERROR_CODE_OK,
			Account: accountName,
		},
	)
}

func (accountService *AccountService) sendLoginFail(sessionID int64, code clientpb.ErrorCode, message string) {
	accountService.sessionService.NotifySendProto(
		sessionID,
		clientpb.MsgId_ACCOUNT_FAIL_PUSH,
		&clientpb.AccountFailPush{
			Code:    code,
			Message: message,
		},
	)
	accountService.sessionService.NotifySendProto(
		sessionID,
		clientpb.MsgId_ACCOUNT_LOGIN_RESP,
		&clientpb.AccountLoginResp{Code: code},
	)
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
	_ = actor.PostProto(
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
func (accountService *AccountService) HandleAccountClientMsg(
	accountActor *accountactor.AccountActor,
	accountClientMsgAsk *rpcpb.AccountClientMsgAsk,
) (*rpcpb.AccountClientMsgAnswer, error) {
	return accountService.accountManager.HandleAccountClientMsg(accountActor, accountClientMsgAsk)
}

// 功能：在 AccountActor 邮箱内处理区服列表查询
func (accountService *AccountService) HandleSectorList(accountActor *accountactor.AccountActor) {
	accountService.accountManager.HandleSectorList(accountActor)
}

// 功能：在 AccountActor 邮箱内处理 1 服角色登录
func (accountService *AccountService) HandlePlayerLogin(
	accountActor *accountactor.AccountActor,
	playerLoginReq *clientpb.PlayerLoginReq,
) {
	accountService.accountManager.HandlePlayerLogin(accountActor, playerLoginReq)
}

// 功能：通知 AccountActor 对应会话已断开
func (accountService *AccountService) NotifySessionClosed(sessionID int64, accountName string) {
	if accountName == "" {
		return
	}
	_ = actor.PostProto(
		accountactor.AccountActorID{Account: accountName},
		&rpcpb.AccountSessionClosedAsk{SessionId: sessionID},
	)
}

// 功能：同步执行同服或跨服账号互踢
func (accountService *AccountService) RequestKickAccount(
	gameKickAccountAsk *rpcpb.GameKickAccountAsk,
) (*rpcpb.GameKickAccountAnswer, error) {
	kickAnswer, err := actor.CallProto[*rpcpb.AccountKickAnswer](
		accountactor.AccountActorID{Account: gameKickAccountAsk.GetAccount()},
		&rpcpb.AccountKickAsk{
			Reason:  gameKickAccountAsk.GetReason(),
			Message: gameKickAccountAsk.GetMessage(),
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

// 功能：Actor 邮箱内同步处理账号登录占位（支持同服重入自动互踢）
func (accountService *AccountService) HandleAccountLogin(
	accountActor *accountactor.AccountActor,
	accountLoginAsk *rpcpb.AccountLoginAsk,
	spawning bool,
) (*rpcpb.AccountLoginAnswer, error) {
	return accountService.accountManager.HandleAccountLogin(accountActor, accountLoginAsk, spawning)
}

// 功能：Actor 邮箱内同步处理账号互踢
func (accountService *AccountService) HandleAccountKick(
	accountActor *accountactor.AccountActor,
	accountKickAsk *rpcpb.AccountKickAsk,
) (*rpcpb.AccountKickAnswer, error) {
	return accountService.accountManager.HandleAccountKick(accountActor, accountKickAsk)
}

// 功能：Actor 邮箱内同步处理会话断开
func (accountService *AccountService) HandleAccountSessionClosed(
	accountActor *accountactor.AccountActor,
	accountSessionClosedAsk *rpcpb.AccountSessionClosedAsk,
) (*rpcpb.AccountSessionClosedAnswer, error) {
	return accountService.accountManager.HandleAccountSessionClosed(accountActor, accountSessionClosedAsk)
}

// 功能：Actor 邮箱内同步处理停服关闭
func (accountService *AccountService) HandleAccountShutdown(accountActor *accountactor.AccountActor) (*rpcpb.AccountShutdownAnswer, error) {
	return accountService.accountManager.HandleAccountShutdown(accountActor)
}
