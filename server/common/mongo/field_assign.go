package mongo

import "go.mongodb.org/mongo-driver/v2/bson"

/*
强类型 MongoDB 单字段赋值项（用于 Set / Inc 等更新算子）
*/
type FieldAssign[Doc any] struct {
	Elem bson.E //底层字段键值对
}
