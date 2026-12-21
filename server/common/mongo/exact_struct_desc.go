package mongo

/*
精确字段名 BSON 编解码器中的结构体缓存描述
*/
type exactStructDesc struct {
	Fields      []exactFieldDesc          //按声明顺序排列的可编解码字段列表
	FieldByName map[string]exactFieldDesc //按 MongoDB 文档键名索引的字段映射
}
