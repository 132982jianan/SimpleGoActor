package common

import (
	"fmt"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/lifecycle"
	"simplegoactor/server/common/logging"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/common/singleton"
)

// CommonStart 公共基础设施唯一模块启动入口，按显式依赖注入组装全部共享服务
type CommonStart struct {
	Config         *config.AppConfig
	ConfigService  *config.ConfigService
	NodeKind       etcd.NodeKind
	Lifecycle      *lifecycle.Lifecycle
	ActorManager   *actor.ActorManager
	MongoService   *mongo.MongoService
	IDService      *id.IDService
	EtcdService    *etcd.EtcdService
	GRPCServer     *rpc.GRPCServerService
	NodeSubscriber *rpc.NodeSubscriber
	Cluster        *rpc.Cluster
}

// NewCommonStart 初始化公共基础设施并按依赖顺序注册到统一 Lifecycle
func NewCommonStart(appConfig *config.AppConfig) (*CommonStart, error) {
	nodeKind, err := etcd.ParseNodeKind(appConfig.Node.Kind)
	if err != nil {
		return nil, fmt.Errorf("invalid node kind: %w", err)
	}

	logging.InitLogger(appConfig.Log.Level, appConfig.Log.Format, string(nodeKind), appConfig.Node.ID)

	// 优先加载 Luban 策划配置表，确保后续基础设施与业务领域可直接读取全局只读配置快照
	configService := config.NewConfigService("")
	if err := configService.Load(); err != nil {
		return nil, fmt.Errorf("load luban config failed: %w", err)
	}

	lifecycleMgr := lifecycle.NewLifecycle()
	actorManager := actor.NewActorManager()

	var (
		mongoService *mongo.MongoService
		idService    *id.IDService
	)
	// Portal 仅负责健康检查与网关分配，无需连接 MongoDB
	if nodeKind != etcd.NodeKindPortal {
		mongoService = mongo.NewMongoService(appConfig.Mongo)
		idService = id.NewIDService()
		lifecycleMgr.Register(mongoService)
	}

	grpcServer := rpc.NewGRPCServerService(appConfig.Node.ListenRPCPort())
	lifecycleMgr.Register(grpcServer)

	etcdService, err := etcd.NewEtcdService(appConfig)
	if err != nil {
		return nil, err
	}
	lifecycleMgr.Register(etcdService)

	watchKinds := []etcd.NodeKind{
		etcd.NodeKindGame,
		etcd.NodeKindCenter,
		etcd.NodeKindRoom,
	}
	nodeSubscriber := rpc.NewNodeSubscriber(etcdService, watchKinds)
	lifecycleMgr.Register(nodeSubscriber)

	cluster := rpc.NewCluster(nodeSubscriber, int(config.Global().RpcCallTimeoutSec))
	lifecycleMgr.Register(cluster)

	// 将全部公共核心单例注册到全局容器，便于业务层按 singleton.Get[T]() 获取
	singleton.Register(appConfig)
	singleton.Register(configService)
	singleton.Register(actorManager)
	singleton.Register(etcdService)
	singleton.Register(grpcServer)
	singleton.Register(nodeSubscriber)
	singleton.Register(cluster)
	if mongoService != nil {
		singleton.Register(mongoService)
		singleton.Register(idService)
	}

	return &CommonStart{
		Config:         appConfig,
		ConfigService:  configService,
		NodeKind:       nodeKind,
		Lifecycle:      lifecycleMgr,
		ActorManager:   actorManager,
		MongoService:   mongoService,
		IDService:      idService,
		EtcdService:    etcdService,
		GRPCServer:     grpcServer,
		NodeSubscriber: nodeSubscriber,
		Cluster:        cluster,
	}, nil
}
