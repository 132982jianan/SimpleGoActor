package db

/*
DbGlobalClock 强类型查询与更新字段集合
*/
type DbGlobalClockFields struct {
	ID           Field[DbGlobalClock, string] //全局时钟记录主键（主键 _id）
	OffsetMillis Field[DbGlobalClock, int64]  //全局逻辑时钟快进偏移毫秒数
	UpdatedAt    Field[DbGlobalClock, int64]  //记录最近更新时间戳（毫秒）
}

// DbGlobalClockField DbGlobalClock 强类型字段单例
var DbGlobalClockField = DbGlobalClockFields{
	ID:           Field[DbGlobalClock, string]{Name: "_id"},
	OffsetMillis: Field[DbGlobalClock, int64]{Name: "OffsetMillis"},
	UpdatedAt:    Field[DbGlobalClock, int64]{Name: "UpdatedAt"},
}
