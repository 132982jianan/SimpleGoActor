package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata"

	"simplegoactor/server/center"
	"simplegoactor/server/common"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/game"
	"simplegoactor/server/portal"
	"simplegoactor/server/room"
)

func main() {
	var (
		nodeKind   string
		nodeID     int
		configPath string
	)
	flag.StringVar(&nodeKind, "kind", "", "node kind: portal | game | center | room")
	flag.IntVar(&nodeID, "id", 0, "positive integer node id (default from config/env)")
	flag.StringVar(&configPath, "config", "config/default.yaml", "path to YAML config file")
	flag.Parse()

	appConfig, err := config.Load(configPath, nodeKind, int32(nodeID))
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config failed: %v\n", err)
		os.Exit(1)
	}

	commonStart, err := common.NewCommonStart(appConfig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "init common module failed: %v\n", err)
		os.Exit(1)
	}

	switch commonStart.NodeKind {
	case etcd.NodeKindPortal:
		portal.NewPortalStart(commonStart)
	case etcd.NodeKindGame:
		game.NewGameStart(commonStart)
	case etcd.NodeKindCenter:
		center.NewCenterStart(commonStart)
	case etcd.NodeKindRoom:
		room.NewRoomStart(commonStart)
	default:
		slog.Error("unsupported node kind", "kind", commonStart.NodeKind)
		os.Exit(1)
	}

	if err := commonStart.Lifecycle.StartAll(); err != nil {
		slog.Error("node startup failed", "error", err)
		commonStart.Lifecycle.StopAll()
		os.Exit(1)
	}

	slog.Info("gameserver node started successfully",
		"kind", commonStart.NodeKind,
		"nodeId", appConfig.Node.ID,
		"rpcPort", appConfig.Node.ListenRPCPort(),
		"wsPort", appConfig.Node.ListenWSPort(),
		"httpPort", appConfig.Node.ListenHTTPPort(),
	)

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, syscall.SIGINT, syscall.SIGTERM)
	receivedSignal := <-signalCh
	slog.Info("received shutdown signal, stopping gracefully...", "signal", receivedSignal.String())

	commonStart.Lifecycle.StopAll()
	slog.Info("gameserver node stopped cleanly")
}
