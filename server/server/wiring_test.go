package main

import (
	"testing"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/etcd"
)

func TestAllNodeKindsDIWiring(t *testing.T) {
	cases := []struct {
		name       string
		kind       etcd.NodeKind
		nodeID     int32
		serverID   int32
		serverMode string
	}{
		{name: "portal", kind: etcd.NodeKindPortal, nodeID: 1},
		{name: "game_normal_s1", kind: etcd.NodeKindGame, nodeID: 1, serverID: 1, serverMode: config.ServerModeNormal},
		{name: "game_kvk_s1001", kind: etcd.NodeKindGame, nodeID: 3, serverID: 1001, serverMode: config.ServerModeKvk},
		{name: "alliance", kind: etcd.NodeKindAlliance, nodeID: 1},
		{name: "center", kind: etcd.NodeKindCenter, nodeID: 1},
		{name: "insight", kind: etcd.NodeKindInsight, nodeID: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			appConfig := config.DefaultConfig()
			appConfig.Node.Kind = string(tc.kind)
			appConfig.Node.ID = tc.nodeID
			appConfig.Node.ServerID = tc.serverID
			if tc.serverMode != "" {
				appConfig.Node.ServerMode = tc.serverMode
			}

			container, resolvedKind, err := buildNodeContainer(appConfig)
			if err != nil {
				t.Fatalf("buildNodeContainer(%s) failed: %v", tc.name, err)
			}
			if resolvedKind != tc.kind {
				t.Fatalf("unexpected node kind: want %s, got %s", tc.kind, resolvedKind)
			}

			if err := container.ValidateWiring(); err != nil {
				t.Fatalf("DI wiring validation failed for %s: %v", tc.name, err)
			}
		})
	}
}
