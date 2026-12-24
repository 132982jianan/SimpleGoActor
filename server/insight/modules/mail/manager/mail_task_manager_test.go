package manager

import (
	"testing"

	"simplegoactor/server/insight/modules/mail/model"
)

func TestNormalizeAndValidateMailTask(t *testing.T) {
	nowMs := int64(2_000_000)

	// 1. 合法指定区服任务：自动合并重复附件并裁剪有效期
	req := &model.SaveMailTaskRequest{
		Title:          "维护补偿",
		Content:        "感谢各位领主耐心等待",
		Scope:          MailScopeSectors,
		SectorIDs:      []int32{2, 1, 2},
		MinCastleLevel: 5,
		MaxCastleLevel: 25,
		Attachments: []model.MailAttachmentItem{
			{ItemID: 1001, Count: 1000},
			{ItemID: 1001, Count: 500},
			{ItemID: 50001, Count: 2},
		},
		ValidityDays: 999,
		SendNow:      true,
	}
	taskDoc, err := normalizeAndValidateMailTask(req, nowMs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(taskDoc.SectorIDs) != 2 || taskDoc.SectorIDs[0] != 1 || taskDoc.SectorIDs[1] != 2 {
		t.Fatalf("unexpected deduped sectorIds: %v", taskDoc.SectorIDs)
	}
	if len(taskDoc.Attachments) != 2 || taskDoc.Attachments[0].Count != 1500 {
		t.Fatalf("expected merged attachments, got %+v", taskDoc.Attachments)
	}
	if taskDoc.ValidityDays != 365 {
		t.Fatalf("expected clamped validityDays=365, got %d", taskDoc.ValidityDays)
	}

	// 2. 指定角色模式缺少玩家 ID 报错
	badRoleReq := &model.SaveMailTaskRequest{
		Title:   "单人补偿",
		Content: "测试",
		Scope:   MailScopeRoles,
	}
	if _, err := normalizeAndValidateMailTask(badRoleReq, nowMs); err == nil {
		t.Fatalf("expected error when scope=roles without playerIds")
	}

	// 3. 主城等级下限大于上限报错
	badLevelReq := &model.SaveMailTaskRequest{
		Title:          "等级补偿",
		Content:        "测试",
		Scope:          MailScopeAll,
		MinCastleLevel: 20,
		MaxCastleLevel: 10,
	}
	if _, err := normalizeAndValidateMailTask(badLevelReq, nowMs); err == nil {
		t.Fatalf("expected error when minCastleLevel > maxCastleLevel")
	}
}
