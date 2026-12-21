package actor

import "simplegoactor/server/common/actor"

// AllianceActor 单个联盟全部状态（成员/权限/审批/帮助/科技/领地/日志）串行仲裁 Actor
type AllianceActor = actor.Actor[AllianceActorID, *AllianceActorState]
