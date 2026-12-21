package actor

import "simplegoactor/server/common/actor"

// ChatActor Center 节点跨服战区与跨服联盟聊天单例 Actor
type ChatActor = actor.Actor[ChatActorID, *ChatActorState]
