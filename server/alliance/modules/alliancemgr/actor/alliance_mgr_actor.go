package actor

import "simplegoactor/server/common/actor"

// AllianceMgrActor 按区服ID分片的联盟索引与建盟重名仲裁 Actor
type AllianceMgrActor = actor.Actor[AllianceMgrActorID, *AllianceMgrActorState]
