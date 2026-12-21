package actor

/*
账号在线占位状态
*/
type AccountActorState struct {
	Account     string //玩家登录账号名
	SessionID   int64  //客户端 WebSocket 会话唯一 ID
	PlayerID    int64  //玩家唯一 ID
	ClaimedInDB bool   //ClaimedInDB 字段数据
}
