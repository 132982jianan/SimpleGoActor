package actor

import "simplegoactor/server/game/modules/player/model"

// PlayerActorState 玩家在线状态（完全由 PlayerActor 主循环独占读写）
type PlayerActorState struct {
	Player     *model.PlayerModel
	SessionID  int64
	Dirty      bool
	Matching   bool
	RoomID     int64
	RoomNodeID int32
}
