package mongo

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/etcd"
)

// defaultDBTimeout 数据库单次操作默认超时时间
const defaultDBTimeout = 10 * time.Second

/*
功能: newDBContext 构造带默认超时控制的 MongoDB 读写上下文
*/
func newDBContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), defaultDBTimeout)
}

/*
MongoDB 四层逻辑分库连接管理服务，实现统一 Lifecycle 接口 - simplegoactor_global：全局账号/区服/发号/KvK/邮件/逻辑时钟库 - simplegoactor_alliance：独立联盟服独占库 - simplegoactor_s<serverId>：各游戏服一服一库独占（s1 / s2 / s1001） - simplegoactor_insight：运维后台独占库
*/
type MongoService struct {
	appConfig *config.AppConfig `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式

	mongoClient *mongodriver.Client   //MongoDB 官方驱动客户端连接池
	globalDB    *mongodriver.Database //全局共享 MongoDB 数据库句柄（simplegoactor_global）
	allianceDB  *mongodriver.Database //独立联盟服独占 MongoDB 数据库句柄
	serverDB    *mongodriver.Database //当前游戏服独占 MongoDB 数据库句柄（simplegoactor_s<serverId>）
	insightDB   *mongodriver.Database //运维后台独占 MongoDB 数据库句柄（simplegoactor_insight）
}

/*
功能: Name 返回服务名称
*/
func (mongoService *MongoService) Name() string {
	return "MongoService"
}

/*
功能: Order 返回数据库层启动优先级（最先初始化、最后关闭，确保停服刷盘期间数据库可用）
*/
func (mongoService *MongoService) Order() int {
	return di.OrderDatabase
}

/*
功能: Init 连接 MongoDB 并按当前节点角色严格隔离挂载对应逻辑数据库与索引
*/
func (mongoService *MongoService) Init() error {
	mongoConfig := mongoService.appConfig.Mongo
	nodeKind, err := etcd.ParseNodeKind(mongoService.appConfig.Node.Kind)
	if err != nil {
		return err
	}

	timeoutSec := mongoConfig.ConnectTimeoutSec
	if timeoutSec <= 0 {
		timeoutSec = 10
	}
	connectCtx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	clientOptions := options.Client().
		ApplyURI(mongoConfig.URI).
		SetRegistry(NewBSONRegistry())
	mongoClient, err := mongodriver.Connect(clientOptions)
	if err != nil {
		return fmt.Errorf("connect mongodb failed: %w", err)
	}
	if err := mongoClient.Ping(connectCtx, readpref.Primary()); err != nil {
		_ = mongoClient.Disconnect(context.Background())
		return fmt.Errorf("ping mongodb failed: %w", err)
	}

	prefix := strings.TrimSpace(mongoConfig.DatabasePrefix)
	if prefix == "" {
		prefix = "simplegoactor"
	}

	mongoService.mongoClient = mongoClient
	globalDBName := prefix + "_global"
	mongoService.globalDB = mongoClient.Database(globalDBName)

	mountedNames := []string{globalDBName}
	if nodeKind == etcd.NodeKindAlliance {
		allianceDBName := prefix + "_alliance"
		mongoService.allianceDB = mongoClient.Database(allianceDBName)
		mountedNames = append(mountedNames, allianceDBName)
	}
	if nodeKind == etcd.NodeKindGame {
		serverID := mongoService.appConfig.Node.EffectiveServerID()
		serverDBName := fmt.Sprintf("%s_s%d", prefix, serverID)
		mongoService.serverDB = mongoClient.Database(serverDBName)
		mountedNames = append(mountedNames, serverDBName)
	}
	if nodeKind == etcd.NodeKindInsight {
		insightDBName := prefix + "_insight"
		mongoService.insightDB = mongoClient.Database(insightDBName)
		mountedNames = append(mountedNames, insightDBName)
	}

	if err := initScopedCollections(nodeKind, mongoService.globalDB, mongoService.allianceDB, mongoService.serverDB, mongoService.insightDB); err != nil {
		return fmt.Errorf("init scoped mongodb collections failed: %w", err)
	}

	slog.Info("mongodb connected with strict logical database isolation",
		"nodeKind", nodeKind,
		"serverId", mongoService.appConfig.Node.EffectiveServerID(),
		"databases", mountedNames,
	)
	return nil
}

/*
功能: Start MongoDB 连接已在 Init 阶段就绪
*/
func (mongoService *MongoService) Start() error {
	return nil
}

/*
功能: Stop 断开 MongoDB 客户端连接
*/
func (mongoService *MongoService) Stop() error {
	if mongoService.mongoClient == nil {
		return nil
	}
	disconnectCtx, cancel := context.WithTimeout(context.Background(), defaultDBTimeout)
	defer cancel()
	return mongoService.mongoClient.Disconnect(disconnectCtx)
}
