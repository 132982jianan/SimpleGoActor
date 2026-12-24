package main

import (
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strings"
	"time"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/rpc"
)

/*
节点启动信息快照，供格式化多行可读看板与单测验证使用
*/
type StartupSummaryInput struct {
	AppConfig       *config.AppConfig            //当前节点运行配置
	NodeKind        etcd.NodeKind                //当前节点角色类型
	ProcessID       int                          //操作系统进程号 PID
	ContainerStats  di.ContainerSummary          //DI 容器装配统计（Bean/Service/ActorHandler/gRPC/HTTP）
	DiscoveredNodes map[etcd.NodeKind][]etcd.NodeInfo //etcd 服务发现已识别的健康节点列表
	AllianceRouting rpc.AllianceRoutingSnapshot  //联盟服固定分片槽位与热备覆写路由快照
	StartupCostMs   int64                        //进程冷启动耗时（毫秒）
}

/*
功能: logNodeStarted 采集节点启动摘要并输出单行结构化就绪日志与多行可读看板（参考 E:\work\server\code CommonStart.logNodeStarted）
*/
func logNodeStarted(appConfig *config.AppConfig, nodeKind etcd.NodeKind, container *di.Container, startupStart time.Time) {
	// 1. 采集 DI 装配统计、etcd 发现快照与冷启动耗时
	containerStats := container.Summary()
	discoveredNodes := map[etcd.NodeKind][]etcd.NodeInfo{
		etcd.NodeKindGame:     rpc.ListHealthyNodes(etcd.NodeKindGame),
		etcd.NodeKindAlliance: rpc.ListHealthyNodes(etcd.NodeKindAlliance),
		etcd.NodeKindCenter:   rpc.ListHealthyNodes(etcd.NodeKindCenter),
		etcd.NodeKindPortal:   rpc.ListHealthyNodes(etcd.NodeKindPortal),
		etcd.NodeKindInsight:  rpc.ListHealthyNodes(etcd.NodeKindInsight),
	}
	startupCostMs := time.Since(startupStart).Milliseconds()
	if startupCostMs < 0 {
		startupCostMs = 0
	}

	input := StartupSummaryInput{
		AppConfig:       appConfig,
		NodeKind:        nodeKind,
		ProcessID:       os.Getpid(),
		ContainerStats:  containerStats,
		DiscoveredNodes: discoveredNodes,
		AllianceRouting: rpc.GetAllianceRoutingSnapshot(),
		StartupCostMs:   startupCostMs,
	}
	processName := resolveProcessName(appConfig, nodeKind)

	// 2. 输出单行结构化就绪日志（便于日志检索与容器健康巡检）
	slog.Info("gameserver node started successfully",
		"process", processName,
		"kind", nodeKind,
		"nodeId", appConfig.Node.ID,
		"serverId", appConfig.Node.EffectiveServerID(),
		"serverMode", appConfig.Node.ServerMode,
		"pid", input.ProcessID,
		"rpcPort", appConfig.Node.ListenRPCPort(),
		"wsPort", appConfig.Node.ListenWSPort(),
		"httpPort", appConfig.Node.ListenHTTPPort(),
		"beans", containerStats.Beans,
		"services", containerStats.Services,
		"actorHandlers", containerStats.ActorHandlers,
		"grpcServices", containerStats.GRPCServices,
		"httpControllers", containerStats.HTTPControllers,
		"startupCostMs", startupCostMs,
	)

	// 3. 输出清晰对齐的多行节点启动信息看板
	fmt.Println(formatStartupInfo(input))
}

/*
功能: formatStartupInfo 格式化单进程启动摘要看板文本（纯函数，便于多节点类型单元测试验证）
*/
func formatStartupInfo(input StartupSummaryInput) string {
	appConfig := input.AppConfig
	nodeKind := input.NodeKind
	processName := resolveProcessName(appConfig, nodeKind)

	// 1. 按节点端口配置格式化内网 RPC、公网 WS 与公网 HTTP 接入端点
	rpcListenPort := appConfig.Node.ListenRPCPort()
	rpcLine := "- (port=0)"
	if rpcListenPort > 0 {
		exposedRPCPort := rpcListenPort + appConfig.Node.PortOffset
		rpcLine = fmt.Sprintf("%s:%d (listenPort=%d, exposedPort=%d, offset=%d)",
			appConfig.Node.PrivateIP, rpcListenPort, rpcListenPort, exposedRPCPort, appConfig.Node.PortOffset)
	}

	wsListenPort := appConfig.Node.ListenWSPort()
	wsLine := "- (port=0)"
	if wsListenPort > 0 {
		wsLine = fmt.Sprintf("%s (listenPort=%d, exposedPort=%d, offset=%d)",
			appConfig.Node.PublicWSURL(), wsListenPort, appConfig.Node.PublicWSPort(), appConfig.Node.PortOffset)
	}

	httpListenPort := appConfig.Node.ListenHTTPPort()
	httpLine := "- (port=0)"
	if httpListenPort > 0 {
		httpLine = fmt.Sprintf("http://%s:%d (listenPort=%d, exposedPort=%d, offset=%d)",
			appConfig.Node.PublicIP, appConfig.Node.PublicHTTPPort(), httpListenPort, appConfig.Node.PublicHTTPPort(), appConfig.Node.PortOffset)
	}

	// 2. 格式化集群服务发现清单与联盟固定槽位路由表
	discoveryKinds := []etcd.NodeKind{etcd.NodeKindGame, etcd.NodeKindAlliance, etcd.NodeKindCenter}
	discoveryLines := make([]string, 0, len(discoveryKinds))
	for _, watchKind := range discoveryKinds {
		healthyNodes := input.DiscoveredNodes[watchKind]
		if len(healthyNodes) == 0 {
			discoveryLines = append(discoveryLines, fmt.Sprintf("  %-13s : [0] (等待其他节点上线...)", "cluster."+string(watchKind)))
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
		discoveryLines = append(discoveryLines, fmt.Sprintf("  %-13s : [%d] %s", "cluster."+string(watchKind), len(healthyNodes), strings.Join(nodeEntries, ", ")))
	}

	allianceRoutingLine := formatAllianceRoutingSummary(input.AllianceRouting)
	costMs := input.StartupCostMs
	if costMs < 0 {
		costMs = 0
	}

	// 3. 拼装统一的多行启动信息看板
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("==================== 节点启动完成 (%s) ====================\n", processName))
	builder.WriteString(fmt.Sprintf("  process       : %s (kind=%s, nodeId=%d, serverId=%d, mode=%s, pid=%d)\n",
		processName, nodeKind, appConfig.Node.ID, appConfig.Node.EffectiveServerID(), appConfig.Node.ServerMode, input.ProcessID))
	builder.WriteString(fmt.Sprintf("  privateRpc    : %s\n", rpcLine))
	builder.WriteString(fmt.Sprintf("  publicWs      : %s\n", wsLine))
	builder.WriteString(fmt.Sprintf("  publicHttp    : %s\n", httpLine))
	builder.WriteString(fmt.Sprintf("  infra         : etcd=%s | mongo=%s (prefix=%s)\n",
		strings.Join(appConfig.Etcd.Endpoints, ","), appConfig.Mongo.URI, appConfig.Mongo.DatabasePrefix))
	builder.WriteString(fmt.Sprintf("  diSummary     : beans=%d, services=%d, actorHandlers=%d, grpcServices=%d, httpControllers=%d\n",
		input.ContainerStats.Beans,
		input.ContainerStats.Services,
		input.ContainerStats.ActorHandlers,
		input.ContainerStats.GRPCServices,
		input.ContainerStats.HTTPControllers,
	))
	for _, line := range discoveryLines {
		builder.WriteString(line + "\n")
	}
	builder.WriteString(fmt.Sprintf("  allianceSlots : %s\n", allianceRoutingLine))
	builder.WriteString(fmt.Sprintf("  startupCost   : %d ms\n", costMs))
	builder.WriteString("==================================================================")
	return builder.String()
}

/*
功能: resolveProcessName 根据节点角色与业务服号拼装可读进程名
*/
func resolveProcessName(appConfig *config.AppConfig, nodeKind etcd.NodeKind) string {
	if nodeKind == etcd.NodeKindGame {
		return fmt.Sprintf("game%d", appConfig.Node.EffectiveServerID())
	}
	return fmt.Sprintf("%s%d", nodeKind, appConfig.Node.ID)
}

/*
功能: formatAllianceRoutingSummary 格式化联盟服固定槽位与热备覆写摘要
*/
func formatAllianceRoutingSummary(snapshot rpc.AllianceRoutingSnapshot) string {
	slots := make([]int32, 0, len(snapshot.Slot2Node))
	for slot := range snapshot.Slot2Node {
		slots = append(slots, slot)
	}
	sort.Slice(slots, func(leftIndex, rightIndex int) bool {
		return slots[leftIndex] < slots[rightIndex]
	})
	slotEntries := make([]string, 0, len(slots))
	for _, slot := range slots {
		slotEntries = append(slotEntries, fmt.Sprintf("slot%d->alliance%d", slot, snapshot.Slot2Node[slot]))
	}
	replaceDisplay := snapshot.ReplaceSpec
	if replaceDisplay == "" {
		replaceDisplay = "-"
	}
	return fmt.Sprintf("shardCount=%d, slots=[%s], replace=%s",
		snapshot.ShardCount, strings.Join(slotEntries, ", "), replaceDisplay)
}
