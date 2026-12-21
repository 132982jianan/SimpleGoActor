package actor

import "simplegoactor/server/common/actor"

// RankActor Center 节点 KvK 内存跳表三榜（个人/联盟/区服）单例 Actor
type RankActor = actor.Actor[RankActorID, *RankActorState]
