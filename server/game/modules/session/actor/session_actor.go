package actor

import "simplegoactor/server/common/actor"

// SessionActor 客户端 WebSocket 会话 Actor
// 串行管理单条加密长连接的状态绑定、消息路由、下行发送与断开清理。
type SessionActor = actor.Actor[SessionActorID, *SessionActorState]
