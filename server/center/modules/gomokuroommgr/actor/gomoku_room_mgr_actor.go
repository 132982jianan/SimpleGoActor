package actor

import "simplegoactor/server/common/actor"

// GomokuRoomMgrActor 中心服五子棋房间路由管理常驻单例 Actor
// 负责维护纯内存双向映射（playerId -> roomRoute 与 roomId -> players），支撑断线重连查询与防重校验。
type GomokuRoomMgrActor = actor.Actor[GomokuRoomMgrActorID, *GomokuRoomMgrActorState]
