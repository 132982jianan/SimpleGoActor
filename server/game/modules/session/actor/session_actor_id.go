package actor

import "fmt"

// SessionActorID 客户端会话 ActorID
type SessionActorID struct {
	SessionID int64
}

// String 返回 ActorID 文本表示
func (sessionActorID SessionActorID) String() string {
	return fmt.Sprintf("SessionActor(%d)", sessionActorID.SessionID)
}
