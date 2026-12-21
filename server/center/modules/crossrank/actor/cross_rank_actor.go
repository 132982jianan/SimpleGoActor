package actor

import "simplegoactor/server/common/actor"

// CrossRankActor KvK 跨服内存跳表三榜（个人/联盟/区服）单例 Actor
type CrossRankActor = actor.Actor[CrossRankActorID, *CrossRankActorState]
