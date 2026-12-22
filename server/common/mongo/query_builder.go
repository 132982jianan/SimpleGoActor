package mongo

import (
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	sortOrderAsc  int32 = 1  //升序排序方向
	sortOrderDesc int32 = -1 //降序排序方向
)

/*
功能: All 构造匹配集合中全部文档的空查询条件
*/
func All[Doc any]() Filter[Doc] {
	return Filter[Doc]{Doc: bson.D{}}
}

/*
功能: Eq 构造强类型等值查询条件（直接引用结构体字段指针，零硬编码）
*/
func Eq[Doc any, T any](schemaDocument *Doc, fieldPointer *T, value T) Filter[Doc] {
	return Filter[Doc]{Doc: bson.D{{Key: resolveFieldName(schemaDocument, fieldPointer), Value: value}}}
}

/*
功能: Ne 构造强类型不等查询条件（$ne）
*/
func Ne[Doc any, T any](schemaDocument *Doc, fieldPointer *T, value T) Filter[Doc] {
	return Filter[Doc]{Doc: bson.D{{Key: resolveFieldName(schemaDocument, fieldPointer), Value: bson.D{{Key: "$ne", Value: value}}}}}
}

/*
功能: In 构造强类型集合包含查询条件（$in）
*/
func In[Doc any, T any](schemaDocument *Doc, fieldPointer *T, values []T) Filter[Doc] {
	return Filter[Doc]{Doc: bson.D{{Key: resolveFieldName(schemaDocument, fieldPointer), Value: bson.D{{Key: "$in", Value: values}}}}}
}

/*
功能: Gt 构造强类型大于查询条件（$gt）
*/
func Gt[Doc any, T any](schemaDocument *Doc, fieldPointer *T, value T) Filter[Doc] {
	return Filter[Doc]{Doc: bson.D{{Key: resolveFieldName(schemaDocument, fieldPointer), Value: bson.D{{Key: "$gt", Value: value}}}}}
}

/*
功能: Gte 构造强类型大于等于查询条件（$gte）
*/
func Gte[Doc any, T any](schemaDocument *Doc, fieldPointer *T, value T) Filter[Doc] {
	return Filter[Doc]{Doc: bson.D{{Key: resolveFieldName(schemaDocument, fieldPointer), Value: bson.D{{Key: "$gte", Value: value}}}}}
}

/*
功能: Lt 构造强类型小于查询条件（$lt）
*/
func Lt[Doc any, T any](schemaDocument *Doc, fieldPointer *T, value T) Filter[Doc] {
	return Filter[Doc]{Doc: bson.D{{Key: resolveFieldName(schemaDocument, fieldPointer), Value: bson.D{{Key: "$lt", Value: value}}}}}
}

/*
功能: Lte 构造强类型小于等于查询条件（$lte）
*/
func Lte[Doc any, T any](schemaDocument *Doc, fieldPointer *T, value T) Filter[Doc] {
	return Filter[Doc]{Doc: bson.D{{Key: resolveFieldName(schemaDocument, fieldPointer), Value: bson.D{{Key: "$lte", Value: value}}}}}
}

/*
功能: EqElem 构造强类型数组元素子字段等值匹配条件（如 Players.PlayerID）
*/
func EqElem[Doc any, Elem any, T any](schemaDocument *Doc, sliceFieldPointer *[]Elem, elementSchema *Elem, elementFieldPointer *T, value T) Filter[Doc] {
	fieldPath := resolveFieldName(schemaDocument, sliceFieldPointer) + "." + resolveFieldName(elementSchema, elementFieldPointer)
	return Filter[Doc]{Doc: bson.D{{Key: fieldPath, Value: value}}}
}

/*
功能: And 组合多个强类型查询条件（键名无冲突时扁平合并，存在同字段或逻辑算子冲突时自动使用 $and）
*/
func And[Doc any](filters ...Filter[Doc]) Filter[Doc] {
	// 1. 过滤掉空条件并检测键名是否冲突
	nonEmptyDocuments := make([]bson.D, 0, len(filters))
	seenKeys := make(map[string]struct{}, len(filters))
	hasConflict := false
	for _, filter := range filters {
		if len(filter.Doc) == 0 {
			continue
		}
		nonEmptyDocuments = append(nonEmptyDocuments, filter.Doc)
		for _, bsonElement := range filter.Doc {
			if strings.HasPrefix(bsonElement.Key, "$") {
				hasConflict = true
			}
			if _, exists := seenKeys[bsonElement.Key]; exists {
				hasConflict = true
			}
			seenKeys[bsonElement.Key] = struct{}{}
		}
	}
	if len(nonEmptyDocuments) == 0 {
		return Filter[Doc]{Doc: bson.D{}}
	}

	// 2. 键名冲突时使用 $and 包装，否则直接扁平拼接
	if hasConflict {
		return Filter[Doc]{Doc: bson.D{{Key: "$and", Value: nonEmptyDocuments}}}
	}
	mergedDocument := make(bson.D, 0, len(seenKeys))
	for _, subDocument := range nonEmptyDocuments {
		mergedDocument = append(mergedDocument, subDocument...)
	}
	return Filter[Doc]{Doc: mergedDocument}
}

/*
功能: Or 组合多个强类型或查询条件（$or）
*/
func Or[Doc any](filters ...Filter[Doc]) Filter[Doc] {
	nonEmptyDocuments := make([]bson.D, 0, len(filters))
	for _, filter := range filters {
		if len(filter.Doc) > 0 {
			nonEmptyDocuments = append(nonEmptyDocuments, filter.Doc)
		}
	}
	if len(nonEmptyDocuments) == 0 {
		return Filter[Doc]{Doc: bson.D{}}
	}
	return Filter[Doc]{Doc: bson.D{{Key: "$or", Value: nonEmptyDocuments}}}
}

/*
功能: Assign 构造单个强类型字段赋值项
*/
func Assign[Doc any, T any](schemaDocument *Doc, fieldPointer *T, value T) FieldAssign[Doc] {
	return FieldAssign[Doc]{Elem: bson.E{Key: resolveFieldName(schemaDocument, fieldPointer), Value: value}}
}

/*
功能: AssignPos 构造强类型数组位置操作符子字段赋值项（如 Players.$.CurrentServerID）
*/
func AssignPos[Doc any, Elem any, T any](schemaDocument *Doc, sliceFieldPointer *[]Elem, elementSchema *Elem, elementFieldPointer *T, value T) FieldAssign[Doc] {
	fieldPath := resolveFieldName(schemaDocument, sliceFieldPointer) + ".$." + resolveFieldName(elementSchema, elementFieldPointer)
	return FieldAssign[Doc]{Elem: bson.E{Key: fieldPath, Value: value}}
}

/*
功能: Set 构造强类型 $set 更新语句
*/
func Set[Doc any](assigns ...FieldAssign[Doc]) Update[Doc] {
	setDocument := make(bson.D, 0, len(assigns))
	for _, assign := range assigns {
		setDocument = append(setDocument, assign.Elem)
	}
	return Update[Doc]{Doc: bson.D{{Key: "$set", Value: setDocument}}}
}

/*
功能: Inc 构造强类型 $inc 自增更新语句
*/
func Inc[Doc any](assigns ...FieldAssign[Doc]) Update[Doc] {
	incDocument := make(bson.D, 0, len(assigns))
	for _, assign := range assigns {
		incDocument = append(incDocument, assign.Elem)
	}
	return Update[Doc]{Doc: bson.D{{Key: "$inc", Value: incDocument}}}
}

/*
功能: CombineUpdates 合并多个不同更新算子（如 Set 与 Inc）为单一更新语句
*/
func CombineUpdates[Doc any](updates ...Update[Doc]) Update[Doc] {
	mergedDocument := make(bson.D, 0, len(updates))
	for _, update := range updates {
		mergedDocument = append(mergedDocument, update.Doc...)
	}
	return Update[Doc]{Doc: mergedDocument}
}

/*
功能: Asc 构造强类型升序排序或索引键
*/
func Asc[Doc any, T any](schemaDocument *Doc, fieldPointer *T) SortKey[Doc] {
	return SortKey[Doc]{Elem: bson.E{Key: resolveFieldName(schemaDocument, fieldPointer), Value: sortOrderAsc}}
}

/*
功能: Desc 构造强类型降序排序或索引键
*/
func Desc[Doc any, T any](schemaDocument *Doc, fieldPointer *T) SortKey[Doc] {
	return SortKey[Doc]{Elem: bson.E{Key: resolveFieldName(schemaDocument, fieldPointer), Value: sortOrderDesc}}
}

/*
功能: SortBy 组合多个强类型排序或索引键
*/
func SortBy[Doc any](keys ...SortKey[Doc]) Sort[Doc] {
	sortDocument := make(bson.D, 0, len(keys))
	for _, key := range keys {
		sortDocument = append(sortDocument, key.Elem)
	}
	return Sort[Doc]{Doc: sortDocument}
}

/*
功能: NoSort 构造无排序要求的空排序条件
*/
func NoSort[Doc any]() Sort[Doc] {
	return Sort[Doc]{}
}
