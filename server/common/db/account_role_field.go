package db

import accountsub "simplegoactor/server/common/db/subdoc/account"

/*
AccountRole 子文档强类型查询与更新字段集合
*/
type AccountRoleFields struct {
	PlayerID        Field[accountsub.AccountRole, int64]  //玩家唯一 ID
	HomeSectorID    Field[accountsub.AccountRole, int32]  //玩家归属常驻区服 ID
	CurrentServerID Field[accountsub.AccountRole, int32]  //玩家当前所在活跃游戏服 ID
	Nickname        Field[accountsub.AccountRole, string] //玩家角色昵称
	CastleLevel     Field[accountsub.AccountRole, int32]  //主城城堡等级
	Power           Field[accountsub.AccountRole, int64]  //综合战力数值
}

// AccountRoleField AccountRole 子文档强类型字段单例
var AccountRoleField = AccountRoleFields{
	PlayerID:        Field[accountsub.AccountRole, int64]{Name: "PlayerID"},
	HomeSectorID:    Field[accountsub.AccountRole, int32]{Name: "HomeSectorID"},
	CurrentServerID: Field[accountsub.AccountRole, int32]{Name: "CurrentServerID"},
	Nickname:        Field[accountsub.AccountRole, string]{Name: "Nickname"},
	CastleLevel:     Field[accountsub.AccountRole, int32]{Name: "CastleLevel"},
	Power:           Field[accountsub.AccountRole, int64]{Name: "Power"},
}
