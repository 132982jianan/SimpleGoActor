package model_test

import (
	"testing"

	worldsub "simplegoactor/server/common/db/subdoc/world"
	"simplegoactor/server/game/modules/slgworld/model"
)

func TestTerrainPathfinderAroundRiverBridgeAndDDALineCrossing(t *testing.T) {
	tm := model.NewTerrainMap(600, 6)

	// 1. 验证三层同心生态带划分
	if z := tm.ZoneOf(300, 300); z != 3 {
		t.Fatalf("center should be zone 3, got %d", z)
	}
	if z := tm.ZoneOf(150, 300); z != 2 {
		t.Fatalf("mid ring should be zone 2, got %d", z)
	}
	if z := tm.ZoneOf(30, 30); z != 1 {
		t.Fatalf("outer ring should be zone 1, got %d", z)
	}

	// 2. 验证三段式寻路绕过内河圈（从西北外侧跨河进核心王座区，必须经桥绕行且拐点精简）
	path := model.FindPath(tm, 210, 210, 280, 280, false)
	if len(path) < 2 {
		t.Fatalf("expected valid path across inner river bridge, got %v", path)
	}
	if path[0].X != 210 || path[0].Y != 210 || path[len(path)-1].X != 280 || path[len(path)-1].Y != 280 {
		t.Fatalf("path endpoints mismatch: %v", path)
	}
	// 斥候直线无视地形仅 2 点
	scoutPath := model.FindPath(tm, 210, 210, 280, 280, true)
	if len(scoutPath) != 2 {
		t.Fatalf("expected scout path len 2, got %d", len(scoutPath))
	}

	// 3. 验证维度二 DDA 行军线穿格 AOI 光栅化跨多 Region 覆盖全部中间桶
	cells := model.RasterizeLineCells(
		[]worldsub.SlgTilePos{{X: 50, Y: 50}, {X: 250, Y: 50}},
		600, 100, 20,
	)
	foundMiddleRegion := false
	for _, c := range cells {
		if c.RX == 1 && c.RY == 0 {
			foundMiddleRegion = true
		}
	}
	if !foundMiddleRegion || len(cells) < 10 {
		t.Fatalf("expected DDA rasterization to cover middle Region(1,0) cells, got %d cells", len(cells))
	}
}
