package actor

import "fmt"

/*
玩家 ActorID
*/
type PlayerActorID struct {
	PlayerID int64 //玩家唯一 ID
}

/*
功能: String 返回 ActorID 文本表示
*/
func (playerActorID PlayerActorID) String() string {
	return fmt.Sprintf("PlayerActor(%d)", playerActorID.PlayerID)
}
