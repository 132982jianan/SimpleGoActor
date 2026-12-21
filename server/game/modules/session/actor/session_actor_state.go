package actor

/*
会话底层连接写回抽象，避免 session/actor 反向依赖 network 包
*/
type SessionConnWriter interface {
	SendClientMsg(msgID int32, seq int32, body []byte) error
	Close()
}

/*
单个客户端长连接的内存状态
*/
type SessionActorState struct {
	SessionID  int64             //客户端 WebSocket 会话唯一 ID
	RemoteAddr string            //客户端网络远端地址
	ConnWriter SessionConnWriter //ConnWriter 字段数据
	Account    string            //玩家登录账号名
	PlayerID   int64             //玩家唯一 ID
}
