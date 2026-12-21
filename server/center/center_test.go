package center_test

import (
	"testing"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/center/modules/actorhandler"
	"simplegoactor/server/center/modules/crosschat"
	crosschatmgr "simplegoactor/server/center/modules/crosschat/manager"
	"simplegoactor/server/center/modules/crossrank"
	crossrankmgr "simplegoactor/server/center/modules/crossrank/manager"
	"simplegoactor/server/center/modules/mail"
	mailmgr "simplegoactor/server/center/modules/mail/manager"
	"simplegoactor/server/center/modules/slgkvk"
	kvkmgr "simplegoactor/server/center/modules/slgkvk/manager"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

func TestCenterMailRankAndKvkSettlement(t *testing.T) {
	cfgSvc := config.NewConfigService("")
	if err := cfgSvc.Load(); err != nil {
		t.Fatalf("load config failed: %v", err)
	}

	c := di.NewContainer()
	mailSvc := &mail.MailService{}
	chatSvc := &crosschat.CrossChatService{}
	rankSvc := &crossrank.CrossRankService{}
	kvkSvc := &slgkvk.SlgKvkService{}
	h := &actorhandler.CenterActorHandler{}
	c.Provide(
		actor.NewActorManager(),
		&id.IDService{},
		&mailmgr.MailProtoManager{},
		&mailmgr.MailManager{}, mailSvc,
		&crosschatmgr.CrossChatManager{}, chatSvc,
		&crossrankmgr.CrossRankManager{}, rankSvc,
		&kvkmgr.SlgKvkManager{}, kvkSvc,
		h,
	)
	if err := c.ValidateWiring(); err != nil {
		t.Fatalf("center DI wiring failed: %v", err)
	}
	h.RegisterActorHandlers()
	defer func() {
		_ = kvkSvc.Stop()
		_ = rankSvc.Stop()
		_ = chatSvc.Stop()
		_ = mailSvc.Stop()
	}()

	// 1. 测试跨服三榜（个人/联盟/区服）跳表积分与精准排名
	_, _ = rankSvc.ReportScore(&rpcpb.CenterKvkReportScoreAsk{
		PlayerId: 10001, PlayerName: "Arthur", AllianceId: 20001, AllianceName: "骑士团", AllianceTag: "KNT",
		HomeSector: 1, ScoreDelta: 3000, KillsDelta: 300,
	})
	_, _ = rankSvc.ReportScore(&rpcpb.CenterKvkReportScoreAsk{
		PlayerId: 10002, PlayerName: "Ignis", AllianceId: 20002, AllianceName: "烈焰盟", AllianceTag: "FIR",
		HomeSector: 2, ScoreDelta: 5500, KillsDelta: 550,
	})

	qAns, err := rankSvc.QueryRank(&rpcpb.CenterCrossRankQueryAsk{
		RankType: int32(clientpb.RankType_RANK_TYPE_KVK_PLAYER_SCORE),
		TopN:     10,
		EntityId: 10001,
	})
	if err != nil || qAns.GetErrorCode() != 0 {
		t.Fatalf("query cross rank failed: %v", err)
	}
	var rankResp clientpb.RankListResp
	_ = proto.Unmarshal(qAns.GetPayloadRaw(), &rankResp)
	if len(rankResp.GetEntries()) != 2 || rankResp.GetEntries()[0].GetEntityId() != 10002 || rankResp.GetMyEntry().GetRank() != 2 {
		t.Fatalf("unexpected cross rank result: entries=%v my=%v", rankResp.GetEntries(), rankResp.GetMyEntry())
	}

	// 2. 推进 KvK 进入激战期 -> 结算期，验证自动生成赛季奖励邮件与幂等领奖
	_, _ = kvkSvc.AdminAdvancePhase(3)       // Fighting
	advAns, _ := kvkSvc.AdminAdvancePhase(4) // Settling
	if !advAns.GetOk() || advAns.GetPhase() != 4 {
		t.Fatalf("advance to settling failed: %+v", advAns)
	}

	// 榜一 10002 应收到含参与奖 + 冠军奖的结算邮件
	listAns, _ := mailSvc.ListMail(&rpcpb.CenterListMailAsk{PlayerId: 10002})
	var mailList clientpb.MailListResp
	_ = proto.Unmarshal(listAns.GetPayloadRaw(), &mailList)
	if len(mailList.GetMails()) != 1 || len(mailList.GetMails()[0].GetAttachments()) != 2 {
		t.Fatalf("expected 1 kvk reward mail with 2 attachments for top1, got %+v", mailList.GetMails())
	}

	mailID := mailList.GetMails()[0].GetMailId()
	claim1, _ := mailSvc.ClaimMail(&rpcpb.CenterClaimMailAsk{PlayerId: 10002, MailId: mailID})
	if claim1.GetErrorCode() != 0 || len(claim1.GetClaimedItems()) != 2 {
		t.Fatalf("first claim failed: %+v", claim1)
	}
	// 幂等重复领奖必须拒绝
	claim2, _ := mailSvc.ClaimMail(&rpcpb.CenterClaimMailAsk{PlayerId: 10002, MailId: mailID})
	if claim2.GetErrorCode() != int32(clientpb.ErrorCode_MAIL_ALREADY_CLAIMED) {
		t.Fatalf("expected MAIL_ALREADY_CLAIMED on duplicate claim, got %d", claim2.GetErrorCode())
	}
}
