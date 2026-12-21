package db

import (
	"reflect"
	"strings"
	"testing"

	accountsub "simplegoactor/server/common/db/subdoc/account"
)

/*
供单元测试反射读取 Field[Doc, T] 元数据的接口
*/
type typedFieldMeta interface {
	BsonName() string
	DocType() reflect.Type
	ValueType() reflect.Type
}

/*
功能: expectedBsonKey 根据统一大驼峰规则计算结构体字段对应的 BSON 键名（仅显式 bson:"_id" 映射为 _id）
*/
func expectedBsonKey(structField reflect.StructField) string {
	rawTag := structField.Tag.Get("bson")
	if rawTag != "" {
		firstPart := strings.Split(rawTag, ",")[0]
		if firstPart != "" {
			return firstPart
		}
	}
	return structField.Name
}

/*
功能: assertFieldsMatchStruct 反射校验字段描述器结构体与对应 DB 文档结构体在字段数、字段名、BSON 键名与 Go 值类型上 100% 一致
*/
func assertFieldsMatchStruct[Doc any](t *testing.T, fieldHolder any) {
	t.Helper()

	docType := reflect.TypeFor[Doc]()
	holderVal := reflect.ValueOf(fieldHolder)
	holderType := holderVal.Type()

	// 1. 校验结构体没有残留 json tag，且仅允许 _id 或 ,omitempty 的简洁 bson tag
	exportedDocFields := make(map[string]reflect.StructField, docType.NumField())
	for index := 0; index < docType.NumField(); index++ {
		structField := docType.Field(index)
		if !structField.IsExported() {
			continue
		}
		if jsonTag := structField.Tag.Get("json"); jsonTag != "" {
			t.Errorf("%s.%s should not declare redundant json tag %q", docType.Name(), structField.Name, jsonTag)
		}
		if bsonTag := structField.Tag.Get("bson"); bsonTag != "" {
			firstPart := strings.Split(bsonTag, ",")[0]
			if firstPart != "" && firstPart != "_id" {
				t.Errorf("%s.%s should use exact Go field name instead of custom bson rename %q", docType.Name(), structField.Name, bsonTag)
			}
		}
		exportedDocFields[structField.Name] = structField
	}

	// 2. 校验字段集合与文档导出字段数量完全一致
	if holderType.NumField() != len(exportedDocFields) {
		t.Errorf("%s has %d exported fields, but %s defines %d fields",
			docType.Name(), len(exportedDocFields), holderType.Name(), holderType.NumField())
	}

	// 3. 逐字段校验所属文档类型、字段值类型与 BSON 键名
	for index := 0; index < holderType.NumField(); index++ {
		holderField := holderType.Field(index)
		docField, exists := exportedDocFields[holderField.Name]
		if !exists {
			t.Errorf("%s.%s does not exist on %s", holderType.Name(), holderField.Name, docType.Name())
			continue
		}
		meta, ok := holderVal.Field(index).Interface().(typedFieldMeta)
		if !ok {
			t.Errorf("%s.%s does not implement typedFieldMeta", holderType.Name(), holderField.Name)
			continue
		}
		if meta.DocType() != docType {
			t.Errorf("%s.%s DocType=%v, want %v", holderType.Name(), holderField.Name, meta.DocType(), docType)
		}
		if meta.ValueType() != docField.Type {
			t.Errorf("%s.%s ValueType=%v, want %v", holderType.Name(), holderField.Name, meta.ValueType(), docField.Type)
		}
		wantKey := expectedBsonKey(docField)
		if meta.BsonName() != wantKey {
			t.Errorf("%s.%s BsonName=%q, want %q", holderType.Name(), holderField.Name, meta.BsonName(), wantKey)
		}
	}
}

/*
功能: TestAllDbFieldsMatchStructDefinition 强校验全部 15 张 MongoDB 集合主表与子文档的强类型字段描述器与结构体定义完全一致
*/
func TestAllDbFieldsMatchStructDefinition(t *testing.T) {
	assertFieldsMatchStruct[DbAccount](t, DbAccountField)
	assertFieldsMatchStruct[accountsub.AccountRole](t, AccountRoleField)
	assertFieldsMatchStruct[DbAlliance](t, DbAllianceField)
	assertFieldsMatchStruct[DbAllianceApply](t, DbAllianceApplyField)
	assertFieldsMatchStruct[DbAllianceHelp](t, DbAllianceHelpField)
	assertFieldsMatchStruct[DbAllianceLog](t, DbAllianceLogField)
	assertFieldsMatchStruct[DbAllianceMember](t, DbAllianceMemberField)
	assertFieldsMatchStruct[DbGlobalClock](t, DbGlobalClockField)
	assertFieldsMatchStruct[DbIdSeq](t, DbIdSeqField)
	assertFieldsMatchStruct[DbKvkState](t, DbKvkStateField)
	assertFieldsMatchStruct[DbMail](t, DbMailField)
	assertFieldsMatchStruct[DbPlayer](t, DbPlayerField)
	assertFieldsMatchStruct[DbSector](t, DbSectorField)
	assertFieldsMatchStruct[DbSlgMapObj](t, DbSlgMapObjField)
	assertFieldsMatchStruct[DbSlgRank](t, DbSlgRankField)
	assertFieldsMatchStruct[DbSlgTroop](t, DbSlgTroopField)
}
