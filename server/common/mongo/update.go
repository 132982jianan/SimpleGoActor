package mongo

import "go.mongodb.org/mongo-driver/v2/bson"

/*
强类型 MongoDB 更新语句（Doc 约束仅能用于对应集合）
*/
type Update[Doc any] struct {
	Doc bson.D //底层有序 BSON 更新文档
}
