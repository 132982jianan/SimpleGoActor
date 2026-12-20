package actor

// SessionConnWriter 会话底层连接写回抽象，避免 session/actor 反向依赖 network 包
type SessionConnWriter interface {
	SendClientMsg(msgID int32, seq int32, body []byte) error
	Close()
}

// SessionActorState 单个客户端长连接的内存状态
type SessionActorState struct {
	SessionID  int64
	RemoteAddr string
	ConnWriter SessionConnWriter
	Account    string
	PlayerID   int64
}
