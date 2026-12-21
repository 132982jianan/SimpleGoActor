package db

/*
DbAllianceApply 强类型查询与更新字段集合
*/
type DbAllianceApplyFields struct {
	ID         Field[DbAllianceApply, string] //申请记录 ID（主键 _id）
	AllianceID Field[DbAllianceApply, int64]  //联盟唯一 ID
	PlayerID   Field[DbAllianceApply, int64]  //玩家唯一 ID
	Nickname   Field[DbAllianceApply, string] //玩家角色昵称
	Power      Field[DbAllianceApply, int64]  //综合战力数值
	Message    Field[DbAllianceApply, string] //入盟申请附言
	AppliedAt  Field[DbAllianceApply, int64]  //申请时间戳（毫秒）
}

// DbAllianceApplyField DbAllianceApply 强类型字段单例
var DbAllianceApplyField = DbAllianceApplyFields{
	ID:         Field[DbAllianceApply, string]{Name: "_id"},
	AllianceID: Field[DbAllianceApply, int64]{Name: "AllianceID"},
	PlayerID:   Field[DbAllianceApply, int64]{Name: "PlayerID"},
	Nickname:   Field[DbAllianceApply, string]{Name: "Nickname"},
	Power:      Field[DbAllianceApply, int64]{Name: "Power"},
	Message:    Field[DbAllianceApply, string]{Name: "Message"},
	AppliedAt:  Field[DbAllianceApply, int64]{Name: "AppliedAt"},
}
