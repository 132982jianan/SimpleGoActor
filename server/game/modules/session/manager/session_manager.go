package manager

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/network"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

// SessionManager 负责在 SessionActor 邮箱内串行管理连接状态与协议路由
type SessionManager struct {
	dispatcher      *network.ClientMsgDispatcher
	onSessionClosed func(sessionID int64, account string)
}

// NewSessionManager 创建会话领域管理器
func NewSessionManager(dispatcher *network.ClientMsgDispatcher) *SessionManager {
	return &SessionManager{
		dispatcher: dispatcher,
	}
}

// SetOnSessionClosed 设置会话关闭时的上游通知回调（用于通知 AccountService 释放占位）
func (sessionManager *SessionManager) SetOnSessionClosed(callback func(sessionID int64, account string)) {
	sessionManager.onSessionClosed = callback
}

// 功能：握手完成初始化 SessionActor，并注册 OnClose 断开联动清理钩子
func (sessionManager *SessionManager) HandleSessionConnected(
	sessionActor *sessionactor.SessionActor,
	ask *rpcpb.SessionConnectedAsk,
) (*rpcpb.ActorAnswer, error) {
	sessionActor.State.SessionID = ask.GetSessionId()
	sessionActor.State.RemoteAddr = ask.GetRemoteAddr()

	sessionActor.OnClose(func(_ context.Context) {
		if sessionActor.State.ConnWriter != nil {
			sessionActor.State.ConnWriter.Close()
		}
		if sessionActor.State.Account != "" && sessionManager.onSessionClosed != nil {
			sessionManager.onSessionClosed(sessionActor.State.SessionID, sessionActor.State.Account)
		}
	})

	slog.Info("session connected after rsa/aes handshake",
		"sessionId", sessionActor.State.SessionID,
		"remoteAddr", sessionActor.State.RemoteAddr,
	)
	return &rpcpb.ActorAnswer{}, nil
}

// 功能：路由单条解密后的客户端业务消息（由 Dispatcher 按注册目标路由至 Session / Account / Player Actor）
func (sessionManager *SessionManager) HandleSessionClientMsg(
	sessionActor *sessionactor.SessionActor,
	ask *rpcpb.SessionClientMsgAsk,
) (*rpcpb.ActorAnswer, error) {
	sessionManager.dispatcher.DispatchFromSession(sessionActor, clientpb.MsgId(ask.GetMsgId()), ask.GetBody())
	return &rpcpb.ActorAnswer{}, nil
}

// 功能：在 SessionActor 邮箱内直接处理客户端心跳并回复服务端时间
func (sessionManager *SessionManager) HandleHeartBeat(
	sessionActor *sessionactor.SessionActor,
	_ *clientpb.HeartReq,
) {
	if sessionActor.State.ConnWriter == nil {
		return
	}
	bodyBytes, err := proto.Marshal(&clientpb.HeartResp{
		Code:       clientpb.ErrorCode_ERROR_CODE_OK,
		ServerTime: time.Now().UnixMilli(),
	})
	if err != nil {
		return
	}
	_ = sessionActor.State.ConnWriter.SendClientMsg(int32(clientpb.MsgId_HEART_RESP), 0, bodyBytes)
}

// 功能：向当前客户端连接发送响应或推送消息
func (sessionManager *SessionManager) HandleSessionSendMsg(
	sessionActor *sessionactor.SessionActor,
	ask *rpcpb.SessionSendMsgAsk,
) (*rpcpb.ActorAnswer, error) {
	if sessionActor.State.ConnWriter == nil {
		return &rpcpb.ActorAnswer{}, nil
	}
	if err := sessionActor.State.ConnWriter.SendClientMsg(ask.GetMsgId(), ask.GetSeq(), ask.GetBody()); err != nil {
		slog.Debug("session send client msg failed",
			"sessionId", sessionActor.State.SessionID,
			"msgId", ask.GetMsgId(),
			"error", err,
		)
	}
	return &rpcpb.ActorAnswer{}, nil
}

// 功能：在会话上绑定已登录账号与角色 ID
func (sessionManager *SessionManager) HandleSessionBindAccount(
	sessionActor *sessionactor.SessionActor,
	ask *rpcpb.SessionBindAccountAsk,
) (*rpcpb.ActorAnswer, error) {
	if ask.GetAccount() != "" {
		sessionActor.State.Account = ask.GetAccount()
	}
	if ask.GetPlayerId() > 0 {
		sessionActor.State.PlayerID = ask.GetPlayerId()
	}
	return &rpcpb.ActorAnswer{}, nil
}

// 功能：推送账号被踢/登出消息并主动关闭连接与 SessionActor
func (sessionManager *SessionManager) HandleSessionKickClose(
	sessionActor *sessionactor.SessionActor,
	ask *rpcpb.SessionKickCloseAsk,
) (*rpcpb.ActorAnswer, error) {
	sessionManager.sendLogoutPushAndClose(sessionActor, ask.GetReason(), ask.GetMessage())
	return &rpcpb.ActorAnswer{}, nil
}

// 功能：处理底层网络连接断开并关闭 SessionActor
func (sessionManager *SessionManager) HandleSessionDisconnected(
	sessionActor *sessionactor.SessionActor,
	ask *rpcpb.SessionDisconnectedAsk,
) (*rpcpb.ActorAnswer, error) {
	slog.Info("session disconnected",
		"sessionId", sessionActor.State.SessionID,
		"account", sessionActor.State.Account,
		"playerId", sessionActor.State.PlayerID,
		"reason", ask.GetReason(),
	)
	sessionActor.Close()
	return &rpcpb.ActorAnswer{}, nil
}

// 功能：停服时向客户端推送维护通知并优雅关闭会话
func (sessionManager *SessionManager) HandleSessionShutdown(
	sessionActor *sessionactor.SessionActor,
	_ *rpcpb.SessionShutdownAsk,
) (*rpcpb.ActorAnswer, error) {
	sessionManager.sendLogoutPushAndClose(sessionActor, clientpb.LogoutReason_LOGOUT_SERVER_SHUTDOWN, "服务器停服维护，请稍后重连")
	return &rpcpb.ActorAnswer{}, nil
}

func (sessionManager *SessionManager) sendLogoutPushAndClose(
	sessionActor *sessionactor.SessionActor,
	reason clientpb.LogoutReason,
	message string,
) {
	if sessionActor.State.ConnWriter != nil {
		bodyBytes, err := proto.Marshal(&clientpb.AccountLogoutPush{
			Reason:  reason,
			Message: message,
		})
		if err == nil {
			_ = sessionActor.State.ConnWriter.SendClientMsg(int32(clientpb.MsgId_ACCOUNT_LOGOUT_PUSH), 0, bodyBytes)
			// 留出极短窗口让单写 goroutine 将登出提示帧冲刷给客户端
			time.Sleep(50 * time.Millisecond)
		}
		sessionActor.State.ConnWriter.Close()
	}
	sessionActor.Close()
}
