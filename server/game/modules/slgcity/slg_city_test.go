package slgcity_test

import (
	"testing"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/game/modules/player/model"
)

func TestSlgAttrTableSixSourcesZeroResidualAndGameClockQueue(t *testing.T) {
	clock.Reset()
	defer clock.Reset()

	cfgSvc := config.NewConfigService("")
	if err := cfgSvc.Load(); err != nil {
		t.Fatalf("load config failed: %v", err)
	}

	// 1. 验证 SlgAttrTable 六来源增量聚合与零残留清理
	tbl := model.NewSlgAttrTable()
	tbl.SetSource(model.AttrSourceBuilding, "b:1", map[int32]int64{15: 2, 1: 100})
	tbl.SetSource(model.AttrSourceTech, "t:201", map[int32]int64{1: 60})
	tbl.SetSource(model.AttrSourceHero, "h:1001", map[int32]int64{1: 120, 2: 140})
	tbl.SetSource(model.AttrSourceAllianceTech, "at:302", map[int32]int64{12: 300})
	tbl.SetSource(model.AttrSourceItemBuff, "item:atk", map[int32]int64{12: 500})
	tbl.SetSource(model.AttrSourceKingdomBuff, "king:1", map[int32]int64{12: 200})

	if got := tbl.Sum(1); got != 280 {
		t.Fatalf("atk sum mismatch: want 280, got %d", got)
	}
	if got := tbl.Sum(12); got != 1000 {
		t.Fatalf("dmg_up sum mismatch: want 1000, got %d", got)
	}

	// 增量替换 b:1（去掉 atk 仅保留队列数 3），旧 atk 必须彻底清零无残留
	tbl.SetSource(model.AttrSourceBuilding, "b:1", map[int32]int64{15: 3})
	if got := tbl.Sum(1); got != 180 {
		t.Fatalf("after incremental replace atk mismatch: want 180, got %d", got)
	}
	// 退盟清空整个 AllianceTech 来源
	tbl.ClearSourceType(model.AttrSourceAllianceTech)
	if got := tbl.Sum(12); got != 700 {
		t.Fatalf("after ClearSourceType dmg_up mismatch: want 700, got %d", got)
	}

	// 2. 验证新角色建模、离线资源累计受 GameClock 快进驱动
	pm := model.NewDefaultPlayerModel(10001, "alice", "亚瑟王", 1, 1)
	if pm.ItemCount(model.ItemFood) != 50000 || len(pm.Doc.SlgData.Heroes) != 2 {
		t.Fatalf("unexpected default player model: food=%d heroes=%d", pm.ItemCount(model.ItemFood), len(pm.Doc.SlgData.Heroes))
	}
	clock.AdvanceMillis(2 * 3600 * 1000) // 快进 2 小时
	pendingFood := pm.PendingResourceForBuilding(2, clock.NowMillis())
	if pendingFood <= 0 {
		t.Fatalf("expected positive pending food after 2h GameClock advance, got %d", pendingFood)
	}
}
