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
	return actor.FinalizeProto[sessionactor.SessionActorID](
		&rpcpb.SessionShutdownAsk{},
	)
}

/*
功能: PostSessionActorConnected 握手成功后异步向 SessionActor 投递建连初始化消息（initialState 透传底层连接写句柄）
*/
func (sessionService *SessionService) PostSessionActorConnected(wsConnection *network.WSConnection) {
	// 1. 构造携带底层连接写句柄的 SessionActor 初始状态
	initialState := &sessionactor.SessionActorState{
		SessionID:  wsConnection.SessionID(),
		RemoteAddr: wsConnection.RemoteAddr(),
		ConnWriter: wsConnection,
	}
	// 2. 异步创建 SessionActor，若创建失败则立即关闭底层连接防止泄漏
	err := actor.PostProto(
		sessionactor.SessionActorID{SessionID: wsConnection.SessionID()},
		&rpcpb.SessionConnectedAsk{
			SessionId:  wsConnection.SessionID(),
			RemoteAddr: wsConnection.RemoteAddr(),
		},
		initialState,
	)
	if err != nil {
		slog.Error("spawn SessionActor failed", "sessionId", wsConnection.SessionID(), "error", err)
		wsConnection.Close()
	}
}

/*
功能: PostSessionActorClientMsg 异步将解密后的客户端上行 ClientMsg 投递至对应 SessionActor 邮箱
*/
func (sessionService *SessionService) PostSessionActorClientMsg(sessionID int64, clientMessage *clientpb.ClientMsg) {
	_ = actor.PostProto(
		sessionactor.SessionActorID{SessionID: sessionID},
		&rpcpb.SessionRecvClientMsgAsk{
			MsgId: clientMessage.GetMsgId(),
			Seq:   clientMessage.GetSeq(),
			Body:  clientMessage.GetBody(),
		},
	)
}

/*
功能: SendProtoDirect 在当前 SessionActor 协程内直接编码并向客户端发送 Protobuf 消息
*/
func (sessionService *SessionService) SendProtoDirect(sessionActor *sessionactor.SessionActor, messageID clientpb.MsgId, protoMessage proto.Message) {
	sessionService.sessionManager.SendProtoDirect(sessionActor, messageID, protoMessage)
}

/*
功能: PostSessionActorSendProto 将 Protobuf 响应或推送消息序列化并异步投递至指定 SessionActor
*/
func (sessionService *SessionService) PostSessionActorSendProto(sessionID int64, messageID clientpb.MsgId, protoMessage proto.Message) {
	if sessionID <= 0 || protoMessage == nil {
		return
	}
	bodyBytes, err := proto.Marshal(protoMessage)
	if err != nil {
		slog.Error("marshal client response failed", "sessionId", sessionID, "msgId", messageID.String(), "error", err)
		return
	}
	sessionService.PostSessionActorSendRaw(sessionID, int32(messageID), bodyBytes)
}

/*
功能: PostSessionActorSendRaw 将已序列化的客户端消息字节异步投递至指定 SessionActor
*/
func (sessionService *SessionService) PostSessionActorSendRaw(sessionID int64, messageID int32, bodyBytes []byte) {
	if sessionID <= 0 {
		return
	}
	_ = actor.PostProto(
		sessionactor.SessionActorID{SessionID: sessionID},
		&rpcpb.SessionSendMsgAsk{
			MsgId: messageID,
			Body:  bodyBytes,
		},
	)
}

/*
功能: PostSessionActorDisconnected 异步通知 SessionActor 底层连接已断开
*/
func (sessionService *SessionService) PostSessionActorDisconnected(sessionID int64, reason string) {
	_ = actor.PostProto(
		sessionactor.SessionActorID{SessionID: sessionID},
		&rpcpb.SessionDisconnectedAsk{Reason: reason},
	)
}

/*
功能: HandleSessionConnected 处理新 WebSocket 建连事件并初始化 SessionActor 状态
*/
func (sessionService *SessionService) HandleSessionConnected(sessionActor *sessionactor.SessionActor, sessionConnectedAsk *rpcpb.SessionConnectedAsk) (*rpcpb.SessionConnectedAnswer, error) {
	return sessionService.sessionManager.HandleSessionConnected(sessionActor, sessionConnectedAsk)
}

/*
功能: HandleSessionClientMsg 接收客户端解密后的业务上行帧并按路由域投递至对应 Actor
*/
func (sessionService *SessionService) HandleSessionClientMsg(sessionActor *sessionactor.SessionActor, sessionRecvClientMsgAsk *rpcpb.SessionRecvClientMsgAsk) (*rpcpb.SessionRecvClientMsgAnswer, error) {
	return sessionService.sessionManager.HandleSessionClientMsg(sessionActor, sessionRecvClientMsgAsk)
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
func (sessionService *SessionService) HandleSessionSendMsg(sessionActor *sessionactor.SessionActor, sessionSendMsgAsk *rpcpb.SessionSendMsgAsk) (*rpcpb.SessionSendMsgAnswer, error) {
	return sessionService.sessionManager.HandleSessionSendMsg(sessionActor, sessionSendMsgAsk)
}

/*
功能: HandleSessionForceClose 强制下发踢下线通知并主动关闭指定客户端会话连接
*/
func (sessionService *SessionService) HandleSessionForceClose(sessionActor *sessionactor.SessionActor, sessionForceCloseAsk *rpcpb.SessionForceCloseAsk) (*rpcpb.SessionForceCloseAnswer, error) {
	return sessionService.sessionManager.HandleSessionForceClose(sessionActor, sessionForceCloseAsk)
}

/*
功能: HandleSessionDisconnected 处理底层连接被动断线清理工作
*/
func (sessionService *SessionService) HandleSessionDisconnected(sessionActor *sessionactor.SessionActor, sessionDisconnectedAsk *rpcpb.SessionDisconnectedAsk) (*rpcpb.SessionDisconnectedAnswer, error) {
	return sessionService.sessionManager.HandleSessionDisconnected(sessionActor, sessionDisconnectedAsk)
}

/*
功能: HandleSessionShutdown 优雅停服时断开所有活跃会话连接并关闭 SessionActor
*/
func (sessionService *SessionService) HandleSessionShutdown(sessionActor *sessionactor.SessionActor, _ *rpcpb.SessionShutdownAsk) (*rpcpb.SessionShutdownAnswer, error) {
	return sessionService.sessionManager.HandleSessionShutdown(sessionActor)
}
