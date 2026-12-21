package mongo

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// dbStructPkgPrefix 数据库持久化结构体所在包路径前缀（仅对项目 db 及 subdoc 结构体启用原名编解码）
const dbStructPkgPrefix = "simplegoactor/server/common/db"

/*
数据库文档精确字段名 BSON 编解码器：
对 simplegoactor/server/common/db 及其 subdoc 子包下的结构体，未显式指定 bson 名称时原样保留 Go 字段名（如 OnlineServerID），
避免 MongoDB 驱动默认转全小写导致代码与库表命名分裂；其他外部结构体透传默认编解码器。
*/
type ExactNameStructCodec struct {
	fallbackEncoder bson.ValueEncoder //非 db 包结构体使用的官方默认编码器
	fallbackDecoder bson.ValueDecoder //非 db 包结构体使用的官方默认解码器
	descCache       sync.Map          //结构体类型到 exactStructDesc 的并发安全缓存
}

/*
功能: NewBSONRegistry 构建注册了精确字段名编解码器的 MongoDB BSON Registry
*/
func NewBSONRegistry() *bson.Registry {
	// 1. 基于官方默认 Registry 提取原始 reflect.Struct 编解码器作为兜底实现
	registry := bson.NewRegistry()
	probeType := reflect.TypeFor[exactStructDesc]()
	fallbackEncoder, _ := registry.LookupEncoder(probeType)
	fallbackDecoder, _ := registry.LookupDecoder(probeType)

	// 2. 注册 ExactNameStructCodec 接管数据库结构体的原名编解码
	exactCodec := &ExactNameStructCodec{
		fallbackEncoder: fallbackEncoder,
		fallbackDecoder: fallbackDecoder,
	}
	registry.RegisterKindEncoder(reflect.Struct, exactCodec)
	registry.RegisterKindDecoder(reflect.Struct, exactCodec)
	return registry
}

/*
功能: isManagedDBStruct 判断目标类型是否属于本项目 common/db 持久化结构体
*/
func isManagedDBStruct(structType reflect.Type) bool {
	pkgPath := structType.PkgPath()
	return pkgPath == dbStructPkgPrefix || strings.HasPrefix(pkgPath, dbStructPkgPrefix+"/")
}

/*
功能: parseExactBsonTag 解析结构体字段的 bson tag（无显式名称时原样保留 Go 字段名）
*/
func parseExactBsonTag(structField reflect.StructField) (bsonName string, omitEmpty bool, skip bool) {
	rawTag := structField.Tag.Get("bson")
	if rawTag == "-" {
		return "", false, true
	}
	bsonName = structField.Name
	if rawTag == "" {
		return bsonName, false, false
	}
	parts := strings.Split(rawTag, ",")
	if parts[0] != "" {
		bsonName = parts[0]
	}
	for index := 1; index < len(parts); index++ {
		if parts[index] == "omitempty" {
			omitEmpty = true
		}
	}
	return bsonName, omitEmpty, false
}

/*
功能: isEmptyFieldValue 判断字段值在 omitempty 语义下是否为空
*/
func isEmptyFieldValue(fieldVal reflect.Value) bool {
	switch fieldVal.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return fieldVal.Len() == 0
	default:
		return fieldVal.IsZero()
	}
}

/*
功能: describeStruct 解析并缓存数据库结构体的字段编解码描述
*/
func (exactNameStructCodec *ExactNameStructCodec) describeStruct(registry *bson.Registry, structType reflect.Type) (*exactStructDesc, error) {
	if cached, ok := exactNameStructCodec.descCache.Load(structType); ok {
		return cached.(*exactStructDesc), nil
	}

	// 1. 遍历全部导出字段并按精确名称规则解析 BSON 键名与子编解码器
	numField := structType.NumField()
	fields := make([]exactFieldDesc, 0, numField)
	fieldByName := make(map[string]exactFieldDesc, numField)
	for index := 0; index < numField; index++ {
		structField := structType.Field(index)
		if !structField.IsExported() {
			continue
		}
		bsonName, omitEmpty, skip := parseExactBsonTag(structField)
		if skip {
			continue
		}
		encoder, err := registry.LookupEncoder(structField.Type)
		if err != nil {
			return nil, fmt.Errorf("lookup bson encoder for %s.%s failed: %w", structType.Name(), structField.Name, err)
		}
		decoder, err := registry.LookupDecoder(structField.Type)
		if err != nil {
			return nil, fmt.Errorf("lookup bson decoder for %s.%s failed: %w", structType.Name(), structField.Name, err)
		}
		fieldDesc := exactFieldDesc{
			Index:     index,
			BsonName:  bsonName,
			OmitEmpty: omitEmpty,
			Encoder:   encoder,
			Decoder:   decoder,
		}
		fields = append(fields, fieldDesc)
		fieldByName[bsonName] = fieldDesc
	}

	// 2. 写入并发安全缓存并返回
	structDesc := &exactStructDesc{
		Fields:      fields,
		FieldByName: fieldByName,
	}
	actual, _ := exactNameStructCodec.descCache.LoadOrStore(structType, structDesc)
	return actual.(*exactStructDesc), nil
}

/*
功能: EncodeValue 将数据库结构体按原字段名编码为 BSON 文档
*/
func (exactNameStructCodec *ExactNameStructCodec) EncodeValue(encodeCtx bson.EncodeContext, valueWriter bson.ValueWriter, val reflect.Value) error {
	if !val.IsValid() || val.Kind() != reflect.Struct {
		return bson.ValueEncoderError{Name: "ExactNameStructCodec.EncodeValue", Kinds: []reflect.Kind{reflect.Struct}, Received: val}
	}
	if !isManagedDBStruct(val.Type()) {
		return exactNameStructCodec.fallbackEncoder.EncodeValue(encodeCtx, valueWriter, val)
	}

	// 1. 获取结构体字段描述并开启文档写入器
	structDesc, err := exactNameStructCodec.describeStruct(encodeCtx.Registry, val.Type())
	if err != nil {
		return err
	}
	docWriter, err := valueWriter.WriteDocument()
	if err != nil {
		return err
	}

	// 2. 顺序写入全部字段键值对并关闭文档
	for _, fieldDesc := range structDesc.Fields {
		fieldVal := val.Field(fieldDesc.Index)
		if fieldDesc.OmitEmpty && isEmptyFieldValue(fieldVal) {
			continue
		}
		elemWriter, err := docWriter.WriteDocumentElement(fieldDesc.BsonName)
		if err != nil {
			return err
		}
		if err := fieldDesc.Encoder.EncodeValue(encodeCtx, elemWriter, fieldVal); err != nil {
			return err
		}
	}
	return docWriter.WriteDocumentEnd()
}

/*
功能: DecodeValue 将 BSON 文档按原字段名解码回数据库结构体
*/
func (exactNameStructCodec *ExactNameStructCodec) DecodeValue(decodeCtx bson.DecodeContext, valueReader bson.ValueReader, val reflect.Value) error {
	if !val.CanSet() || val.Kind() != reflect.Struct {
		return bson.ValueDecoderError{Name: "ExactNameStructCodec.DecodeValue", Kinds: []reflect.Kind{reflect.Struct}, Received: val}
	}
	if !isManagedDBStruct(val.Type()) {
		return exactNameStructCodec.fallbackDecoder.DecodeValue(decodeCtx, valueReader, val)
	}

	// 1. 处理顶层空文档或嵌入式文档类型校验
	switch readerType := valueReader.Type(); readerType {
	case bson.Type(0), bson.TypeEmbeddedDocument:
	case bson.TypeNull:
		if err := valueReader.ReadNull(); err != nil {
			return err
		}
		val.Set(reflect.Zero(val.Type()))
		return nil
	case bson.TypeUndefined:
		if err := valueReader.ReadUndefined(); err != nil {
			return err
		}
		val.Set(reflect.Zero(val.Type()))
		return nil
	default:
		return fmt.Errorf("cannot decode %v into %s", readerType, val.Type())
	}

	// 2. 遍历 BSON 元素并按精确字段名回填目标结构体
	structDesc, err := exactNameStructCodec.describeStruct(decodeCtx.Registry, val.Type())
	if err != nil {
		return err
	}
	docReader, err := valueReader.ReadDocument()
	if err != nil {
		return err
	}
	for {
		fieldName, elemReader, err := docReader.ReadElement()
		if errors.Is(err, bson.ErrEOD) {
			break
		}
		if err != nil {
			return err
		}
		fieldDesc, exists := structDesc.FieldByName[fieldName]
		if !exists {
			if skipErr := elemReader.Skip(); skipErr != nil {
				return skipErr
			}
			continue
		}
		if err := fieldDesc.Decoder.DecodeValue(decodeCtx, elemReader, val.Field(fieldDesc.Index)); err != nil {
			return fmt.Errorf("decode %s.%s failed: %w", val.Type().Name(), fieldName, err)
		}
	}
	return nil
}
