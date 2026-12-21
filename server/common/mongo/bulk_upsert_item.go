package mongo

/*
MongoDB 批量写回（BulkWrite）单条 Upsert 文档载体
*/
type BulkUpsertItem[ID comparable, Data any] struct {
	ID   ID    //文档主键 _id
	Data *Data //待全量替换写入的最新文档不可变快照
}
