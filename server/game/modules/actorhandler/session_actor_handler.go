package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/session"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

/*
Game 节点 SessionActor 消息注册器（实现 di.ActorHandler）
*/
type SessionActorHandler struct {
	actorManager   *actor.ActorManager     `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	sessionService *session.SessionService `inject:""` //向在线客户端 Session 下发加密协议帧或执行强制断线
}

/*
功能: RegisterActorHandlers 注册 SessionActor 全部邮箱消息处理器
*/
func (sessionActorHandler *SessionActorHandler) RegisterActorHandlers() {
	builder := actor.ServeWith[sessionactor.SessionActorID, *sessionactor.SessionActorState](sessionActorHandler.actorManager)

	// ==================== 玩家请求 ====================

	// 功能：（WSServerService -> SessionActor）分发客户端解密后的业务消息
	actor.ProtoRequest[*rpcpb.SessionRecvClientMsgAsk, *rpcpb.SessionRecvClientMsgAnswer](builder, sessionActorHandler.sessionService.HandleSessionClientMsg)

	// ==================== 非玩家请求 ====================

	// 功能：（WSServerService -> SessionActor）加密握手完成创建客户端会话 Actor
	actor.ProtoSpawn[*rpcpb.SessionConnectedAsk, *rpcpb.SessionConnectedAnswer](builder, sessionActorHandler.sessionService.HandleSessionConnected)

	// 功能：（AccountActor / PlayerActor -> SessionActor）向客户端下行发送响应或推送消息
	actor.ProtoRequest[*rpcpb.SessionSendMsgAsk, *rpcpb.SessionSendMsgAnswer](builder, sessionActorHandler.sessionService.HandleSessionSendMsg)

	// 功能：（AccountActor -> SessionActor）在会话上绑定已认证账号与角色ID
	actor.ProtoRequest[*rpcpb.SessionBindAuthAsk, *rpcpb.SessionBindAuthAnswer](builder, sessionActorHandler.sessionService.HandleSessionBindAuth)

	// 功能：（AccountActor / Transfer -> SessionActor）推送登出/被踢原因并主动关闭旧连接
	actor.ProtoRequest[*rpcpb.SessionForceCloseAsk, *rpcpb.SessionForceCloseAnswer](builder, sessionActorHandler.sessionService.HandleSessionForceClose)

	// 功能：（WSServerService -> SessionActor）底层 WebSocket 断开清理会话
	actor.ProtoRequest[*rpcpb.SessionDisconnectedAsk, *rpcpb.SessionDisconnectedAnswer](builder, sessionActorHandler.sessionService.HandleSessionDisconnected)

	// 功能：（SessionService.Stop -> SessionActor）停服推送维护通知并优雅关闭会话
	actor.ProtoRequest[*rpcpb.SessionShutdownAsk, *rpcpb.SessionShutdownAnswer](
		builder,
		func(a *sessionactor.SessionActor, _ *rpcpb.SessionShutdownAsk) (*rpcpb.SessionShutdownAnswer, error) {
			return sessionActorHandler.sessionService.HandleSessionShutdown(a)
		},
	)
}
