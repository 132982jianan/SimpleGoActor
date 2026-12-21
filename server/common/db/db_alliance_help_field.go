package db

/*
DbAllianceHelp 强类型查询与更新字段集合
*/
type DbAllianceHelpFields struct {
	HelpID          Field[DbAllianceHelp, string]  //帮助记录 ID（主键 _id）
	AllianceID      Field[DbAllianceHelp, int64]   //联盟唯一 ID
	PlayerID        Field[DbAllianceHelp, int64]   //玩家唯一 ID
	Nickname        Field[DbAllianceHelp, string]  //玩家角色昵称
	CurrentServerID Field[DbAllianceHelp, int32]   //玩家当前所在活跃游戏服 ID
	QueueID         Field[DbAllianceHelp, string]  //内城队列唯一 ID
	QueueType       Field[DbAllianceHelp, int32]   //内城队列类型
	HelpCount       Field[DbAllianceHelp, int32]   //当前已获得帮助次数
	MaxHelpCount    Field[DbAllianceHelp, int32]   //最大可接受帮助次数
	HelperIDs       Field[DbAllianceHelp, []int64] //已协助盟友玩家 ID 列表
	CreatedAt       Field[DbAllianceHelp, int64]   //记录创建时间戳（毫秒）
}

// DbAllianceHelpField DbAllianceHelp 强类型字段单例
var DbAllianceHelpField = DbAllianceHelpFields{
	HelpID:          Field[DbAllianceHelp, string]{Name: "_id"},
	AllianceID:      Field[DbAllianceHelp, int64]{Name: "AllianceID"},
	PlayerID:        Field[DbAllianceHelp, int64]{Name: "PlayerID"},
	Nickname:        Field[DbAllianceHelp, string]{Name: "Nickname"},
	CurrentServerID: Field[DbAllianceHelp, int32]{Name: "CurrentServerID"},
	QueueID:         Field[DbAllianceHelp, string]{Name: "QueueID"},
	QueueType:       Field[DbAllianceHelp, int32]{Name: "QueueType"},
	HelpCount:       Field[DbAllianceHelp, int32]{Name: "HelpCount"},
	MaxHelpCount:    Field[DbAllianceHelp, int32]{Name: "MaxHelpCount"},
	HelperIDs:       Field[DbAllianceHelp, []int64]{Name: "HelperIDs"},
	CreatedAt:       Field[DbAllianceHelp, int64]{Name: "CreatedAt"},
}
