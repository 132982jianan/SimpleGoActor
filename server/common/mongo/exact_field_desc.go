package mongo

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

/*
精确字段名 BSON 编解码器中的单字段元数据描述
*/
type exactFieldDesc struct {
	Index     int               //字段在 Go 结构体中的反射索引位置
	BsonName  string            //MongoDB 文档键名（除显式 bson tag 如 _id 外与 Go 字段名一致）
	OmitEmpty bool              //零值或空集合时是否跳过写入
	Encoder   bson.ValueEncoder //缓存的字段值编码器
	Decoder   bson.ValueDecoder //缓存的字段值解码器
}
