package actor

import "simplegoactor/server/common/actor"

// SlgRallyMgrActor 单个联盟的活跃集结索引串行管理 Actor（无锁维护 allianceID -> activeRallyIDs）
type SlgRallyMgrActor = actor.Actor[SlgRallyMgrActorID, *SlgRallyMgrActorState]
