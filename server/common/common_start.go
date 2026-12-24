package common

import (
	"fmt"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/configcenter"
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
		////////// 公共基础设施组件（12）//////////
		appConfig,                              //当前节点引导配置与合并后的全局配置容器
		&etcd.EtcdService{},                    //Order=-600：etcd v3 底层连接、键值读写与 Prefix Watch 底座
		&configcenter.ConfigCenterService{},    //Order=-580：基于 etcd 的 Nacos 风格配置中心（冷加载 + 模板上报 + Watch）
		&configcenter.RuntimeConfigService{},   //Order=-560：热更新配置托管中心（log/debug/deploy 无锁快照 + slog.LevelVar）
		&config.ConfigService{},                //Order=-500：加载并托管 Luban 11 张 SLG 数值配置表与全局常量
		&actor.ActorManager{},                  //组合式 Go Actor 调度核心（无锁 MPSC 邮箱与生命周期管理）
		&mongo.MongoService{},                  //Order=-400：MongoDB 连接池与四层严格逻辑分库集合权限挂载服务
		&id.IDService{},                        //基于 MongoDB 原子步进发号的全局唯一序列 ID 生成器
		&rpc.GRPCServerService{},               //Order=-300：本节点对内 gRPC 服务端监听、运行态与配置快照监控服务
		&rpc.NodeSubscriber{},                  //Order=-200：监听 etcd 节点上下线变更并维护实时路由连接池
		&rpc.Cluster{},                         //Order=-150：跨进程 RPC 门面（同步 Call 与 64 分片保序异步 Post）
		&etcd.EtcdRegisterService{},            //Order=80：业务就绪后申请 TTL 租约注册健康节点，停服时优先摘流
	)

	return nodeKind, nil
}
