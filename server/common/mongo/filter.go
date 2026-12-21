package mongo

import "go.mongodb.org/mongo-driver/v2/bson"

/*
强类型 MongoDB 查询过滤条件（Doc 约束仅能用于对应集合）
*/
type Filter[Doc any] struct {
	Doc bson.D //底层有序 BSON 过滤文档
}
