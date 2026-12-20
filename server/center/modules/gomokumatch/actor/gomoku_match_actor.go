package actor

import "simplegoactor/server/common/actor"

// GomokuMatchActor 中心服五子棋全局 FIFO 匹配队列常驻单例 Actor
// 负责串行入队、取消确认、双人成局、随机黑白与轮询选房建房。
type GomokuMatchActor = actor.Actor[GomokuMatchActorID, *GomokuMatchActorState]
