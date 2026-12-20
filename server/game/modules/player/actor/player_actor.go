package actor

import "simplegoactor/server/common/actor"

// PlayerActor 玩家主档与五子棋接入状态串行 Actor
// 负责串行维护玩家欢乐豆、积分、战绩、每日领豆、匹配/在房互斥与定时/下线存盘。
type PlayerActor = actor.Actor[PlayerActorID, *PlayerActorState]
