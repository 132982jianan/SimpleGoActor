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
	sessionBuilder := actor.ServeWith[sessionactor.SessionActorID, *sessionactor.SessionActorState](sessionActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.WSServerService -> Game.SessionActor）分发客户端解密后的上行协议业务消息。
	actor.ProtoRequest[*rpcpb.SessionRecvClientMsgAsk, *rpcpb.SessionRecvClientMsgAnswer](sessionBuilder, sessionActorHandler.sessionService.HandleSessionClientMsg)

	/***************非玩家请求***************/

	//功能：（Game.WSServerService -> Game.SessionActor）加密握手完成创建客户端会话 SessionActor。
	actor.ProtoSpawn[*rpcpb.SessionConnectedAsk, *rpcpb.SessionConnectedAnswer](sessionBuilder, sessionActorHandler.sessionService.HandleSessionConnected)

	//功能：（Game.AccountActor / Game.PlayerActor -> Game.SessionActor）向客户端下行发送加密响应或推送消息。
	actor.ProtoRequest[*rpcpb.SessionSendMsgAsk, *rpcpb.SessionSendMsgAnswer](sessionBuilder, sessionActorHandler.sessionService.HandleSessionSendMsg)

	//功能：（Game.AccountActor -> Game.SessionActor）在会话上绑定已认证账号与角色 ID。
	actor.ProtoRequest[*rpcpb.SessionBindAuthAsk, *rpcpb.SessionBindAuthAnswer](sessionBuilder, sessionActorHandler.sessionService.HandleSessionBindAuth)

	//功能：（Game.AccountActor / Game.SlgTransferManager -> Game.SessionActor）推送登出或顶号原因并主动关闭旧连接。
	actor.ProtoRequest[*rpcpb.SessionForceCloseAsk, *rpcpb.SessionForceCloseAnswer](sessionBuilder, sessionActorHandler.sessionService.HandleSessionForceClose)

	//功能：（Game.WSServerService -> Game.SessionActor）底层 WebSocket 断开时清理会话并通知账号下线。
	actor.ProtoRequest[*rpcpb.SessionDisconnectedAsk, *rpcpb.SessionDisconnectedAnswer](sessionBuilder, sessionActorHandler.sessionService.HandleSessionDisconnected)

	//功能：（Game.SessionService.Stop -> Game.SessionActor）优雅停服推送维护通知并关闭客户端会话。
	actor.ProtoRequest[*rpcpb.SessionShutdownAsk, *rpcpb.SessionShutdownAnswer](sessionBuilder, sessionActorHandler.sessionService.HandleSessionShutdown)
}
