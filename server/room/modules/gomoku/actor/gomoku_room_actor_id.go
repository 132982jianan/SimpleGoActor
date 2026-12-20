package actor

import "fmt"

// GomokuRoomActorID 五子棋对局房间 ActorID
type GomokuRoomActorID struct {
	RoomID int64
}

// String 返回 ActorID 文本表示
func (roomActorID GomokuRoomActorID) String() string {
	return fmt.Sprintf("GomokuRoomActor(%d)", roomActorID.RoomID)
}
