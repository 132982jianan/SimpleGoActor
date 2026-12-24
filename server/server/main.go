package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	_ "time/tzdata"

	"simplegoactor/server/alliance"
	"simplegoactor/server/center"
	"simplegoactor/server/common"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/game"
	"simplegoactor/server/insight"
	"simplegoactor/server/portal"
)

/*
功能: main 服务端进程主入口，解析启动参数并按节点类型装配启动 DI 容器与生命周期
*/
func main() {
	// 1. 解析命令行启动参数（节点角色、节点编号、业务服号、运行模式与配置文件路径）
	var (
		nodeKindFlag   string
		nodeIDFlag     int
		serverIDFlag   int
		serverModeFlag string
		configPath     string
	)
	flag.StringVar(&nodeKindFlag, "kind", "", "node kind: portal | game | alliance | center | insight")
	flag.IntVar(&nodeIDFlag, "id", 0, "positive integer node id (port increment index)")
	flag.IntVar(&serverIDFlag, "server-id", 0, "business game server id (e.g. 1, 2, 1001)")
	flag.StringVar(&serverModeFlag, "server-mode", "", "game server mode: normal | kvk")
	flag.StringVar(&configPath, "config", "config/default.yaml", "path to YAML config file")
	flag.Parse()

	// 2. 加载 YAML 配置并应用环境变量与命令行参数覆盖
	appConfig, err := config.Load(configPath, nodeKindFlag, int32(nodeIDFlag), int32(serverIDFlag), serverModeFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config failed: %v\n", err)
		os.Exit(1)
	}

	// 3. 按当前节点角色装配公共基础组件与对应业务领域 DI 容器
	container, nodeKind, err := buildNodeContainer(appConfig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "register node beans failed: %v\n", err)
		os.Exit(1)
	}

	// 4. 按 Lifecycle 优先级顺序初始化并启动全部服务组件（失败则逆序回滚停服）
	if err := container.Start(); err != nil {
		slog.Error("node startup failed", "error", err)
		container.Stop()
		os.Exit(1)
	}
	printStartupBanner(appConfig, nodeKind)

	// 5. 阻塞监听系统退出信号（SIGINT/SIGTERM）并触发逆序优雅停服刷盘
	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, syscall.SIGINT, syscall.SIGTERM)
	receivedSignal := <-signalCh
	slog.Info("received shutdown signal, stopping gracefully...", "signal", receivedSignal.String())
	container.Stop()
	slog.Info("gameserver node stopped cleanly")
}

/*
功能: buildNodeContainer 按节点类型注册基础公共组件与对应业务领域模块至 DI 容器
*/
func buildNodeContainer(appConfig *config.AppConfig) (*di.Container, etcd.NodeKind, error) {
	// 1. 创建 DI 容器并注册公共基础设施组件（日志、Actor、MongoDB、发号器、gRPC、etcd、Cluster）
	container := di.NewContainer()
	nodeKind, err := common.Init(container, appConfig)
	if err != nil {
		return nil, "", err
	}

	// 2. 按节点类型分发注册各自独占的业务领域模块
	switch nodeKind {
	case etcd.NodeKindPortal:
		portal.Init(container)
	case etcd.NodeKindGame:
		game.Init(container)
	case etcd.NodeKindAlliance:
		alliance.Init(container)
	case etcd.NodeKindCenter:
		center.Init(container)
	case etcd.NodeKindInsight:
		insight.Init(container)
	default:
		return nil, "", fmt.Errorf("unsupported node kind: %s", nodeKind)
	}

	return container, nodeKind, nil
}

/*
功能: printStartupBanner 参考 SimpleKtActor 输出清晰易读的节点启动摘要、端口映射与 etcd 服务发现清单
*/
func printStartupBanner(appConfig *config.AppConfig, nodeKind etcd.NodeKind) {
	// 1. 构造本节点进程标识与对外端口摘要
	processName := fmt.Sprintf("%s%d", nodeKind, appConfig.Node.ID)
	if nodeKind == etcd.NodeKindGame {
		processName = fmt.Sprintf("game%d", appConfig.Node.EffectiveServerID())
	}

	var endpointLines []string
	rpcListenPort := appConfig.Node.ListenRPCPort()
	endpointLines = append(endpointLines, fmt.Sprintf("  gRPC 监听   : %s:%d (宿主机映射: %s:%d)",
		appConfig.Node.PrivateIP, rpcListenPort,
		appConfig.Node.PublicIP, rpcListenPort+appConfig.Node.PortOffset,
	))
	if wsPort := appConfig.Node.ListenWSPort(); wsPort > 0 {
		endpointLines = append(endpointLines, fmt.Sprintf("  WebSocket   : 0.0.0.0:%d/ws (客户端直连: %s)",
			wsPort, appConfig.Node.PublicWSURL(),
		))
	}
	if httpPort := appConfig.Node.ListenHTTPPort(); httpPort > 0 {
		endpointLines = append(endpointLines, fmt.Sprintf("  HTTP 入口   : 0.0.0.0:%d (宿主机映射: http://%s:%d)",
			httpPort, appConfig.Node.PublicIP, appConfig.Node.PublicHTTPPort(),
		))
	}

	// 2. 汇总当前 etcd 服务发现已识别的健康节点列表与联盟固定槽位路由表
	discoveryKinds := []etcd.NodeKind{etcd.NodeKindGame, etcd.NodeKindAlliance, etcd.NodeKindCenter}
	var discoveryLines []string
	for _, watchKind := range discoveryKinds {
		healthyNodes := rpc.ListHealthyNodes(watchKind)
		if len(healthyNodes) == 0 {
			discoveryLines = append(discoveryLines, fmt.Sprintf("  %-8s [0]: (等待其他节点上线...)", watchKind))
			continue
		}
		nodeEntries := make([]string, 0, len(healthyNodes))
		for _, nodeInfo := range healthyNodes {
			if watchKind == etcd.NodeKindGame {
				nodeEntries = append(nodeEntries, fmt.Sprintf("s%d(%s:%d,%s)", nodeInfo.RoutingID(), nodeInfo.PrivateIP, nodeInfo.PrivateRPCPort, nodeInfo.ServerMode))
			} else {
				nodeEntries = append(nodeEntries, fmt.Sprintf("%s(%s:%d)", nodeInfo.ProcessName, nodeInfo.PrivateIP, nodeInfo.PrivateRPCPort))
			}
		}
		discoveryLines = append(discoveryLines, fmt.Sprintf("  %-8s [%d]: %s", watchKind, len(healthyNodes), strings.Join(nodeEntries, ", ")))
	}

	routingSnapshot := rpc.GetAllianceRoutingSnapshot()
	slots := make([]int32, 0, len(routingSnapshot.Slot2Node))
	for slot := range routingSnapshot.Slot2Node {
		slots = append(slots, slot)
	}
	sort.Slice(slots, func(leftIndex, rightIndex int) bool {
		return slots[leftIndex] < slots[rightIndex]
	})
	slotEntries := make([]string, 0, len(slots))
	for _, slot := range slots {
		slotEntries = append(slotEntries, fmt.Sprintf("slot%d->alliance%d", slot, routingSnapshot.Slot2Node[slot]))
	}
	replaceDisplay := routingSnapshot.ReplaceSpec
	if replaceDisplay == "" {
		replaceDisplay = "(无热备覆写)"
	}

	// 3. 输出结构化就绪日志与多行醒目启动成功横幅
	slog.Info("gameserver node started successfully",
		"process", processName,
		"kind", nodeKind,
		"nodeId", appConfig.Node.ID,
		"serverId", appConfig.Node.EffectiveServerID(),
		"serverMode", appConfig.Node.ServerMode,
		"rpcPort", appConfig.Node.ListenRPCPort(),
		"wsPort", appConfig.Node.ListenWSPort(),
		"httpPort", appConfig.Node.ListenHTTPPort(),
	)

	var banner strings.Builder
	banner.WriteString("\n============================================================\n")
	banner.WriteString(fmt.Sprintf("================ %s 启动成功!!! ================\n", processName))
	banner.WriteString("============================================================\n")
	banner.WriteString(fmt.Sprintf("  节点身份    : kind=%s | nodeId=%d | serverId=%d | mode=%s\n",
		nodeKind, appConfig.Node.ID, appConfig.Node.EffectiveServerID(), appConfig.Node.ServerMode))
	for _, line := range endpointLines {
		banner.WriteString(line + "\n")
	}
	banner.WriteString(fmt.Sprintf("  基础设施    : etcd=%s | mongo=%s (prefix=%s)\n",
		strings.Join(appConfig.Etcd.Endpoints, ","), appConfig.Mongo.URI, appConfig.Mongo.DatabasePrefix))
	banner.WriteString("---------------- 服务发现与集群路由信息 ----------------\n")
	for _, line := range discoveryLines {
		banner.WriteString(line + "\n")
	}
	banner.WriteString(fmt.Sprintf("  联盟槽位    : shardCount=%d | %s | replace=%s\n",
		routingSnapshot.ShardCount, strings.Join(slotEntries, ", "), replaceDisplay))
	banner.WriteString("============================================================\n")
	fmt.Print(banner.String())
}
