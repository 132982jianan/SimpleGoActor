package db

/*
DbIdSeq 强类型查询与更新字段集合
*/
type DbIdSeqFields struct {
	Key Field[DbIdSeq, string] //序列键名（主键 _id）
	Seq Field[DbIdSeq, int64]  //递增序号值
}

// DbIdSeqField DbIdSeq 强类型字段单例
var DbIdSeqField = DbIdSeqFields{
	Key: Field[DbIdSeq, string]{Name: "_id"},
	Seq: Field[DbIdSeq, int64]{Name: "Seq"},
}
