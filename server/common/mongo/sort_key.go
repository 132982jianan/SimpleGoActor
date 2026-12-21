package mongo

import "go.mongodb.org/mongo-driver/v2/bson"

/*
强类型 MongoDB 单个排序或索引键（Doc 约束仅能用于对应集合）
*/
type SortKey[Doc any] struct {
	Elem bson.E //底层排序或索引键值对（1=升序 -1=降序）
}
