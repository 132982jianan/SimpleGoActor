package actor

import "simplegoactor/server/common/actor"

// SlgBattleActor 独立大地图实时战斗 Actor（2Hz 空间追击射程 + 1Hz Skill->Effect->Buff 权威回合）
type SlgBattleActor = actor.Actor[SlgBattleActorID, *SlgBattleActorState]
