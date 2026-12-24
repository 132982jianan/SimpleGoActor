package main

import (
	"strings"
	"testing"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/rpc"
)

func TestFormatStartupInfoCoversNodeShapes(t *testing.T) {
	// 1. 验证 Game 节点包含 WS 对外端点、内部 RPC 端口与 DI 统计
	gameCfg := config.DefaultConfig()
	gameCfg.Node.Kind = string(etcd.NodeKindGame)
	gameCfg.Node.ID = 1
	gameCfg.Node.ServerID = 1
	gameCfg.Node.ServerMode = config.ServerModeNormal
	gameCfg.Node.PrivateIP = "game1"
	gameCfg.Node.PublicIP = "127.0.0.1"
	gameCfg.Node.PortOffset = 10000

	gameSummary := formatStartupInfo(StartupSummaryInput{
		AppConfig: gameCfg,
		NodeKind:  etcd.NodeKindGame,
		ProcessID: 1234,
		ContainerStats: di.ContainerSummary{
			Beans:           75,
			Services:        14,
			ActorHandlers:   10,
			GRPCServices:    2,
			HTTPControllers: 0,
		},
		AllianceRouting: rpc.AllianceRoutingSnapshot{
			ShardCount: 4,
			Slot2Node:  map[int32]int32{0: 1, 1: 2, 2: 3, 3: 4},
		},
		StartupCostMs: 320,
	})
	for _, expected := range []string{
		"==================== 节点启动完成 (game1) ====================",
		"game1 (kind=game, nodeId=1, serverId=1, mode=normal, pid=1234)",
		"game1:21200 (listenPort=21200, exposedPort=31200, offset=10000)",
		"ws://127.0.0.1:30100/ws (listenPort=20100, exposedPort=30100, offset=10000)",
		"publicHttp    : - (port=0)",
		"beans=75, services=14, actorHandlers=10, grpcServices=2, httpControllers=0",
		"startupCost   : 320 ms",
	} {
		if !strings.Contains(gameSummary, expected) {
			t.Fatalf("game summary missing %q:\n%s", expected, gameSummary)
		}
	}

	// 2. 验证 Portal 节点包含 HTTP 端点、controllers 统计与负耗时兜底
	portalCfg := config.DefaultConfig()
	portalCfg.Node.Kind = string(etcd.NodeKindPortal)
	portalCfg.Node.ID = 1
	portalCfg.Node.PrivateIP = "portal"
	portalCfg.Node.PublicIP = "127.0.0.1"
	portalCfg.Node.PortOffset = 10000

	portalSummary := formatStartupInfo(StartupSummaryInput{
		AppConfig: portalCfg,
		NodeKind:  etcd.NodeKindPortal,
		ProcessID: 2001,
		ContainerStats: di.ContainerSummary{
			Beans:           22,
			Services:        7,
			ActorHandlers:   0,
			GRPCServices:    1,
			HTTPControllers: 5,
		},
		StartupCostMs: -5,
	})
	for _, expected := range []string{
		"==================== 节点启动完成 (portal1) ====================",
		"publicWs      : - (port=0)",
		"http://127.0.0.1:30000 (listenPort=20000, exposedPort=30000, offset=10000)",
		"beans=22, services=7, actorHandlers=0, grpcServices=1, httpControllers=5",
		"startupCost   : 0 ms",
	} {
		if !strings.Contains(portalSummary, expected) {
			t.Fatalf("portal summary missing %q:\n%s", expected, portalSummary)
		}
	}
}
