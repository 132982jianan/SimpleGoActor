package actor

import "fmt"

/*
账号 ActorID
*/
type AccountActorID struct {
	Account string //玩家登录账号名
}

/*
功能: String 返回 ActorID 文本表示
*/
func (accountActorID AccountActorID) String() string {
	return fmt.Sprintf("AccountActor(%s)", accountActorID.Account)
}
