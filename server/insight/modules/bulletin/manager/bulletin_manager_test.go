package manager

import (
	"testing"

	"simplegoactor/server/common/db"
	"simplegoactor/server/insight/modules/bulletin/model"
)

func TestValidateBulletinFieldsAndStatus(t *testing.T) {
	nowMs := int64(1_000_000)

	// 1. 登录公告正常校验通过
	validLogin := &model.SaveBulletinRequest{
		Type:      BulletinTypeLogin,
		Title:     "开服维护公告",
		Content:   "将于明日凌晨维护",
		Weight:    10,
		SectorIDs: []int32{1, 2},
		BeginTime: nowMs,
		EndTime:   nowMs + 3600_000,
	}
	if err := ValidateBulletinFields(validLogin, nowMs, true); err != nil {
		t.Fatalf("expected valid login bulletin, got error: %v", err)
	}

	// 2. 登录公告缺少标题失败
	invalidLogin := *validLogin
	invalidLogin.Title = "   "
	if err := ValidateBulletinFields(&invalidLogin, nowMs, true); err == nil {
		t.Fatalf("expected error for empty login bulletin title")
	}

	// 3. 滚屏公告缺少播报间隔或显示位置失败
	invalidScroll := &model.SaveBulletinRequest{
		Type:      BulletinTypeScroll,
		Content:   "KvK 即将开启",
		BeginTime: nowMs,
		EndTime:   nowMs + 3600_000,
		Duration:  0,
		Position:  []int32{1},
	}
	if err := ValidateBulletinFields(invalidScroll, nowMs, true); err == nil {
		t.Fatalf("expected error for non-positive scroll duration")
	}

	// 4. 校验待生效 / 生效中 / 已下线实时状态计算
	doc := &db.DbGmBulletin{BeginTime: nowMs + 1000, EndTime: nowMs + 5000}
	if status := ComputeBulletinStatus(doc, nowMs); status != BulletinStatusPending {
		t.Fatalf("want pending, got %s", status)
	}
	if status := ComputeBulletinStatus(doc, nowMs+2000); status != BulletinStatusActive {
		t.Fatalf("want active, got %s", status)
	}
	if status := ComputeBulletinStatus(doc, nowMs+5000); status != BulletinStatusOffline {
		t.Fatalf("want offline at endTime, got %s", status)
	}
	doc.Offline = true
	if status := ComputeBulletinStatus(doc, nowMs+2000); status != BulletinStatusOffline {
		t.Fatalf("want offline when manually offlined, got %s", status)
	}
}
