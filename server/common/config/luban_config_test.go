package config_test

import (
	"testing"

	"simplegoactor/server/common/config"
)

func TestLoadLubanGlobalConfig(t *testing.T) {
	configService := config.NewConfigService("")
	if err := configService.Load(); err != nil {
		t.Fatalf("load luban global config failed: %v", err)
	}

	globalCfg := config.Global()
	if globalCfg.InitBeans != 1000 {
		t.Fatalf("unexpected InitBeans: got %d want 1000", globalCfg.InitBeans)
	}
	if globalCfg.InitScore != 1000 {
		t.Fatalf("unexpected InitScore: got %d want 1000", globalCfg.InitScore)
	}
	if globalCfg.DailyClaimBeans != 200 {
		t.Fatalf("unexpected DailyClaimBeans: got %d want 200", globalCfg.DailyClaimBeans)
	}
	if globalCfg.MatchEntryFee != 50 {
		t.Fatalf("unexpected MatchEntryFee: got %d want 50", globalCfg.MatchEntryFee)
	}
	if globalCfg.ScoreWinDelta != 10 || globalCfg.ScoreLoseDelta != 10 {
		t.Fatalf("unexpected score deltas: win=%d lose=%d", globalCfg.ScoreWinDelta, globalCfg.ScoreLoseDelta)
	}
	if globalCfg.PlayerSaveIntervalSec != 300 || globalCfg.StaleAccountExpireSec != 60 {
		t.Fatalf("unexpected intervals: save=%d stale=%d", globalCfg.PlayerSaveIntervalSec, globalCfg.StaleAccountExpireSec)
	}
	if globalCfg.WsReadTimeoutSec != 30 || globalCfg.WsWriteTimeoutSec != 20 || globalCfg.RpcCallTimeoutSec != 10 {
		t.Fatalf("unexpected timeouts: wsRead=%d wsWrite=%d rpc=%d",
			globalCfg.WsReadTimeoutSec, globalCfg.WsWriteTimeoutSec, globalCfg.RpcCallTimeoutSec)
	}
}
