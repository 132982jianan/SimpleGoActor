package main

import (
	"testing"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/etcd"
)

func TestAllNodeKindsDIWiring(t *testing.T) {
	nodeKinds := []etcd.NodeKind{
		etcd.NodeKindPortal,
		etcd.NodeKindGame,
		etcd.NodeKindCenter,
		etcd.NodeKindRoom,
	}

	for _, kind := range nodeKinds {
		t.Run(string(kind), func(t *testing.T) {
			appConfig := &config.AppConfig{
				Node: config.NodeConfig{
					Kind: string(kind),
					ID:   1,
				},
				Log: config.LogConfig{
					Level:  "info",
					Format: "text",
				},
			}

			container, resolvedKind, err := buildNodeContainer(appConfig)
			if err != nil {
				t.Fatalf("buildNodeContainer(%s) failed: %v", kind, err)
			}
			if resolvedKind != kind {
				t.Fatalf("unexpected node kind: want %s, got %s", kind, resolvedKind)
			}

			if err := container.ValidateWiring(); err != nil {
				t.Fatalf("DI wiring validation failed for %s: %v", kind, err)
			}
		})
	}
}
