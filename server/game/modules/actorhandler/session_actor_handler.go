package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/session"
)

// RegisterSessionActorHandlers 注册 Game 节点 SessionActor 全部消息处理器
func RegisterSessionActorHandlers() {
	actorManager := singleton.Get[*actor.ActorManager]()
	sessionService := singleton.Get[*session.SessionService]()

	// ==================== 玩家请求 ====================

	// 功能：（WSServer -> SessionActor）分发客户端解密后的业务消息
	actor.ProtoRequest(actorManager, sessionService.HandleSessionClientMsg)

	// ==================== 非玩家请求 ====================

	// 功能：（WSServer -> SessionActor）加密握手完成创建客户端会话 Actor
	actor.ProtoSpawn(actorManager, sessionService.HandleSessionConnected)

	// 功能：（Account / Player -> SessionActor）向客户端下行发送响应或推送消息
	actor.ProtoRequest(actorManager, sessionService.HandleSessionSendMsg)

	// 功能：（AccountActor -> SessionActor）在会话上绑定已登录账号与角色ID
	actor.ProtoRequest(actorManager, sessionService.HandleSessionBindAccount)

	// 功能：（AccountActor -> SessionActor）推送被踢通知并主动关闭旧连接
	actor.ProtoRequest(actorManager, sessionService.HandleSessionKickClose)

	// 功能：（WSServer -> SessionActor）底层 WebSocket 断开清理会话
	actor.ProtoRequest(actorManager, sessionService.HandleSessionDisconnected)

	// 功能：（Lifecycle -> SessionActor）停服推送维护通知并优雅关闭会话
	actor.ProtoRequest(actorManager, sessionService.HandleSessionShutdown)
}
