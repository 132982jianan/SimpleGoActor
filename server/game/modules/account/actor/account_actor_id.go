package actor

import "fmt"

// AccountActorID 账号 ActorID
type AccountActorID struct {
	Account string
}

// String 返回 ActorID 文本表示
func (accountActorID AccountActorID) String() string {
	return fmt.Sprintf("AccountActor(%s)", accountActorID.Account)
}
