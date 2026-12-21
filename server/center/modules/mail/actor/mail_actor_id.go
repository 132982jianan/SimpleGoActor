package actor

import "fmt"

/*
玩家邮箱 Actor 唯一标识
*/
type MailActorID struct {
	PlayerID int64 //玩家唯一 ID
}

/*
功能: String 返回可读标识
*/
func (mailActorID MailActorID) String() string {
	return fmt.Sprintf("MailActor(%d)", mailActorID.PlayerID)
}
