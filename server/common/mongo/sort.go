package mongo

import "go.mongodb.org/mongo-driver/v2/bson"

/*
强类型 MongoDB 排序与索引键集合（Doc 约束仅能用于对应集合）
*/
type Sort[Doc any] struct {
	Doc bson.D //底层有序排序或索引定义文档
}
