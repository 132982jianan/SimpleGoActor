package actor

import "simplegoactor/server/common/actor"

// ServerChatActor 本服世界频道聊天历史与在线广播单例 Actor
type ServerChatActor = actor.Actor[ServerChatActorID, *ServerChatActorState]
