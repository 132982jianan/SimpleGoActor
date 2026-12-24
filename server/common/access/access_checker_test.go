package access

import (
	"testing"

	"simplegoactor/server/common/db"
)

func TestBlockAndWhitelistEffectiveness(t *testing.T) {
	nowMs := int64(5_000_000)

	// 1. 永久封禁与未过期封禁生效，已解封或已过期失效
	if !IsBlockActive(&db.DbGmBlock{Permanent: true, Removed: false}, nowMs) {
		t.Fatalf("permanent block should be active")
	}
	if !IsBlockActive(&db.DbGmBlock{EndTime: nowMs + 1000, Removed: false}, nowMs) {
		t.Fatalf("unexpired timed block should be active")
	}
	if IsBlockActive(&db.DbGmBlock{EndTime: nowMs, Removed: false}, nowMs) {
		t.Fatalf("expired timed block should not be active")
	}
	if IsBlockActive(&db.DbGmBlock{Permanent: true, Removed: true}, nowMs) {
		t.Fatalf("removed block should not be active")
	}

	// 2. 白名单启用且未过期才生效
	if !IsWhitelistEffective(&db.DbGmWhitelist{Enabled: true, ExpireAt: 0}, nowMs) {
		t.Fatalf("permanent enabled whitelist should be effective")
	}
	if !IsWhitelistEffective(&db.DbGmWhitelist{Enabled: true, ExpireAt: nowMs + 1000}, nowMs) {
		t.Fatalf("unexpired enabled whitelist should be effective")
	}
	if IsWhitelistEffective(&db.DbGmWhitelist{Enabled: false, ExpireAt: 0}, nowMs) {
		t.Fatalf("disabled whitelist should not be effective")
	}
	if IsWhitelistEffective(&db.DbGmWhitelist{Enabled: true, ExpireAt: nowMs}, nowMs) {
		t.Fatalf("expired whitelist should not be effective")
	}
}
