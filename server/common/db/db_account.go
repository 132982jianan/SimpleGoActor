package db

import accountsub "simplegoactor/server/common/db/subdoc/account"

/*
账号全局主档与跨服在线占位文档（位于 simplegoactor_global.db_account）
*/
type DbAccount struct {
	Account        string                   `bson:"_id" json:"account"`                     //玩家登录账号名
	OnlineServerID int32                    `bson:"online_server_id" json:"onlineServerId"` //账号当前在线登录的游戏服 ID
	OnlinePlayerID int64                    `bson:"online_player_id" json:"onlinePlayerId"` //账号当前在线绑定的玩家 ID
	LoginAt        int64                    `bson:"login_at" json:"loginAt"`                //最近登录时间戳（毫秒）
	Players        []accountsub.AccountRole `bson:"players" json:"players"`                 //玩家角色索引摘要列表
	CreatedAt      int64                    `bson:"created_at" json:"createdAt"`            //记录创建时间戳（毫秒）
	UpdatedAt      int64                    `bson:"updated_at" json:"updatedAt"`            //记录最近更新时间戳（毫秒）
}

/*
功能: FindRoleByHomeSector 按归属区服查找已有角色摘要
*/
func (dbAccount *DbAccount) FindRoleByHomeSector(homeSectorID int32) *accountsub.AccountRole {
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
func (dbAccount *DbAccount) FindRoleByPlayerID(playerID int64) *accountsub.AccountRole {
	for i := range dbAccount.Players {
		if dbAccount.Players[i].PlayerID == playerID {
			return &dbAccount.Players[i]
		}
	}
	return nil
}
