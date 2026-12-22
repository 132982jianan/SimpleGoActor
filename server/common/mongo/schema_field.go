package mongo

import (
	"fmt"
	"reflect"
	"runtime"
	"sync"
	"unsafe"
)

var (
	schemaSingletonCache sync.Map //map[reflect.Type]any 缓存每种数据库文档类型的只读零值哨兵指针
	fieldOffsetMapCache  sync.Map //map[reflect.Type]map[fieldOffsetKey]string 缓存结构体字段偏移到 BSON 键名的映射
)

/*
功能: Schema 返回指定数据库文档类型的只读零值哨兵指针（仅用于取字段地址，如 &dbAccount.OnlineServerID，严禁修改其成员）
*/
func Schema[Doc any]() *Doc {
	documentType := reflect.TypeFor[Doc]()
	if cached, ok := schemaSingletonCache.Load(documentType); ok {
		return cached.(*Doc)
	}
	instance := new(Doc)
	actual, _ := schemaSingletonCache.LoadOrStore(documentType, instance)
	return actual.(*Doc)
}

/*
功能: collectStructFieldOffsets 递归收集数据库结构体及其嵌套子结构体的字段偏移与精确 BSON 路径映射
*/
func collectStructFieldOffsets(structType reflect.Type, baseOffset uintptr, prefix string, offsetMap map[fieldOffsetKey]string) {
	numField := structType.NumField()
	for index := 0; index < numField; index++ {
		structField := structType.Field(index)
		if !structField.IsExported() {
			continue
		}
		bsonName, _, skip := parseExactBsonTag(structField)
		if skip {
			continue
		}
		fullPath := bsonName
		if prefix != "" {
			fullPath = prefix + "." + bsonName
		}
		fieldOffset := baseOffset + structField.Offset
		offsetMap[fieldOffsetKey{
			Offset:    fieldOffset,
			FieldType: structField.Type,
		}] = fullPath

		if structField.Type.Kind() == reflect.Struct && isManagedDBStruct(structField.Type) {
			collectStructFieldOffsets(structField.Type, fieldOffset, fullPath, offsetMap)
		}
	}
}

/*
功能: loadFieldOffsetMap 获取或构建指定结构体的字段偏移映射表
*/
func loadFieldOffsetMap(documentType reflect.Type) map[fieldOffsetKey]string {
	if cached, ok := fieldOffsetMapCache.Load(documentType); ok {
		return cached.(map[fieldOffsetKey]string)
	}
	offsetMap := make(map[fieldOffsetKey]string, documentType.NumField())
	collectStructFieldOffsets(documentType, 0, "", offsetMap)
	actual, _ := fieldOffsetMapCache.LoadOrStore(documentType, offsetMap)
	return actual.(map[fieldOffsetKey]string)
}

/*
功能: resolveFieldName 根据文档哨兵指针与成员字段指针的偏移差反推出精确 MongoDB 字段名（零手写字符串、零重复声明）
*/
func resolveFieldName[Doc any, T any](schemaDocument *Doc, fieldPointer *T) string {
	if schemaDocument == nil || fieldPointer == nil {
		panic(fmt.Sprintf("mongo: nil doc or field pointer for %v", reflect.TypeFor[Doc]()))
	}
	offset := uintptr(unsafe.Pointer(fieldPointer)) - uintptr(unsafe.Pointer(schemaDocument))
	runtime.KeepAlive(schemaDocument)
	runtime.KeepAlive(fieldPointer)

	documentType := reflect.TypeFor[Doc]()
	fieldType := reflect.TypeFor[T]()
	offsetMap := loadFieldOffsetMap(documentType)
	bsonName, exists := offsetMap[fieldOffsetKey{
		Offset:    offset,
		FieldType: fieldType,
	}]
	if !exists {
		panic(fmt.Sprintf("mongo: field pointer of type %v at offset %d does not match any exported field on %v", fieldType, offset, documentType))
	}
	return bsonName
}
