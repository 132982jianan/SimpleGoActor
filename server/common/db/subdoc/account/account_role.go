package account

/*
账号在某一常规区服下的角色索引摘要
*/
type AccountRole struct {
	PlayerID        int64  `bson:"player_id" json:"playerId"`                //玩家唯一 ID
	HomeSectorID    int32  `bson:"home_sector_id" json:"homeSectorId"`       //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	CurrentServerID int32  `bson:"current_server_id" json:"currentServerId"` //玩家当前所在活跃游戏服 ID（含 KvK 1001）
	Nickname        string `bson:"nickname" json:"nickname"`                 //玩家角色昵称
	CastleLevel     int32  `bson:"castle_level" json:"castleLevel"`          //主城城堡等级
	Power           int64  `bson:"power" json:"power"`                       //综合战力数值
}
