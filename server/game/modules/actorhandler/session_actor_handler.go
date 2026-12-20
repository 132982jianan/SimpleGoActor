package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/session"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

// RegisterSessionActorHandlers 注册 Game 节点 SessionActor 全部消息处理器
func RegisterSessionActorHandlers() {
	actorManager := singleton.Get[*actor.ActorManager]()
	sessionService := singleton.Get[*session.SessionService]()
	builder := actor.Serve[sessionactor.SessionActorID, *sessionactor.SessionActorState](actorManager)

	// ==================== 玩家请求 ====================

	// 功能：（Game.WSServerService.serveConnection -> Game.SessionActor）分发客户端解密后的业务消息
	actor.ProtoRequest[*rpcpb.SessionClientMsgAsk, *rpcpb.SessionClientMsgAnswer](builder, sessionService.HandleSessionClientMsg)

	// ==================== 非玩家请求 ====================

	// 功能：（Game.WSServerService.serveConnection -> Game.SessionActor）加密握手完成创建客户端会话 Actor
	actor.ProtoSpawn[*rpcpb.SessionConnectedAsk, *rpcpb.SessionConnectedAnswer](builder, sessionService.HandleSessionConnected)

	// 功能：（Game.AccountActor / Game.PlayerActor -> Game.SessionActor）向客户端下行发送响应或推送消息
	actor.ProtoRequest[*rpcpb.SessionSendMsgAsk, *rpcpb.SessionSendMsgAnswer](builder, sessionService.HandleSessionSendMsg)

	// 功能：（Game.AccountActor -> Game.SessionActor）在会话上绑定已登录账号与角色ID
	actor.ProtoRequest[*rpcpb.SessionBindAccountAsk, *rpcpb.SessionBindAccountAnswer](builder, sessionService.HandleSessionBindAccount)

	// 功能：（Game.AccountActor -> Game.SessionActor）推送被踢通知并主动关闭旧连接
	actor.ProtoRequest[*rpcpb.SessionKickCloseAsk, *rpcpb.SessionKickCloseAnswer](builder, sessionService.HandleSessionKickClose)

	// 功能：（Game.WSServerService.serveConnection -> Game.SessionActor）底层 WebSocket 断开清理会话
	actor.ProtoRequest[*rpcpb.SessionDisconnectedAsk, *rpcpb.SessionDisconnectedAnswer](builder, sessionService.HandleSessionDisconnected)

	// 功能：（Game.SessionService.Stop -> Game.SessionActor）停服推送维护通知并优雅关闭会话
	actor.ProtoRequest[*rpcpb.SessionShutdownAsk, *rpcpb.SessionShutdownAnswer](builder, sessionService.HandleSessionShutdown)
}
