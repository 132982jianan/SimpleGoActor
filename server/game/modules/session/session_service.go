package session

import (
	"log/slog"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/network"
	sessionactor "simplegoactor/server/game/modules/session/actor"
	"simplegoactor/server/game/modules/session/manager"
)

/*
会话领域对外唯一服务入口（同时实现 network.WSConnectionHandler）
*/
type SessionService struct {
	actorManager   *actor.ActorManager     `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	sessionManager *manager.SessionManager `inject:""` //执行客户端会话生命周期维护、解密收包与加密发包逻辑
}

/*
功能: Name 返回当前生命周期服务名称用于日志与停服追踪
*/
func (sessionService *SessionService) Name() string { return "SessionService" }

/*
功能: Order 返回当前服务在 Lifecycle 中的启动优先级顺序
*/
func (sessionService *SessionService) Order() int { return di.OrderSession }

/*
功能: Init 初始化当前服务的运行期内部数据结构与前置状态
*/
func (sessionService *SessionService) Init() error { return nil }

/*
功能: Start 启动当前服务的后台协程、监听端口或定时任务
*/
func (sessionService *SessionService) Start() error { return nil }

/*
功能: Stop 优雅停止当前服务并释放网络连接、定时任务与 Actor 资源
*/
func (sessionService *SessionService) Stop() error {
	return actor.FinalizeProtoWith[sessionactor.SessionActorID](
		sessionService.actorManager,
		&rpcpb.SessionShutdownAsk{},
	)
}

/*
功能: NotifySessionConnected 握手成功后通过 PostProto 创建 SessionActor（initialState 透传底层连接写句柄）
*/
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

/*
功能: NotifyClientMsg 将解密后的客户端上行 ClientMsg 投递至对应 SessionActor 邮箱
*/
func (sessionService *SessionService) NotifyClientMsg(sessionID int64, clientMsg *clientpb.ClientMsg) {
	_ = sessionService.actorManager.PostProto(
		sessionactor.SessionActorID{SessionID: sessionID},
		&rpcpb.SessionRecvClientMsgAsk{
			MsgId: clientMsg.GetMsgId(),
			Seq:   clientMsg.GetSeq(),
			Body:  clientMsg.GetBody(),
		},
	)
}

/*
功能: NotifySendProto 将 Protobuf 响应或推送消息序列化并异步发送至指定会话
*/
func (sessionService *SessionService) NotifySendProto(sessionID int64, msgID clientpb.MsgId, protoMessage proto.Message) {
	if sessionID <= 0 || protoMessage == nil {
		return
	}
	bodyBytes, err := proto.Marshal(protoMessage)
	if err != nil {
		slog.Error("marshal client response failed", "sessionId", sessionID, "msgId", msgID.String(), "error", err)
		return
	}
	sessionService.NotifySendRaw(sessionID, int32(msgID), bodyBytes)
}

/*
功能: NotifySendRaw 将已序列化的客户端消息字节异步发送至指定会话
*/
func (sessionService *SessionService) NotifySendRaw(sessionID int64, msgID int32, bodyBytes []byte) {
	if sessionID <= 0 {
		return
	}
	_ = sessionService.actorManager.PostProto(
		sessionactor.SessionActorID{SessionID: sessionID},
		&rpcpb.SessionSendMsgAsk{
			MsgId: msgID,
			Body:  bodyBytes,
		},
	)
}

/*
功能: NotifyBindAuth 通知 SessionActor 绑定账号与角色 ID
*/
func (sessionService *SessionService) NotifyBindAuth(sessionID int64, account string, playerID int64) {
	_ = sessionService.actorManager.PostProto(
		sessionactor.SessionActorID{SessionID: sessionID},
		&rpcpb.SessionBindAuthAsk{
			Account:  account,
			PlayerId: playerID,
		},
	)
}

/*
功能: NotifyForceClose 通知 SessionActor 推送登出原因并主动关闭连接
*/
func (sessionService *SessionService) NotifyForceClose(sessionID int64, reason clientpb.LogoutReason, message string) {
	if sessionID <= 0 {
		return
	}
	_ = sessionService.actorManager.PostProto(
		sessionactor.SessionActorID{SessionID: sessionID},
		&rpcpb.SessionForceCloseAsk{
			LogoutReason: int32(reason),
			Message:      message,
		},
	)
}

/*
功能: NotifySessionDisconnected 通知 SessionActor 底层连接已断开
*/
func (sessionService *SessionService) NotifySessionDisconnected(sessionID int64, reason string) {
	_ = sessionService.actorManager.PostProto(
		sessionactor.SessionActorID{SessionID: sessionID},
		&rpcpb.SessionDisconnectedAsk{Reason: reason},
	)
}

/*
功能: HandleSessionConnected 处理新 WebSocket 建连事件并初始化 SessionActor 状态
*/
func (sessionService *SessionService) HandleSessionConnected(sessionActor *sessionactor.SessionActor, ask *rpcpb.SessionConnectedAsk) (*rpcpb.SessionConnectedAnswer, error) {
	return sessionService.sessionManager.HandleSessionConnected(sessionActor, ask)
}

/*
功能: HandleSessionClientMsg 接收客户端解密后的业务上行帧并按路由域投递至对应 Actor
*/
func (sessionService *SessionService) HandleSessionClientMsg(sessionActor *sessionactor.SessionActor, ask *rpcpb.SessionRecvClientMsgAsk) (*rpcpb.SessionRecvClientMsgAnswer, error) {
	return sessionService.sessionManager.HandleSessionClientMsg(sessionActor, ask)
}

/*
功能: HandleHeartBeat 处理客户端心跳包并回发服务器逻辑时钟时间戳
*/
func (sessionService *SessionService) HandleHeartBeat(sessionActor *sessionactor.SessionActor) {
	sessionService.sessionManager.HandleHeartBeat(sessionActor)
}

/*
功能: HandleSessionSendMsg 将服务端下发协议帧编码加密后写入客户端 WebSocket 发送队列
*/
func (sessionService *SessionService) HandleSessionSendMsg(sessionActor *sessionactor.SessionActor, ask *rpcpb.SessionSendMsgAsk) (*rpcpb.SessionSendMsgAnswer, error) {
	return sessionService.sessionManager.HandleSessionSendMsg(sessionActor, ask)
}

/*
功能: HandleSessionBindAuth 将认证通过的账号与玩家 ID 绑定至当前 SessionActor
*/
func (sessionService *SessionService) HandleSessionBindAuth(sessionActor *sessionactor.SessionActor, ask *rpcpb.SessionBindAuthAsk) (*rpcpb.SessionBindAuthAnswer, error) {
	return sessionService.sessionManager.HandleSessionBindAuth(sessionActor, ask)
}

/*
功能: HandleSessionForceClose 强制下发踢下线通知并主动关闭指定客户端会话连接
*/
func (sessionService *SessionService) HandleSessionForceClose(sessionActor *sessionactor.SessionActor, ask *rpcpb.SessionForceCloseAsk) (*rpcpb.SessionForceCloseAnswer, error) {
	return sessionService.sessionManager.HandleSessionForceClose(sessionActor, ask)
}

/*
功能: HandleSessionDisconnected 处理底层连接被动断线清理工作
*/
func (sessionService *SessionService) HandleSessionDisconnected(sessionActor *sessionactor.SessionActor, ask *rpcpb.SessionDisconnectedAsk) (*rpcpb.SessionDisconnectedAnswer, error) {
	return sessionService.sessionManager.HandleSessionDisconnected(sessionActor, ask)
}

/*
功能: HandleSessionShutdown 优雅停服时断开所有活跃会话连接并关闭 SessionActor
*/
func (sessionService *SessionService) HandleSessionShutdown(sessionActor *sessionactor.SessionActor, _ *rpcpb.SessionShutdownAsk) (*rpcpb.SessionShutdownAnswer, error) {
	return sessionService.sessionManager.HandleSessionShutdown(sessionActor)
}
