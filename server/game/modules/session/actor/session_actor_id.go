package actor

import "fmt"

/*
客户端会话 ActorID
*/
type SessionActorID struct {
	SessionID int64 //客户端 WebSocket 会话唯一 ID
}

/*
功能: String 返回 ActorID 文本表示
*/
func (sessionActorID SessionActorID) String() string {
	return fmt.Sprintf("SessionActor(%d)", sessionActorID.SessionID)
}
