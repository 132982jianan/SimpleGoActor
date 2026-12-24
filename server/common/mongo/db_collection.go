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
	return dbCollection.FindFirst(Filter[Data]{Doc: bson.D{{Key: "_id", Value: id}}})
}

/*
功能: FindFirst 按强类型条件查询首条文档，不存在时返回 (nil, nil)
*/
func (dbCollection *DbCollection[ID, Data]) FindFirst(filter Filter[Data]) (*Data, error) {
	dbContext, cancel := newDBContext()
	defer cancel()

	var document Data
	err := dbCollection.mongoCollection.FindOne(dbContext, filter.Doc).Decode(&document)
	if errors.Is(err, mongodriver.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find %s failed: %w", dbCollection.collectionName, err)
	}
	return &document, nil
}

/*
功能: FindMany 按强类型条件查询多条文档（可选强类型排序和条数限制）
*/
func (dbCollection *DbCollection[ID, Data]) FindMany(filter Filter[Data], sortSpec Sort[Data], limit int64) ([]*Data, error) {
	return dbCollection.FindPage(filter, sortSpec, 0, limit)
}

/*
功能: FindPage 按强类型条件分页查询多条文档（支持 skip 偏移量与 limit 上限）
*/
func (dbCollection *DbCollection[ID, Data]) FindPage(filter Filter[Data], sortSpec Sort[Data], skip int64, limit int64) ([]*Data, error) {
	dbContext, cancel := newDBContext()
	defer cancel()

	findOptions := options.Find()
	if len(sortSpec.Doc) > 0 {
		findOptions.SetSort(sortSpec.Doc)
	}
	if skip > 0 {
		findOptions.SetSkip(skip)
	}
	if limit > 0 {
		findOptions.SetLimit(limit)
	}

	cursor, err := dbCollection.mongoCollection.Find(dbContext, filter.Doc, findOptions)
	if err != nil {
		return nil, fmt.Errorf("findMany %s failed: %w", dbCollection.collectionName, err)
	}
	defer func() { _ = cursor.Close(dbContext) }()

	var results []*Data
	for cursor.Next(dbContext) {
		var document Data
		if decodeError := cursor.Decode(&document); decodeError != nil {
			return nil, fmt.Errorf("decode %s failed: %w", dbCollection.collectionName, decodeError)
		}
		results = append(results, &document)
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
	dbContext, cancel := newDBContext()
	defer cancel()

	if _, err := dbCollection.mongoCollection.InsertOne(dbContext, data); err != nil {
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
	dbContext, cancel := newDBContext()
	defer cancel()

	replaceOptions := options.Replace().SetUpsert(true)
	if _, err := dbCollection.mongoCollection.ReplaceOne(dbContext, bson.M{"_id": id}, data, replaceOptions); err != nil {
		return fmt.Errorf("replace %s id=%v failed: %w", dbCollection.collectionName, id, err)
	}
	return nil
}

/*
功能: UpdateOne 按强类型条件更新单条文档，返回实际修改条数
*/
func (dbCollection *DbCollection[ID, Data]) UpdateOne(filter Filter[Data], update Update[Data]) (int64, error) {
	dbContext, cancel := newDBContext()
	defer cancel()

	updateResult, err := dbCollection.mongoCollection.UpdateOne(dbContext, filter.Doc, update.Doc)
	if err != nil {
		return 0, fmt.Errorf("update %s failed: %w", dbCollection.collectionName, err)
	}
	return updateResult.ModifiedCount, nil
}

/*
功能: UpdateMany 按强类型条件批量更新文档，返回实际修改条数
*/
func (dbCollection *DbCollection[ID, Data]) UpdateMany(filter Filter[Data], update Update[Data]) (int64, error) {
	dbContext, cancel := newDBContext()
	defer cancel()

	updateResult, err := dbCollection.mongoCollection.UpdateMany(dbContext, filter.Doc, update.Doc)
	if err != nil {
		return 0, fmt.Errorf("updateMany %s failed: %w", dbCollection.collectionName, err)
	}
	return updateResult.ModifiedCount, nil
}

/*
功能: FindOneAndUpdate 原子查找并更新单条文档，返回更新后的文档；未命中时返回 (nil, nil)
*/
func (dbCollection *DbCollection[ID, Data]) FindOneAndUpdate(filter Filter[Data], update Update[Data], upsert bool) (*Data, error) {
	dbContext, cancel := newDBContext()
	defer cancel()

	var updatedDocument Data
	findOptions := options.FindOneAndUpdate().
		SetUpsert(upsert).
		SetReturnDocument(options.After)
	err := dbCollection.mongoCollection.FindOneAndUpdate(dbContext, filter.Doc, update.Doc, findOptions).Decode(&updatedDocument)
	if errors.Is(err, mongodriver.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("findOneAndUpdate %s failed: %w", dbCollection.collectionName, err)
	}
	return &updatedDocument, nil
}

/*
功能: DeleteOne 按主键 _id 删除单条文档
*/
func (dbCollection *DbCollection[ID, Data]) DeleteOne(id ID) (int64, error) {
	return dbCollection.DeleteByFilter(Filter[Data]{Doc: bson.D{{Key: "_id", Value: id}}})
}

/*
功能: DeleteByFilter 按强类型条件删除单条文档
*/
func (dbCollection *DbCollection[ID, Data]) DeleteByFilter(filter Filter[Data]) (int64, error) {
	dbContext, cancel := newDBContext()
	defer cancel()

	deleteResult, err := dbCollection.mongoCollection.DeleteOne(dbContext, filter.Doc)
	if err != nil {
		return 0, fmt.Errorf("deleteOne %s failed: %w", dbCollection.collectionName, err)
	}
	return deleteResult.DeletedCount, nil
}

/*
功能: DeleteMany 按强类型条件批量删除文档
*/
func (dbCollection *DbCollection[ID, Data]) DeleteMany(filter Filter[Data]) (int64, error) {
	dbContext, cancel := newDBContext()
	defer cancel()

	deleteResult, err := dbCollection.mongoCollection.DeleteMany(dbContext, filter.Doc)
	if err != nil {
		return 0, fmt.Errorf("deleteMany %s failed: %w", dbCollection.collectionName, err)
	}
	return deleteResult.DeletedCount, nil
}

/*
功能: BulkWriteDeletes 批量按主键删除一页文档（单次网络 RTT，Ordered=false 提升吞吐）
*/
func (dbCollection *DbCollection[ID, Data]) BulkWriteDeletes(deleteIDs []ID) error {
	if len(deleteIDs) == 0 {
		return nil
	}
	// 1. 组装本页 DeleteOneModel 列表
	writeModels := make([]mongodriver.WriteModel, 0, len(deleteIDs))
	for _, deleteID := range deleteIDs {
		writeModels = append(writeModels, mongodriver.NewDeleteOneModel().SetFilter(bson.M{"_id": deleteID}))
	}

	// 2. 执行单次 BulkWrite 批量删除
	dbContext, cancel := newDBContext()
	defer cancel()
	if _, err := dbCollection.mongoCollection.BulkWrite(dbContext, writeModels, options.BulkWrite().SetOrdered(false)); err != nil {
		return fmt.Errorf("bulkWrite deletes %s count=%d failed: %w", dbCollection.collectionName, len(deleteIDs), err)
	}
	return nil
}

/*
功能: BulkWriteUpserts 批量按主键全量替换/插入一页文档（单次网络 RTT，upsert=true）
*/
func (dbCollection *DbCollection[ID, Data]) BulkWriteUpserts(items []BulkUpsertItem[ID, Data]) error {
	if len(items) == 0 {
		return nil
	}
	// 1. 组装本页 ReplaceOneModel(upsert=true) 列表
	writeModels := make([]mongodriver.WriteModel, 0, len(items))
	for _, upsertItem := range items {
		writeModels = append(writeModels, mongodriver.NewReplaceOneModel().
			SetFilter(bson.M{"_id": upsertItem.ID}).
			SetReplacement(upsertItem.Data).
			SetUpsert(true))
	}

	// 2. 执行单次 BulkWrite 批量写回（同一主键已在缓冲区完成去重）
	dbContext, cancel := newDBContext()
	defer cancel()
	if _, err := dbCollection.mongoCollection.BulkWrite(dbContext, writeModels, options.BulkWrite().SetOrdered(false)); err != nil {
		return fmt.Errorf("bulkWrite upserts %s count=%d failed: %w", dbCollection.collectionName, len(items), err)
	}
	return nil
}

/*
功能: Count 按强类型条件统计满足条件的文档数
*/
func (dbCollection *DbCollection[ID, Data]) Count(filter Filter[Data]) (int64, error) {
	dbContext, cancel := newDBContext()
	defer cancel()

	count, err := dbCollection.mongoCollection.CountDocuments(dbContext, filter.Doc)
	if err != nil {
		return 0, fmt.Errorf("count %s failed: %w", dbCollection.collectionName, err)
	}
	return count, nil
}

/*
功能: CreateIndex 创建强类型普通索引
*/
func (dbCollection *DbCollection[ID, Data]) CreateIndex(indexName string, keys Sort[Data]) error {
	dbContext, cancel := newDBContext()
	defer cancel()

	indexModel := mongodriver.IndexModel{
		Keys:    keys.Doc,
		Options: options.Index().SetName(indexName),
	}
	if _, err := dbCollection.mongoCollection.Indexes().CreateOne(dbContext, indexModel); err != nil {
		return fmt.Errorf("create index %s on %s failed: %w", indexName, dbCollection.collectionName, err)
	}
	return nil
}

/*
功能: CreateUniqueIndex 创建强类型唯一索引
*/
func (dbCollection *DbCollection[ID, Data]) CreateUniqueIndex(indexName string, keys Sort[Data]) error {
	dbContext, cancel := newDBContext()
	defer cancel()

	indexModel := mongodriver.IndexModel{
		Keys:    keys.Doc,
		Options: options.Index().SetUnique(true).SetName(indexName),
	}
	if _, err := dbCollection.mongoCollection.Indexes().CreateOne(dbContext, indexModel); err != nil {
		return fmt.Errorf("create unique index %s on %s failed: %w", indexName, dbCollection.collectionName, err)
	}
	return nil
}

/*
功能: CreatePartialUniqueIndex 创建带强类型过滤条件的部分唯一索引（例如仅主城类型防双城）
*/
func (dbCollection *DbCollection[ID, Data]) CreatePartialUniqueIndex(indexName string, keys Sort[Data], partialFilter Filter[Data]) error {
	dbContext, cancel := newDBContext()
	defer cancel()

	indexModel := mongodriver.IndexModel{
		Keys: keys.Doc,
		Options: options.Index().
			SetUnique(true).
			SetName(indexName).
			SetPartialFilterExpression(partialFilter.Doc),
	}
	if _, err := dbCollection.mongoCollection.Indexes().CreateOne(dbContext, indexModel); err != nil {
		return fmt.Errorf("create partial unique index %s on %s failed: %w", indexName, dbCollection.collectionName, err)
	}
	return nil
}
