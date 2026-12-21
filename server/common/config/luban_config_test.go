package config

import "testing"

func TestLoadAllSlgLubanTables(t *testing.T) {
	service := NewConfigService("")
	if err := service.Load(); err != nil {
		t.Fatalf("ConfigService.Load failed: %v", err)
	}

	globalCfg := Global()
	if globalCfg.SlgMapSize != 600 || globalCfg.SlgRegionGridCount != 6 {
		t.Fatalf("unexpected map config: size=%d grid=%d", globalCfg.SlgMapSize, globalCfg.SlgRegionGridCount)
	}
	if globalCfg.SlgKvkServerId != 1001 {
		t.Fatalf("expected kvk server id 1001, got %d", globalCfg.SlgKvkServerId)
	}

	tables := Tables()
	if len(tables.TbSlgHeroConfig.GetDataList()) != 8 {
		t.Fatalf("expected 8 SLG heroes, got %d", len(tables.TbSlgHeroConfig.GetDataList()))
	}
	if len(tables.TbSlgUnitConfig.GetDataList()) != 16 {
		t.Fatalf("expected 16 SLG unit tiers (4x4), got %d", len(tables.TbSlgUnitConfig.GetDataList()))
	}
	if tables.TbItemConfig.Get(1001) == nil || tables.TbItemConfig.Get(50401) == nil {
		t.Fatalf("expected core SLG items 1001 and 50401 present")
	}
}
