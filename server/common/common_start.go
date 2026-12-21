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
功能: RegisterCommon 统一注册公共模块全部基础设施单例到 DI 容器（一屏看清公共基础设施）
*/
func RegisterCommon(container *di.Container, appConfig *config.AppConfig) (etcd.NodeKind, error) {
	nodeKind, err := etcd.ParseNodeKind(appConfig.Node.Kind)
	if err != nil {
		return "", fmt.Errorf("invalid node kind: %w", err)
	}

	logging.InitLogger(appConfig.Log.Level, appConfig.Log.Format, string(nodeKind), appConfig.Node.ID)

	container.Provide(
		appConfig,
		&config.ConfigService{},
		&actor.ActorManager{},
		&mongo.MongoService{},
		&id.IDService{},
		&rpc.GRPCServerService{},
		&etcd.EtcdService{},
		&rpc.NodeSubscriber{},
		&rpc.Cluster{},
	)

	return nodeKind, nil
}
