package db

/*
联盟日志文档（位于 simplegoactor_alliance.db_alliance_log）
*/
type DbAllianceLog struct {
	ID         string `bson:"_id"` //实体或 Actor 唯一标识
	AllianceID int64               //联盟唯一 ID
	Content    string              //文本正文内容
	CreatedAt  int64               //记录创建时间戳（毫秒）
}
