package actor

import "simplegoactor/server/common/actor"

/*
玩家主档与内城养成、大地图出征、跨服切服状态串行 Actor
*/
type PlayerActor = actor.Actor[PlayerActorID, *PlayerActorState]
