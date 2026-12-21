package actor

import "simplegoactor/server/common/actor"

// SlgRallyActor 单个联盟集结串行仲裁 Actor（倒计时/容量/到达/迟到退兵/踢人/解散/发车合成）
type SlgRallyActor = actor.Actor[SlgRallyActorID, *SlgRallyActorState]
