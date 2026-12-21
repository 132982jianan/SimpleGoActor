package actor

import "simplegoactor/server/common/actor"

// ServerRankActor 本服内存跳表排行榜（个人战力/个人击杀/联盟战力）单例 Actor
type ServerRankActor = actor.Actor[ServerRankActorID, *ServerRankActorState]
