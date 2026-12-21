package db

/*
分布式逻辑时钟全局偏移持久文档（位于 simplegoactor_global.db_global_clock）
*/
type DbGlobalClock struct {
	ID           string `bson:"_id"` //实体或 Actor 唯一标识
	OffsetMillis int64               //全局逻辑时钟快进偏移毫秒数
	UpdatedAt    int64               //记录最近更新时间戳（毫秒）
}
