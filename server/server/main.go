package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata"

	"simplegoactor/server/alliance"
	"simplegoactor/server/center"
	"simplegoactor/server/common"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/game"
	"simplegoactor/server/portal"
)

/*
功能: buildNodeContainer 按节点类型注册基础公共组件与对应业务领域模块至 DI 容器
*/
func buildNodeContainer(appConfig *config.AppConfig) (*di.Container, etcd.NodeKind, error) {
	container := di.NewContainer()
	nodeKind, err := common.RegisterCommon(container, appConfig)
	if err != nil {
		return nil, "", err
	}

	switch nodeKind {
	case etcd.NodeKindPortal:
		portal.RegisterPortal(container)
	case etcd.NodeKindGame:
		game.RegisterGame(container)
	case etcd.NodeKindAlliance:
		alliance.RegisterAlliance(container)
	case etcd.NodeKindCenter:
		center.RegisterCenter(container)
	default:
		return nil, "", fmt.Errorf("unsupported node kind: %s", nodeKind)
	}

	return container, nodeKind, nil
}

/*
功能: main 服务端进程主入口，解析启动参数并按节点类型装配启动 DI 容器与生命周期
*/
func main() {
	var (
		nodeKindFlag   string
		nodeIDFlag     int
		serverIDFlag   int
		serverModeFlag string
		configPath     string
	)
	flag.StringVar(&nodeKindFlag, "kind", "", "node kind: portal | game | alliance | center")
	flag.IntVar(&nodeIDFlag, "id", 0, "positive integer node id (port increment index)")
	flag.IntVar(&serverIDFlag, "server-id", 0, "business game server id (e.g. 1, 2, 1001)")
	flag.StringVar(&serverModeFlag, "server-mode", "", "game server mode: normal | kvk")
	flag.StringVar(&configPath, "config", "config/default.yaml", "path to YAML config file")
	flag.Parse()

	appConfig, err := config.Load(configPath, nodeKindFlag, int32(nodeIDFlag), int32(serverIDFlag), serverModeFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config failed: %v\n", err)
		os.Exit(1)
	}

	container, nodeKind, err := buildNodeContainer(appConfig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "register node beans failed: %v\n", err)
		os.Exit(1)
	}

	if err := container.Start(); err != nil {
		slog.Error("node startup failed", "error", err)
		container.Stop()
		os.Exit(1)
	}

	slog.Info("gameserver node started successfully",
		"kind", nodeKind,
		"nodeId", appConfig.Node.ID,
		"serverId", appConfig.Node.EffectiveServerID(),
		"serverMode", appConfig.Node.ServerMode,
		"rpcPort", appConfig.Node.ListenRPCPort(),
		"wsPort", appConfig.Node.ListenWSPort(),
		"httpPort", appConfig.Node.ListenHTTPPort(),
	)

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, syscall.SIGINT, syscall.SIGTERM)
	receivedSignal := <-signalCh
	slog.Info("received shutdown signal, stopping gracefully...", "signal", receivedSignal.String())

	container.Stop()
	slog.Info("gameserver node stopped cleanly")
}
