package actor

import "simplegoactor/server/common/actor"

// AccountActor 账号占位与跨服互踢串行 Actor
// 负责基于 MongoDB db_account 的原子占位、同服/跨服账号互踢、1 服选服与角色登录协调。
type AccountActor = actor.Actor[AccountActorID, *AccountActorState]
