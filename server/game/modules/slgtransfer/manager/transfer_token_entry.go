package manager

/*
目标服内存暂存的 30 秒一次性切服票据（免密无缝接管 PlayerActor）
*/
type TransferTokenEntry struct {
	Token        string //一次性跨服切服登录凭证字符串
	Account      string //玩家登录账号名
	PlayerID     int64  //玩家唯一 ID
	HomeSectorID int32  //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	ExpireAtMs   int64  //票据失效逻辑时间戳（毫秒）
}
