package actor

import "fmt"

// PlayerActorID 玩家 ActorID
type PlayerActorID struct {
	PlayerID int64
}

// String 返回 ActorID 文本表示
func (playerActorID PlayerActorID) String() string {
	return fmt.Sprintf("PlayerActor(%d)", playerActorID.PlayerID)
}
