package db

/*
原子自增序列文档（集合名：db_id_seq）
*/
type DbIdSeq struct {
	Key string `bson:"_id"` //配置键或跳表排序主键
	Seq int64  `bson:"seq"` //消息或事件递增序号
}
