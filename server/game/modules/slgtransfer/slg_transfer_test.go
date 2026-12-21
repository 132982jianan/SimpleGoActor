package slgtransfer_test

import (
	"testing"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/game/modules/slgtransfer/manager"
)

// TestTransferTokenOneTimeAndExpiry 验证同构切服一次性 30 秒免密票据的原子核销与过期淘汰
func TestTransferTokenOneTimeAndExpiry(t *testing.T) {
	clock.SetOffsetMillis(0)
	mgr := &manager.SlgTransferManager{}

	tok := mgr.IssueTransferToken("alice", 10001, 2)
	if tok == "" {
		t.Fatalf("expected non-empty transfer token")
	}

	// 第一次核销应成功
	entry, ok := mgr.ConsumeTransferToken(tok)
	if !ok || entry == nil {
		t.Fatalf("first consume should succeed")
	}
	if entry.Account != "alice" || entry.PlayerID != 10001 || entry.HomeSectorID != 2 {
		t.Fatalf("unexpected token entry: %+v", entry)
	}

	// 第二次重放必须失败（一次性票据防重放）
	if _, ok2 := mgr.ConsumeTransferToken(tok); ok2 {
		t.Fatalf("replaying consumed transfer token must fail")
	}

	// 校验 30 秒 TTL 过期自动作废
	tok2 := mgr.IssueTransferToken("bob", 10002, 1)
	clock.AdvanceMillis(35_000)
	defer clock.SetOffsetMillis(0)
	if _, okExpired := mgr.ConsumeTransferToken(tok2); okExpired {
		t.Fatalf("expired transfer token must be rejected")
	}
}
