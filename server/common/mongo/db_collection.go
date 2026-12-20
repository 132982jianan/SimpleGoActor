package mongo

import (
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// DbCollection 泛型 MongoDB 集合封装（对齐 Kotlin 版 DbCollection），内置单次操作默认超时，零业务耦合
type DbCollection[ID comparable, Data any] struct {
	collectionName  string
	mongoCollection *mongodriver.Collection
}

// NewDbCollection 创建指定集合名的泛型集合封装
func NewDbCollection[ID comparable, Data any](database *mongodriver.Database, collectionName string) *DbCollection[ID, Data] {
	return &DbCollection[ID, Data]{
		collectionName:  collectionName,
		mongoCollection: database.Collection(collectionName),
	}
}

// FindOne 按主键 _id 查询单条文档，不存在时返回 (nil, nil)
func (dbCollection *DbCollection[ID, Data]) FindOne(id ID) (*Data, error) {
	return dbCollection.FindFirst(bson.M{"_id": id})
}

// FindFirst 按条件查询首条文档，不存在时返回 (nil, nil)
func (dbCollection *DbCollection[ID, Data]) FindFirst(filter any) (*Data, error) {
	dbCtx, cancel := newDBContext()
	defer cancel()

	var doc Data
	err := dbCollection.mongoCollection.FindOne(dbCtx, filter).Decode(&doc)
	if errors.Is(err, mongodriver.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find %s failed: %w", dbCollection.collectionName, err)
	}
	return &doc, nil
}

// Insert 插入新文档；若触发主键/唯一键冲突（E11000）返回 (false, nil) 而非错误
func (dbCollection *DbCollection[ID, Data]) Insert(data *Data) (bool, error) {
	dbCtx, cancel := newDBContext()
	defer cancel()

	if _, err := dbCollection.mongoCollection.InsertOne(dbCtx, data); err != nil {
		if mongodriver.IsDuplicateKeyError(err) {
			return false, nil
		}
		return false, fmt.Errorf("insert %s failed: %w", dbCollection.collectionName, err)
	}
	return true, nil
}

// Replace 按主键 _id 全量替换文档（upsert = true）
func (dbCollection *DbCollection[ID, Data]) Replace(id ID, data *Data) error {
	dbCtx, cancel := newDBContext()
	defer cancel()

	replaceOptions := options.Replace().SetUpsert(true)
	if _, err := dbCollection.mongoCollection.ReplaceOne(dbCtx, bson.M{"_id": id}, data, replaceOptions); err != nil {
		return fmt.Errorf("replace %s id=%v failed: %w", dbCollection.collectionName, id, err)
	}
	return nil
}

// UpdateOne 按条件更新单条文档（支持 bson.M 或聚合管道 mongo.Pipeline），返回实际修改条数
func (dbCollection *DbCollection[ID, Data]) UpdateOne(filter any, update any) (int64, error) {
	dbCtx, cancel := newDBContext()
	defer cancel()

	updateResult, err := dbCollection.mongoCollection.UpdateOne(dbCtx, filter, update)
	if err != nil {
		return 0, fmt.Errorf("update %s failed: %w", dbCollection.collectionName, err)
	}
	return updateResult.ModifiedCount, nil
}

// FindOneAndUpdate 原子查找并更新单条文档，返回更新后的文档；未命中时返回 (nil, nil)
func (dbCollection *DbCollection[ID, Data]) FindOneAndUpdate(filter any, update any, upsert bool) (*Data, error) {
	dbCtx, cancel := newDBContext()
	defer cancel()

	var updated Data
	findOptions := options.FindOneAndUpdate().
		SetUpsert(upsert).
		SetReturnDocument(options.After)
	err := dbCollection.mongoCollection.FindOneAndUpdate(dbCtx, filter, update, findOptions).Decode(&updated)
	if errors.Is(err, mongodriver.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("findOneAndUpdate %s failed: %w", dbCollection.collectionName, err)
	}
	return &updated, nil
}

// CreateUniqueIndex 创建唯一索引
func (dbCollection *DbCollection[ID, Data]) CreateUniqueIndex(indexName string, keys bson.D) error {
	dbCtx, cancel := newDBContext()
	defer cancel()

	indexModel := mongodriver.IndexModel{
		Keys:    keys,
		Options: options.Index().SetUnique(true).SetName(indexName),
	}
	if _, err := dbCollection.mongoCollection.Indexes().CreateOne(dbCtx, indexModel); err != nil {
		return fmt.Errorf("create unique index %s on %s failed: %w", indexName, dbCollection.collectionName, err)
	}
	return nil
}
