package actor

// AccountActorState 账号在线占位状态
type AccountActorState struct {
	Account     string
	SessionID   int64
	PlayerID    int64
	ClaimedInDB bool
}
