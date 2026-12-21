package actor

import "simplegoactor/server/common/actor"

// SlgRegionActor 6×6=36 并行空间分块 Actor（每块托管 100×100 地块、5×5=25 个 20×20 AOI 桶、2Hz 行军与 Handover、30s 脏盘）
type SlgRegionActor = actor.Actor[SlgRegionActorID, *SlgRegionActorState]
