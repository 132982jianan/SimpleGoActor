package db

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"

	"simplegoactor/server/common/config"
)

const (
	// CollectionAccount 账号占位集合名
	CollectionAccount = "db_account"
	// CollectionPlayer 玩家主档集合名
	CollectionPlayer = "db_player"
	// CollectionIDSeq 原子自增ID集合名
	CollectionIDSeq = "db_id_seq"
)

// MongoService MongoDB 连接管理服务，实现统一 Lifecycle 接口
type MongoService struct {
	mongoConfig config.MongoConfig
	mongoClient *mongo.Client
	database    *mongo.Database
}

// NewMongoService 创建 MongoDB 连接管理服务
func NewMongoService(mongoConfig config.MongoConfig) *MongoService {
	return &MongoService{mongoConfig: mongoConfig}
}

// Name 返回服务名称
func (mongoService *MongoService) Name() string {
	return "MongoService"
}

// Init 连接 MongoDB 并初始化必要索引
func (mongoService *MongoService) Init(ctx context.Context) error {
	timeoutSec := mongoService.mongoConfig.ConnectTimeoutSec
	if timeoutSec <= 0 {
		timeoutSec = 10
	}
	connectCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(mongoService.mongoConfig.URI)
	mongoClient, err := mongo.Connect(clientOptions)
	if err != nil {
		return fmt.Errorf("connect mongodb failed: %w", err)
	}
	if err := mongoClient.Ping(connectCtx, readpref.Primary()); err != nil {
		_ = mongoClient.Disconnect(context.Background())
		return fmt.Errorf("ping mongodb failed: %w", err)
	}

	mongoService.mongoClient = mongoClient
	mongoService.database = mongoClient.Database(mongoService.mongoConfig.Database)

	if err := mongoService.ensureIndexes(connectCtx); err != nil {
		return fmt.Errorf("ensure mongodb indexes failed: %w", err)
	}

	slog.Info("mongodb connected", "database", mongoService.mongoConfig.Database)
	return nil
}

// Start MongoDB 连接已在 Init 阶段就绪
func (mongoService *MongoService) Start(_ context.Context) error {
	return nil
}

// Stop 断开 MongoDB 客户端连接
func (mongoService *MongoService) Stop(ctx context.Context) error {
	if mongoService.mongoClient == nil {
		return nil
	}
	disconnectCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return mongoService.mongoClient.Disconnect(disconnectCtx)
}

// Collection 返回指定集合句柄
func (mongoService *MongoService) Collection(collectionName string) *mongo.Collection {
	return mongoService.database.Collection(collectionName)
}

func (mongoService *MongoService) ensureIndexes(ctx context.Context) error {
	playerCollection := mongoService.Collection(CollectionPlayer)
	indexModel := mongo.IndexModel{
		Keys: bson.D{
			{Key: "account", Value: 1},
			{Key: "sector_id", Value: 1},
		},
		Options: options.Index().SetUnique(true).SetName("uniq_account_sector"),
	}
	if _, err := playerCollection.Indexes().CreateOne(ctx, indexModel); err != nil {
		return err
	}
	return nil
}
