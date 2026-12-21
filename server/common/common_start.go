package common

import (
	"fmt"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/logging"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/rpc"
)

/*
功能: Init 统一注册公共模块全部基础设施单例到 DI 容器（一屏看清公共基础设施）
*/
func Init(container *di.Container, appConfig *config.AppConfig) (etcd.NodeKind, error) {
	nodeKind, err := etcd.ParseNodeKind(appConfig.Node.Kind)
	if err != nil {
		return "", fmt.Errorf("invalid node kind: %w", err)
	}

	logging.InitLogger(appConfig.Log.Level, appConfig.Log.Format, string(nodeKind), appConfig.Node.ID)

	container.Provide(
		////////// 公共基础设施组件（9）//////////
		appConfig,                //当前节点 YAML 与环境变量合并配置（节点类型、服号、端口与模式）
		&config.ConfigService{},  //加载并托管 Luban 11 张 SLG 数值配置表与全局常量
		&actor.ActorManager{},    //组合式 Go Actor 调度核心（无锁 MPSC 邮箱与生命周期管理）
		&mongo.MongoService{},    //MongoDB 连接池与三层严格逻辑分库集合权限挂载服务
		&id.IDService{},          //基于 MongoDB 原子步进发号的全局唯一雪花/序列 ID 生成器
		&rpc.GRPCServerService{}, //本节点对内 gRPC 服务端监听、注册与优雅停服管理
		&etcd.EtcdService{},      //etcd 服务发现、节点租约注册与保活续期服务
		&rpc.NodeSubscriber{},    //监听 etcd 节点上下线变更并维护实时路由缓存
		&rpc.Cluster{},           //跨进程 RPC 门面（同步 Call 与 64 分片保序异步 Post）
	)

	return nodeKind, nil
}
