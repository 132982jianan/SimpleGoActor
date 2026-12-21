package db

import accountsub "simplegoactor/server/common/db/subdoc/account"

/*
DbAccount 强类型查询与更新字段集合
*/
type DbAccountFields struct {
	Account        Field[DbAccount, string]                   //玩家登录账号名（主键 _id）
	OnlineServerID Field[DbAccount, int32]                    //账号当前在线登录的游戏服 ID
	OnlinePlayerID Field[DbAccount, int64]                    //账号当前在线绑定的玩家 ID
	LoginAt        Field[DbAccount, int64]                    //最近登录时间戳（毫秒）
	Players        Field[DbAccount, []accountsub.AccountRole] //玩家角色索引摘要列表
	CreatedAt      Field[DbAccount, int64]                    //记录创建时间戳（毫秒）
	UpdatedAt      Field[DbAccount, int64]                    //记录最近更新时间戳（毫秒）
}

// DbAccountField DbAccount 强类型字段单例
var DbAccountField = DbAccountFields{
	Account:        Field[DbAccount, string]{Name: "_id"},
	OnlineServerID: Field[DbAccount, int32]{Name: "OnlineServerID"},
	OnlinePlayerID: Field[DbAccount, int64]{Name: "OnlinePlayerID"},
	LoginAt:        Field[DbAccount, int64]{Name: "LoginAt"},
	Players:        Field[DbAccount, []accountsub.AccountRole]{Name: "Players"},
	CreatedAt:      Field[DbAccount, int64]{Name: "CreatedAt"},
	UpdatedAt:      Field[DbAccount, int64]{Name: "UpdatedAt"},
}
