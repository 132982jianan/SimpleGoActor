package mongo

import "reflect"

/*
结构体字段偏移与反射类型联合索引键（用于在 Schema 指针反射中唯一定位任意顶层或嵌套字段）
*/
type fieldOffsetKey struct {
	Offset    uintptr      //字段相对于结构体起始地址的字节偏移量
	FieldType reflect.Type //字段的精确 Go 反射类型
}
