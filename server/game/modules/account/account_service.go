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
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

/*
账号认证与跨服互踢领域对外唯一服务入口 同时实现 sessionmgr.SessionEventListener 接口，由 common/di 自动注入 SessionManager！
*/
type AccountService struct {
	accountManager *manager.AccountManager `inject:""` //执行账号凭证校验、跨服 Token 核验与踢号逻辑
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
	return actor.FinalizeProto[accountactor.AccountActorID](&rpcpb.AccountShutdownAsk{})
}

// ==================== 实现 sessionmgr.SessionEventListener ====================

/*
功能: CallAccountActorSessionClosed 同步调用 AccountActor 或 PlayerActor 处理 WebSocket 会话断开下线
*/
func (accountService *AccountService) CallAccountActorSessionClosed(sessionID int64, accountName string, playerID int64) {
	// 1. 已绑定账号时优先经 AccountActor 串行处理断线与玩家离线
	if accountName != "" {
		_, _ = actor.CallProto[*rpcpb.AccountSessionClosedAnswer](
			accountactor.AccountActorID{Account: accountName},
			&rpcpb.AccountSessionClosedAsk{
				SessionId: sessionID,
			},
		)
		return
	}
	// 2. 未绑定账号但存在角色 ID 时直接通知 PlayerActor 执行离线收口
	if playerID > 0 {
		_, _ = actor.CallProto[*rpcpb.PlayerOfflineAnswer](
			playeractor.PlayerActorID{PlayerID: playerID},
			&rpcpb.PlayerOfflineAsk{SessionId: sessionID, Reason: "session_closed"},
		)
	}
}

/*
功能: PostPlayerActorClientMsg 异步将已认证会话收到的业务上行消息投递至对应 PlayerActor 邮箱
*/
func (accountService *AccountService) PostPlayerActorClientMsg(playerID int64, sessionID int64, msgID int32, seq int32, body []byte) {
	_ = actor.PostProto(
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
func (accountService *AccountService) HandlePlayerLoginRequest(sessionActor *sessionactor.SessionActor, playerLoginReq *clientpb.PlayerLoginReq) {
	accountService.accountManager.HandlePlayerLoginRequest(sessionActor, playerLoginReq)
}

/*
功能: CallAccountActorKick 同步调用 AccountActor 执行跨服互踢驱逐旧会话（GameRpc.KickAccount 调用）
*/
func (accountService *AccountService) CallAccountActorKick(accountName string, reason string) bool {
	if strings.TrimSpace(accountName) == "" {
		return true
	}
	accountKickAnswer, err := actor.CallProto[*rpcpb.AccountKickInternalAnswer](
		accountactor.AccountActorID{Account: accountName},
		&rpcpb.AccountKickInternalAsk{
			Reason: reason,
		},
	)
	return err == nil && accountKickAnswer != nil && accountKickAnswer.GetOk()
}

// ==================== ActorHandler 路由回调 ====================

/*
功能: HandleAccountLogin 在 AccountActor 邮箱内串行校验登录凭证、跨服 Token 并加载玩家入服
*/
func (accountService *AccountService) HandleAccountLogin(accountActor *accountactor.AccountActor, accountLoginAsk *rpcpb.AccountLoginInternalAsk) (*rpcpb.AccountLoginInternalAnswer, error) {
	return accountService.accountManager.HandleAccountLogin(accountActor, accountLoginAsk)
}

/*
功能: HandleAccountKick 处理账号顶号或跨服踢下线指令并通知当前玩家下线
*/
func (accountService *AccountService) HandleAccountKick(accountActor *accountactor.AccountActor, accountKickAsk *rpcpb.AccountKickInternalAsk) (*rpcpb.AccountKickInternalAnswer, error) {
	return accountService.accountManager.HandleAccountKick(accountActor, accountKickAsk)
}

/*
功能: HandleSessionClosed 处理 WebSocket 连接断开通知并触发账号与玩家离线流程
*/
func (accountService *AccountService) HandleSessionClosed(accountActor *accountactor.AccountActor, accountSessionClosedAsk *rpcpb.AccountSessionClosedAsk) (*rpcpb.AccountSessionClosedAnswer, error) {
	return accountService.accountManager.HandleSessionClosed(accountActor, accountSessionClosedAsk)
}

/*
功能: HandleAccountShutdown 优雅停服时释放账号在线声明并关闭 AccountActor
*/
func (accountService *AccountService) HandleAccountShutdown(accountActor *accountactor.AccountActor, _ *rpcpb.AccountShutdownAsk) (*rpcpb.AccountShutdownAnswer, error) {
	return accountService.accountManager.HandleAccountShutdown(accountActor)
}
