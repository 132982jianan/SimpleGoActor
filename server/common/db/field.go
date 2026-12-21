package db

import "reflect"

/*
强类型 MongoDB 字段描述器（Doc 约束所属文档类型，T 约束字段值类型）
*/
type Field[Doc any, T any] struct {
	Name string //MongoDB BSON 字段名（除主键 _id 外与 Go 结构体字段名完全一致）
}

/*
功能: BsonName 返回该字段对应的 MongoDB BSON 键名
*/
func (field Field[Doc, T]) BsonName() string {
	return field.Name
}

/*
功能: DocType 返回字段所属文档结构体的反射类型
*/
func (field Field[Doc, T]) DocType() reflect.Type {
	return reflect.TypeFor[Doc]()
}

/*
功能: ValueType 返回字段值的反射类型
*/
func (field Field[Doc, T]) ValueType() reflect.Type {
	return reflect.TypeFor[T]()
}

/*
功能: ArrayElemField 构造文档切片字段中子元素字段的匹配路径（如 Players.PlayerID）
*/
func ArrayElemField[Doc any, Elem any, T any](sliceField Field[Doc, []Elem], elemField Field[Elem, T]) Field[Doc, T] {
	return Field[Doc, T]{
		Name: sliceField.Name + "." + elemField.Name,
	}
}

/*
功能: ArrayPosField 构造文档切片字段中位置操作符更新路径（如 Players.$.CurrentServerID）
*/
func ArrayPosField[Doc any, Elem any, T any](sliceField Field[Doc, []Elem], elemField Field[Elem, T]) Field[Doc, T] {
	return Field[Doc, T]{
		Name: sliceField.Name + ".$." + elemField.Name,
	}
}
