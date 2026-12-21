package db

/*
账号在某一常规区服下的角色索引摘要
*/
type DbAccountRole struct {
	PlayerID        int64  `bson:"player_id" json:"playerId"`                //玩家唯一 ID
	HomeSectorID    int32  `bson:"home_sector_id" json:"homeSectorId"`       //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	CurrentServerID int32  `bson:"current_server_id" json:"currentServerId"` //玩家当前所在活跃游戏服 ID（含 KvK 1001）
	Nickname        string `bson:"nickname" json:"nickname"`                 //玩家角色昵称
	CastleLevel     int32  `bson:"castle_level" json:"castleLevel"`          //CastleLevel 字段数据
	Power           int64  `bson:"power" json:"power"`                       //综合战力数值
}

/*
账号全局主档与跨服在线占位文档（位于 simplegoactor_global.db_account）
*/
type DbAccount struct {
	Account        string          `bson:"_id" json:"account"`                     //玩家登录账号名
	OnlineServerID int32           `bson:"online_server_id" json:"onlineServerId"` //账号当前在线登录的游戏服 ID
	OnlinePlayerID int64           `bson:"online_player_id" json:"onlinePlayerId"` //账号当前在线绑定的玩家 ID
	LoginAt        int64           `bson:"login_at" json:"loginAt"`                //最近登录时间戳（毫秒）
	Players        []DbAccountRole `bson:"players" json:"players"`                 //玩家集合或列表
	CreatedAt      int64           `bson:"created_at" json:"createdAt"`            //记录创建时间戳（毫秒）
	UpdatedAt      int64           `bson:"updated_at" json:"updatedAt"`            //记录最近更新时间戳（毫秒）
}

/*
功能: FindRoleByHomeSector 按归属区服查找已有角色摘要
*/
func (dbAccount *DbAccount) FindRoleByHomeSector(homeSectorID int32) *DbAccountRole {
	for i := range dbAccount.Players {
		if dbAccount.Players[i].HomeSectorID == homeSectorID {
			return &dbAccount.Players[i]
		}
	}
	return nil
}

/*
功能: FindRoleByPlayerID 按玩家 ID 查找角色摘要
*/
func (dbAccount *DbAccount) FindRoleByPlayerID(playerID int64) *DbAccountRole {
	for i := range dbAccount.Players {
		if dbAccount.Players[i].PlayerID == playerID {
			return &dbAccount.Players[i]
		}
	}
	return nil
}
