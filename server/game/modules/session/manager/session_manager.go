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
	dispatcher         *network.ClientMsgDispatcher
	onSessionClosed    func(sessionID int64, account string)
	onAccountClientMsg func(account string, sessionID int64, msgID int32, seq int32, body []byte)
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

// SetOnAccountClientMsg 设置非 Session 归属客户端消息的转发回调（转发至 AccountActor）
func (sessionManager *SessionManager) SetOnAccountClientMsg(callback func(account string, sessionID int64, msgID int32, seq int32, body []byte)) {
	sessionManager.onAccountClientMsg = callback
}

// 功能：握手完成初始化 SessionActor，并注册 OnClose 断开联动清理钩子
func (sessionManager *SessionManager) HandleSessionConnected(
	sessionActor *sessionactor.SessionActor,
	ask *rpcpb.SessionConnectedAsk,
) (*rpcpb.SessionConnectedAnswer, error) {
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
	return &rpcpb.SessionConnectedAnswer{}, nil
}

// 功能：处理客户端上行消息（归属 SessionActor 的请求本层直接执行，其余由业务层校验已登录后转发至 AccountActor）
func (sessionManager *SessionManager) HandleSessionClientMsg(
	sessionActor *sessionactor.SessionActor,
	ask *rpcpb.SessionClientMsgAsk,
) (*rpcpb.SessionClientMsgAnswer, error) {
	msgID := clientpb.MsgId(ask.GetMsgId())
	if network.Dispatch(sessionManager.dispatcher, sessionActor, msgID, ask.GetBody()) {
		return &rpcpb.SessionClientMsgAnswer{}, nil
	}

	if sessionActor.State.Account == "" {
		slog.Warn("reject client request before account login",
			"sessionId", sessionActor.State.SessionID,
			"msgId", msgID.String(),
		)
		return &rpcpb.SessionClientMsgAnswer{}, nil
	}
	if sessionManager.onAccountClientMsg != nil {
		sessionManager.onAccountClientMsg(
			sessionActor.State.Account,
			sessionActor.State.SessionID,
			ask.GetMsgId(),
			ask.GetSeq(),
			ask.GetBody(),
		)
	}
	return &rpcpb.SessionClientMsgAnswer{}, nil
}

// 功能：在 SessionActor 邮箱内直接处理客户端心跳并回复服务端时间
func (sessionManager *SessionManager) HandleHeartBeat(sessionActor *sessionactor.SessionActor) {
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
) (*rpcpb.SessionSendMsgAnswer, error) {
	if sessionActor.State.ConnWriter == nil {
		return &rpcpb.SessionSendMsgAnswer{}, nil
	}
	if err := sessionActor.State.ConnWriter.SendClientMsg(ask.GetMsgId(), ask.GetSeq(), ask.GetBody()); err != nil {
		slog.Debug("session send client msg failed",
			"sessionId", sessionActor.State.SessionID,
			"msgId", ask.GetMsgId(),
			"error", err,
		)
	}
	return &rpcpb.SessionSendMsgAnswer{}, nil
}

// 功能：在会话上绑定已登录账号与角色 ID
func (sessionManager *SessionManager) HandleSessionBindAccount(
	sessionActor *sessionactor.SessionActor,
	ask *rpcpb.SessionBindAccountAsk,
) (*rpcpb.SessionBindAccountAnswer, error) {
	if ask.GetAccount() != "" {
		sessionActor.State.Account = ask.GetAccount()
	}
	if ask.GetPlayerId() > 0 {
		sessionActor.State.PlayerID = ask.GetPlayerId()
	}
	return &rpcpb.SessionBindAccountAnswer{}, nil
}

// 功能：推送账号被踢/登出消息并主动关闭连接与 SessionActor
func (sessionManager *SessionManager) HandleSessionKickClose(
	sessionActor *sessionactor.SessionActor,
	ask *rpcpb.SessionKickCloseAsk,
) (*rpcpb.SessionKickCloseAnswer, error) {
	sessionManager.sendLogoutPushAndClose(sessionActor, ask.GetReason(), ask.GetMessage())
	return &rpcpb.SessionKickCloseAnswer{}, nil
}

// 功能：处理底层网络连接断开并关闭 SessionActor
func (sessionManager *SessionManager) HandleSessionDisconnected(
	sessionActor *sessionactor.SessionActor,
	ask *rpcpb.SessionDisconnectedAsk,
) (*rpcpb.SessionDisconnectedAnswer, error) {
	slog.Info("session disconnected",
		"sessionId", sessionActor.State.SessionID,
		"account", sessionActor.State.Account,
		"playerId", sessionActor.State.PlayerID,
		"reason", ask.GetReason(),
	)
	sessionActor.Close()
	return &rpcpb.SessionDisconnectedAnswer{}, nil
}

// 功能：停服时向客户端推送维护通知并优雅关闭会话
func (sessionManager *SessionManager) HandleSessionShutdown(
	sessionActor *sessionactor.SessionActor,
) (*rpcpb.SessionShutdownAnswer, error) {
	sessionManager.sendLogoutPushAndClose(sessionActor, clientpb.LogoutReason_LOGOUT_SERVER_SHUTDOWN, "服务器停服维护，请稍后重连")
	return &rpcpb.SessionShutdownAnswer{}, nil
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
