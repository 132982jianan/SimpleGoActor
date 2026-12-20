package mongo

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
)

// defaultDBTimeout 数据库单次操作默认超时时间
const defaultDBTimeout = 10 * time.Second

func newDBContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), defaultDBTimeout)
}

// MongoService MongoDB 连接管理服务，实现统一 Lifecycle 接口
type MongoService struct {
	appConfig *config.AppConfig `inject:""`

	mongoClient *mongodriver.Client
	database    *mongodriver.Database
}

// Name 返回服务名称
func (mongoService *MongoService) Name() string {
	return "MongoService"
}

// Order 返回数据库层启动优先级（最先初始化、最后关闭，确保停服刷盘期间数据库可用）
func (mongoService *MongoService) Order() int {
	return di.OrderDatabase
}

// Init 连接 MongoDB、注册全部 DbCollection 并初始化必要索引
func (mongoService *MongoService) Init() error {
	mongoConfig := mongoService.appConfig.Mongo
	timeoutSec := mongoConfig.ConnectTimeoutSec
	if timeoutSec <= 0 {
		timeoutSec = 10
	}
	connectCtx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(mongoConfig.URI)
	mongoClient, err := mongodriver.Connect(clientOptions)
	if err != nil {
		return fmt.Errorf("connect mongodb failed: %w", err)
	}
	if err := mongoClient.Ping(connectCtx, readpref.Primary()); err != nil {
		_ = mongoClient.Disconnect(context.Background())
		return fmt.Errorf("ping mongodb failed: %w", err)
	}

	mongoService.mongoClient = mongoClient
	mongoService.database = mongoClient.Database(mongoConfig.Database)

	if err := initCollections(mongoService.database); err != nil {
		return err
	}

	slog.Info("mongodb connected", "database", mongoConfig.Database)
	return nil
}

// Start MongoDB 连接已在 Init 阶段就绪
func (mongoService *MongoService) Start() error {
	return nil
}

// Stop 断开 MongoDB 客户端连接
func (mongoService *MongoService) Stop() error {
	if mongoService.mongoClient == nil {
		return nil
	}
	disconnectCtx, cancel := context.WithTimeout(context.Background(), defaultDBTimeout)
	defer cancel()
	return mongoService.mongoClient.Disconnect(disconnectCtx)
}
