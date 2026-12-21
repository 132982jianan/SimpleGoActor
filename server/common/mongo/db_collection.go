package mongo

import (
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

/*
泛型 MongoDB 集合封装（内置单次操作默认超时，零业务耦合）
*/
type DbCollection[ID comparable, Data any] struct {
	collectionName  string                  //MongoDB 集合名称
	mongoCollection *mongodriver.Collection //绑定的底层 MongoDB 集合句柄
}

/*
功能: NewDbCollection 创建指定集合名的泛型集合封装
*/
func NewDbCollection[ID comparable, Data any](database *mongodriver.Database, collectionName string) *DbCollection[ID, Data] {
	return &DbCollection[ID, Data]{
		collectionName:  collectionName,
		mongoCollection: database.Collection(collectionName),
	}
}

/*
功能: FindOne 按主键 _id 查询单条文档，不存在时返回 (nil, nil)
*/
func (dbCollection *DbCollection[ID, Data]) FindOne(id ID) (*Data, error) {
	return dbCollection.FindFirst(bson.M{"_id": id})
}

/*
功能: FindFirst 按条件查询首条文档，不存在时返回 (nil, nil)
*/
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

/*
功能: FindMany 按条件查询多条文档（可选排序和条数限制）
*/
func (dbCollection *DbCollection[ID, Data]) FindMany(filter any, sortSpec bson.D, limit int64) ([]*Data, error) {
	dbCtx, cancel := newDBContext()
	defer cancel()

	findOpts := options.Find()
	if len(sortSpec) > 0 {
		findOpts.SetSort(sortSpec)
	}
	if limit > 0 {
		findOpts.SetLimit(limit)
	}

	cursor, err := dbCollection.mongoCollection.Find(dbCtx, filter, findOpts)
	if err != nil {
		return nil, fmt.Errorf("findMany %s failed: %w", dbCollection.collectionName, err)
	}
	defer func() { _ = cursor.Close(dbCtx) }()

	var results []*Data
	for cursor.Next(dbCtx) {
		var doc Data
		if decodeErr := cursor.Decode(&doc); decodeErr != nil {
			return nil, fmt.Errorf("decode %s failed: %w", dbCollection.collectionName, decodeErr)
		}
		results = append(results, &doc)
	}
	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor %s failed: %w", dbCollection.collectionName, err)
	}
	return results, nil
}

/*
功能: Insert 插入新文档；若触发主键/唯一键冲突（E11000）返回 (false, nil) 而非错误
*/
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

/*
功能: Replace 按主键 _id 全量替换文档（upsert = true）
*/
func (dbCollection *DbCollection[ID, Data]) Replace(id ID, data *Data) error {
	dbCtx, cancel := newDBContext()
	defer cancel()

	replaceOptions := options.Replace().SetUpsert(true)
	if _, err := dbCollection.mongoCollection.ReplaceOne(dbCtx, bson.M{"_id": id}, data, replaceOptions); err != nil {
		return fmt.Errorf("replace %s id=%v failed: %w", dbCollection.collectionName, id, err)
	}
	return nil
}

/*
功能: UpdateOne 按条件更新单条文档，返回实际修改条数
*/
func (dbCollection *DbCollection[ID, Data]) UpdateOne(filter any, update any) (int64, error) {
	dbCtx, cancel := newDBContext()
	defer cancel()

	updateResult, err := dbCollection.mongoCollection.UpdateOne(dbCtx, filter, update)
	if err != nil {
		return 0, fmt.Errorf("update %s failed: %w", dbCollection.collectionName, err)
	}
	return updateResult.ModifiedCount, nil
}

/*
功能: UpdateMany 按条件批量更新文档，返回实际修改条数
*/
func (dbCollection *DbCollection[ID, Data]) UpdateMany(filter any, update any) (int64, error) {
	dbCtx, cancel := newDBContext()
	defer cancel()

	updateResult, err := dbCollection.mongoCollection.UpdateMany(dbCtx, filter, update)
	if err != nil {
		return 0, fmt.Errorf("updateMany %s failed: %w", dbCollection.collectionName, err)
	}
	return updateResult.ModifiedCount, nil
}

/*
功能: FindOneAndUpdate 原子查找并更新单条文档，返回更新后的文档；未命中时返回 (nil, nil)
*/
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

/*
功能: DeleteOne 按主键 _id 删除单条文档
*/
func (dbCollection *DbCollection[ID, Data]) DeleteOne(id ID) (int64, error) {
	return dbCollection.DeleteByFilter(bson.M{"_id": id})
}

/*
功能: DeleteByFilter 按条件删除单条文档
*/
func (dbCollection *DbCollection[ID, Data]) DeleteByFilter(filter any) (int64, error) {
	dbCtx, cancel := newDBContext()
	defer cancel()

	delResult, err := dbCollection.mongoCollection.DeleteOne(dbCtx, filter)
	if err != nil {
		return 0, fmt.Errorf("deleteOne %s failed: %w", dbCollection.collectionName, err)
	}
	return delResult.DeletedCount, nil
}

/*
功能: DeleteMany 按条件批量删除文档
*/
func (dbCollection *DbCollection[ID, Data]) DeleteMany(filter any) (int64, error) {
	dbCtx, cancel := newDBContext()
	defer cancel()

	delResult, err := dbCollection.mongoCollection.DeleteMany(dbCtx, filter)
	if err != nil {
		return 0, fmt.Errorf("deleteMany %s failed: %w", dbCollection.collectionName, err)
	}
	return delResult.DeletedCount, nil
}

/*
功能: Count 统计满足条件的文档数
*/
func (dbCollection *DbCollection[ID, Data]) Count(filter any) (int64, error) {
	dbCtx, cancel := newDBContext()
	defer cancel()

	count, err := dbCollection.mongoCollection.CountDocuments(dbCtx, filter)
	if err != nil {
		return 0, fmt.Errorf("count %s failed: %w", dbCollection.collectionName, err)
	}
	return count, nil
}

/*
功能: CreateIndex 创建普通索引
*/
func (dbCollection *DbCollection[ID, Data]) CreateIndex(indexName string, keys bson.D) error {
	dbCtx, cancel := newDBContext()
	defer cancel()

	indexModel := mongodriver.IndexModel{
		Keys:    keys,
		Options: options.Index().SetName(indexName),
	}
	if _, err := dbCollection.mongoCollection.Indexes().CreateOne(dbCtx, indexModel); err != nil {
		return fmt.Errorf("create index %s on %s failed: %w", indexName, dbCollection.collectionName, err)
	}
	return nil
}

/*
功能: CreateUniqueIndex 创建唯一索引
*/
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

/*
功能: CreatePartialUniqueIndex 创建带过滤条件的部分唯一索引（例如仅主城类型防双城）
*/
func (dbCollection *DbCollection[ID, Data]) CreatePartialUniqueIndex(indexName string, keys bson.D, partialFilter bson.M) error {
	dbCtx, cancel := newDBContext()
	defer cancel()

	indexModel := mongodriver.IndexModel{
		Keys: keys,
		Options: options.Index().
			SetUnique(true).
			SetName(indexName).
			SetPartialFilterExpression(partialFilter),
	}
	if _, err := dbCollection.mongoCollection.Indexes().CreateOne(dbCtx, indexModel); err != nil {
		return fmt.Errorf("create partial unique index %s on %s failed: %w", indexName, dbCollection.collectionName, err)
	}
	return nil
}
