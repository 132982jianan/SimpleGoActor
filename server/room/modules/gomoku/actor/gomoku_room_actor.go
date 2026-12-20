package actor

import "simplegoactor/server/common/actor"

// GomokuRoomActor 五子棋单局房间纯内存 Actor
// 串行处理落子、认输、求和、断线离线状态同步、断线重连快照下发与终局结算。
type GomokuRoomActor = actor.Actor[GomokuRoomActorID, *GomokuRoomActorState]
