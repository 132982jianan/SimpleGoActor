package actor

import "simplegoactor/server/common/actor"

// SlgTransferActor 本服同构切服一次性票据串行仲裁 Actor（签发、只读预检、原子核销与过期淘汰）
type SlgTransferActor = actor.Actor[SlgTransferActorID, *SlgTransferActorState]
