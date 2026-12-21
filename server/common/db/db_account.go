package db

import accountsub "simplegoactor/server/common/db/subdoc/account"

/*
账号全局主档与跨服在线占位文档（位于 simplegoactor_global.db_account）
*/
type DbAccount struct {
	Account        string `bson:"_id"`      //玩家登录账号名
	OnlineServerID int32                    //账号当前在线登录的游戏服 ID
	OnlinePlayerID int64                    //账号当前在线绑定的玩家 ID
	LoginAt        int64                    //最近登录时间戳（毫秒）
	Players        []accountsub.AccountRole //玩家角色索引摘要列表
	CreatedAt      int64                    //记录创建时间戳（毫秒）
	UpdatedAt      int64                    //记录最近更新时间戳（毫秒）
}
