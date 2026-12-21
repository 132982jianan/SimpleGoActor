package account

import (
	"strings"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	accountactor "simplegoactor/server/game/modules/account/actor"
	"simplegoactor/server/game/modules/account/manager"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/session"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

/*
账号认证与跨服互踢领域对外唯一服务入口 同时实现 sessionmgr.SessionEventListener 接口，由 common/di 自动注入 SessionManager！
*/
type AccountService struct {
	actorManager   *actor.ActorManager     `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	accountManager *manager.AccountManager `inject:""` //执行账号凭证校验、跨服 Token 核验与踢号逻辑
	sessionService *session.SessionService `inject:""` //向在线客户端 Session 下发加密协议帧或执行强制断线
}

/*
功能: Name 返回当前生命周期服务名称用于日志与停服追踪
*/
func (accountService *AccountService) Name() string { return "AccountService" }

/*
功能: Order 返回当前服务在 Lifecycle 中的启动优先级顺序
*/
func (accountService *AccountService) Order() int { return di.OrderAccount }

/*
功能: Init 初始化当前服务的运行期内部数据结构与前置状态
*/
func (accountService *AccountService) Init() error { return nil }

/*
功能: Start 启动当前服务的后台协程、监听端口或定时任务
*/
func (accountService *AccountService) Start() error { return nil }

/*
功能: Stop 优雅停止当前服务并释放网络连接、定时任务与 Actor 资源
*/
func (accountService *AccountService) Stop() error {
	return actor.FinalizeProtoWith[accountactor.AccountActorID](accountService.actorManager, &rpcpb.AccountShutdownAsk{})
}

// ==================== 实现 sessionmgr.SessionEventListener ====================

/*
功能: NotifySessionClosed 通知账号与玩家领域指定 WebSocket 会话已断开连接
*/
func (accountService *AccountService) NotifySessionClosed(sessionID int64, account string, playerID int64) {
	if account != "" {
		_ = accountService.actorManager.PostProto(accountactor.AccountActorID{Account: account}, &rpcpb.AccountSessionClosedAsk{
			SessionId: sessionID,
		})
		return
	}
	if playerID > 0 {
		_, _ = actor.CallProtoWith[*rpcpb.PlayerOfflineAnswer](
			accountService.actorManager,
			playeractor.PlayerActorID{PlayerID: playerID},
			&rpcpb.PlayerOfflineAsk{SessionId: sessionID, Reason: "session_closed"},
		)
	}
}

/*
功能: NotifyPlayerClientMsg 将已认证会话收到的业务上行消息转发至对应 PlayerActor 邮箱
*/
func (accountService *AccountService) NotifyPlayerClientMsg(playerID int64, sessionID int64, msgID int32, seq int32, body []byte) {
	_ = accountService.actorManager.PostProto(
		playeractor.PlayerActorID{PlayerID: playerID},
		&rpcpb.PlayerClientMsgAsk{
			SessionId: sessionID,
			MsgId:     msgID,
			Seq:       seq,
			Body:      body,
		},
	)
}

// ==================== 客户端登录与跨服互踢 ====================

/*
功能: HandlePlayerLoginRequest 处理客户端直连登录请求（常规/创角/切服一次性 transferToken 登录）
*/
func (accountService *AccountService) HandlePlayerLoginRequest(sessionActor *sessionactor.SessionActor, req *clientpb.PlayerLoginReq) {
	accountName := strings.TrimSpace(req.GetAccount())
	if accountName == "" && strings.TrimSpace(req.GetTransferToken()) == "" {
		accountService.sessionService.NotifySendProto(sessionActor.State.SessionID, clientpb.MsgId_PLAYER_LOGIN_RESP, &clientpb.PlayerLoginResp{
			Code: clientpb.ErrorCode_LOGIN_INVALID_ACCOUNT,
		})
		return
	}
	actorKey := accountName
	if actorKey == "" {
		actorKey = "tok:" + req.GetTransferToken()
	}
	_ = accountService.actorManager.PostProto(accountactor.AccountActorID{Account: actorKey}, &rpcpb.AccountLoginInternalAsk{
		SessionId:     sessionActor.State.SessionID,
		Account:       accountName,
		HomeSectorId:  req.GetHomeSectorId(),
		TransferToken: req.GetTransferToken(),
		Nickname:      req.GetNickname(),
	})
}

/*
功能: RequestKickAccount 跨服互踢入口（GameRpc.KickAccount 调用）
*/
func (accountService *AccountService) RequestKickAccount(account string, reason string) bool {
	if strings.TrimSpace(account) == "" {
		return true
	}
	ans, err := actor.CallProtoWith[*rpcpb.AccountKickInternalAnswer](accountService.actorManager, accountactor.AccountActorID{Account: account}, &rpcpb.AccountKickInternalAsk{
		Reason: reason,
	})
	return err == nil && ans != nil && ans.GetOk()
}

// ==================== ActorHandler 路由回调 ====================

/*
功能: HandleAccountLogin 在 AccountActor 邮箱内串行校验登录凭证、跨服 Token 并加载玩家入服
*/
func (accountService *AccountService) HandleAccountLogin(a *accountactor.AccountActor, ask *rpcpb.AccountLoginInternalAsk) (*rpcpb.AccountLoginInternalAnswer, error) {
	return accountService.accountManager.HandleAccountLogin(a, ask)
}

/*
功能: HandleAccountKick 处理账号顶号或跨服踢下线指令并通知当前玩家下线
*/
func (accountService *AccountService) HandleAccountKick(a *accountactor.AccountActor, ask *rpcpb.AccountKickInternalAsk) (*rpcpb.AccountKickInternalAnswer, error) {
	return accountService.accountManager.HandleAccountKick(a, ask)
}

/*
功能: HandleSessionClosed 处理 WebSocket 连接断开通知并触发账号与玩家离线流程
*/
func (accountService *AccountService) HandleSessionClosed(a *accountactor.AccountActor, ask *rpcpb.AccountSessionClosedAsk) (*rpcpb.AccountSessionClosedAnswer, error) {
	return accountService.accountManager.HandleSessionClosed(a, ask)
}

/*
功能: HandleAccountShutdown 优雅停服时释放账号在线声明并关闭 AccountActor
*/
func (accountService *AccountService) HandleAccountShutdown(accountActor *accountactor.AccountActor, _ *rpcpb.AccountShutdownAsk) (*rpcpb.AccountShutdownAnswer, error) {
	return accountService.accountManager.HandleAccountShutdown(accountActor)
}
