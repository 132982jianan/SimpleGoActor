package actor

import "simplegoactor/server/common/actor"

// CrossChatActor 跨服战区聊天与跨服联盟聊天转发单例 Actor
type CrossChatActor = actor.Actor[CrossChatActorID, *CrossChatActorState]
