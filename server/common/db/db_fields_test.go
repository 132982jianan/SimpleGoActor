package db

import (
	"reflect"
	"strings"
	"testing"

	accountsub "simplegoactor/server/common/db/subdoc/account"
)

/*
功能: assertCleanDbStructTags 校验数据库结构体为纯数据定义（无业务方法、无冗余 json tag，除主键 _id 外不写自定义 bson 别名）
*/
func assertCleanDbStructTags[Doc any](t *testing.T) {
	t.Helper()

	docType := reflect.TypeFor[Doc]()
	if methodCount := reflect.PointerTo(docType).NumMethod(); methodCount > 0 {
		t.Errorf("%s should be a pure data struct without methods, got %d methods", docType.Name(), methodCount)
	}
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
	}
}

/*
功能: TestAllDbStructsUseUnifiedCleanTags 校验全部 15 张 MongoDB 集合主表与子文档均无冗余 tag 且统一使用 Go 原字段名
*/
func TestAllDbStructsUseUnifiedCleanTags(t *testing.T) {
	assertCleanDbStructTags[DbAccount](t)
	assertCleanDbStructTags[accountsub.AccountRole](t)
	assertCleanDbStructTags[DbAlliance](t)
	assertCleanDbStructTags[DbAllianceApply](t)
	assertCleanDbStructTags[DbAllianceHelp](t)
	assertCleanDbStructTags[DbAllianceLog](t)
	assertCleanDbStructTags[DbAllianceMember](t)
	assertCleanDbStructTags[DbGlobalClock](t)
	assertCleanDbStructTags[DbIdSeq](t)
	assertCleanDbStructTags[DbKvkState](t)
	assertCleanDbStructTags[DbMail](t)
	assertCleanDbStructTags[DbPlayer](t)
	assertCleanDbStructTags[DbSector](t)
	assertCleanDbStructTags[DbSlgMapObj](t)
	assertCleanDbStructTags[DbSlgRank](t)
	assertCleanDbStructTags[DbSlgTroop](t)
}
