package db

// DbIdSeq 原子自增序列文档（集合名：db_id_seq）
type DbIdSeq struct {
	Key string `bson:"_id"`
	Seq int64  `bson:"seq"`
}
