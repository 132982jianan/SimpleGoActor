package session

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/network"
	sessionactor "simplegoactor/server/game/modules/session/actor"
	"simplegoactor/server/game/modules/session/manager"
)

// SessionService 会话领域对外唯一服务入口
type SessionService struct {
	actorManager   *actor.ActorManager
	sessionManager *manager.SessionManager
}

// NewSessionService 创建会话领域服务
func NewSessionService(
	actorManager *actor.ActorManager,
	dispatcher *network.ClientMsgDispatcher,
) *SessionService {
	return &SessionService{
		actorManager:   actorManager,
		sessionManager: manager.NewSessionManager(dispatcher),
	}
}

// Name 返回服务名称
func (sessionService *SessionService) Name() string {
	return "SessionService"
}

// Init 无阻塞初始化
func (sessionService *SessionService) Init(_ context.Context) error {
	return nil
}

// Start 会话服务就绪
func (sessionService *SessionService) Start(_ context.Context) error {
	return nil
}

// Stop 优雅关闭所有活跃客户端会话
func (sessionService *SessionService) Stop(ctx context.Context) error {
	stopCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return actor.FinalizeProto[sessionactor.SessionActorID](
		stopCtx,
		sessionService.actorManager,
		&rpcpb.SessionShutdownAsk{},
	)
}

// 功能：设置会话断开后回调（由 GameStart 注入 AccountService）
func (sessionService *SessionService) SetOnSessionClosed(callback func(sessionID int64, account string)) {
	sessionService.sessionManager.SetOnSessionClosed(callback)
}

// 功能：设置非 Session 归属客户端消息的转发回调（由 GameStart 注入 AccountService）
func (sessionService *SessionService) SetOnAccountClientMsg(callback func(account string, sessionID int64, msgID int32, seq int32, body []byte)) {
	sessionService.sessionManager.SetOnAccountClientMsg(callback)
}

// 功能：握手成功后通过 PostProto 创建 SessionActor（initialState 透传底层连接写句柄）
func (sessionService *SessionService) NotifySessionConnected(wsConn *network.WSConnection) {
	initialState := &sessionactor.SessionActorState{
		SessionID:  wsConn.SessionID(),
		RemoteAddr: wsConn.RemoteAddr(),
		ConnWriter: wsConn,
	}
	err := sessionService.actorManager.PostProto(
		sessionactor.SessionActorID{SessionID: wsConn.SessionID()},
		&rpcpb.SessionConnectedAsk{
			SessionId:  wsConn.SessionID(),
			RemoteAddr: wsConn.RemoteAddr(),
		},
		initialState,
	)
	if err != nil {
		slog.Error("spawn SessionActor failed", "sessionId", wsConn.SessionID(), "error", err)
		wsConn.Close()
	}
}

// 功能：将解密后的客户端上行 ClientMsg 投递至对应 SessionActor 邮箱
func (sessionService *SessionService) NotifyClientMsg(sessionID int64, clientMsg *clientpb.ClientMsg) {
	_ = sessionService.actorManager.PostProto(
		sessionactor.SessionActorID{SessionID: sessionID},
		&rpcpb.SessionClientMsgAsk{
			MsgId: clientMsg.GetMsgId(),
			Seq:   clientMsg.GetSeq(),
			Body:  clientMsg.GetBody(),
		},
	)
}

// 功能：将 Protobuf 响应或推送消息序列化并异步发送至指定会话
func (sessionService *SessionService) NotifySendProto(sessionID int64, msgID clientpb.MsgId, protoMessage proto.Message) {
	bodyBytes, err := proto.Marshal(protoMessage)
	if err != nil {
		slog.Error("marshal client response failed", "sessionId", sessionID, "msgId", msgID.String(), "error", err)
		return
	}
	sessionService.NotifySendRaw(sessionID, int32(msgID), bodyBytes)
}

// 功能：将已序列化的客户端消息字节异步发送至指定会话
func (sessionService *SessionService) NotifySendRaw(sessionID int64, msgID int32, bodyBytes []byte) {
	_ = sessionService.actorManager.PostProto(
		sessionactor.SessionActorID{SessionID: sessionID},
		&rpcpb.SessionSendMsgAsk{
			MsgId: msgID,
			Body:  bodyBytes,
		},
	)
}

// 功能：通知 SessionActor 绑定账号与角色 ID
func (sessionService *SessionService) NotifyBindAccount(sessionID int64, account string, playerID int64) {
	_ = sessionService.actorManager.PostProto(
		sessionactor.SessionActorID{SessionID: sessionID},
		&rpcpb.SessionBindAccountAsk{
			Account:  account,
			PlayerId: playerID,
		},
	)
}

// 功能：通知 SessionActor 推送登出原因并主动踢出关闭连接
func (sessionService *SessionService) NotifyKickClose(sessionID int64, reason clientpb.LogoutReason, message string) {
	_ = sessionService.actorManager.PostProto(
		sessionactor.SessionActorID{SessionID: sessionID},
		&rpcpb.SessionKickCloseAsk{
			Reason:  reason,
			Message: message,
		},
	)
}

// 功能：通知 SessionActor 底层连接已断开
func (sessionService *SessionService) NotifySessionDisconnected(sessionID int64, reason string) {
	_ = sessionService.actorManager.PostProto(
		sessionactor.SessionActorID{SessionID: sessionID},
		&rpcpb.SessionDisconnectedAsk{Reason: reason},
	)
}

// 功能：Actor 邮箱内同步处理握手建连
func (sessionService *SessionService) HandleSessionConnected(sessionActor *sessionactor.SessionActor, ask *rpcpb.SessionConnectedAsk) (*rpcpb.SessionConnectedAnswer, error) {
	return sessionService.sessionManager.HandleSessionConnected(sessionActor, ask)
}

// 功能：Actor 邮箱内同步路由客户端上行消息
func (sessionService *SessionService) HandleSessionClientMsg(sessionActor *sessionactor.SessionActor, ask *rpcpb.SessionClientMsgAsk) (*rpcpb.SessionClientMsgAnswer, error) {
	return sessionService.sessionManager.HandleSessionClientMsg(sessionActor, ask)
}

// 功能：在 SessionActor 邮箱内处理客户端心跳请求
func (sessionService *SessionService) HandleHeartBeat(sessionActor *sessionactor.SessionActor) {
	sessionService.sessionManager.HandleHeartBeat(sessionActor)
}

// 功能：Actor 邮箱内同步发送下行消息
func (sessionService *SessionService) HandleSessionSendMsg(sessionActor *sessionactor.SessionActor, ask *rpcpb.SessionSendMsgAsk) (*rpcpb.SessionSendMsgAnswer, error) {
	return sessionService.sessionManager.HandleSessionSendMsg(sessionActor, ask)
}

// 功能：Actor 邮箱内同步绑定账号角色
func (sessionService *SessionService) HandleSessionBindAccount(sessionActor *sessionactor.SessionActor, ask *rpcpb.SessionBindAccountAsk) (*rpcpb.SessionBindAccountAnswer, error) {
	return sessionService.sessionManager.HandleSessionBindAccount(sessionActor, ask)
}

// 功能：Actor 邮箱内同步踢出并关闭连接
func (sessionService *SessionService) HandleSessionKickClose(sessionActor *sessionactor.SessionActor, ask *rpcpb.SessionKickCloseAsk) (*rpcpb.SessionKickCloseAnswer, error) {
	return sessionService.sessionManager.HandleSessionKickClose(sessionActor, ask)
}

// 功能：Actor 邮箱内同步处理断连
func (sessionService *SessionService) HandleSessionDisconnected(sessionActor *sessionactor.SessionActor, ask *rpcpb.SessionDisconnectedAsk) (*rpcpb.SessionDisconnectedAnswer, error) {
	return sessionService.sessionManager.HandleSessionDisconnected(sessionActor, ask)
}

// 功能：Actor 邮箱内同步处理停服关闭
func (sessionService *SessionService) HandleSessionShutdown(sessionActor *sessionactor.SessionActor) (*rpcpb.SessionShutdownAnswer, error) {
	return sessionService.sessionManager.HandleSessionShutdown(sessionActor)
}
