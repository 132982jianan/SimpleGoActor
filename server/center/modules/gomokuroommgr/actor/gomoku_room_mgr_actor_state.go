package actor

import "simplegoactor/server/center/modules/gomokuroommgr/model"

// GomokuRoomMgrActorState 五子棋房间路由管理 Actor 纯内存状态
type GomokuRoomMgrActorState struct {
	PlayerID2RoomRouteMap map[int64]*model.RoomRoute
	RoomID2PlayersMap     map[int64][]int64
}

// EnsureInitialized 延迟初始化内存映射表
func (gomokuRoomMgrActorState *GomokuRoomMgrActorState) EnsureInitialized() {
	if gomokuRoomMgrActorState.PlayerID2RoomRouteMap == nil {
		gomokuRoomMgrActorState.PlayerID2RoomRouteMap = make(map[int64]*model.RoomRoute)
	}
	if gomokuRoomMgrActorState.RoomID2PlayersMap == nil {
		gomokuRoomMgrActorState.RoomID2PlayersMap = make(map[int64][]int64)
	}
}
