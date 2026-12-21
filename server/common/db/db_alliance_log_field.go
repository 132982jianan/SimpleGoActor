package db

/*
DbAllianceLog 强类型查询与更新字段集合
*/
type DbAllianceLogFields struct {
	ID         Field[DbAllianceLog, string] //日志记录 ID（主键 _id）
	AllianceID Field[DbAllianceLog, int64]  //联盟唯一 ID
	Content    Field[DbAllianceLog, string] //日志正文内容
	CreatedAt  Field[DbAllianceLog, int64]  //记录创建时间戳（毫秒）
}

// DbAllianceLogField DbAllianceLog 强类型字段单例
var DbAllianceLogField = DbAllianceLogFields{
	ID:         Field[DbAllianceLog, string]{Name: "_id"},
	AllianceID: Field[DbAllianceLog, int64]{Name: "AllianceID"},
	Content:    Field[DbAllianceLog, string]{Name: "Content"},
	CreatedAt:  Field[DbAllianceLog, int64]{Name: "CreatedAt"},
}
