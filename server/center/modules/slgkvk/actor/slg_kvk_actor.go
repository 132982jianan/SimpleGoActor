package actor

import "simplegoactor/server/common/actor"

// SlgKvkSupervisorActor 跨服 KvK 赛程编排、分片防雪崩返乡与三榜发奖单例 Actor
type SlgKvkSupervisorActor = actor.Actor[SlgKvkSupervisorActorID, *SlgKvkSupervisorActorState]
