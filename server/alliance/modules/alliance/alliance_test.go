package alliance_test

import (
	"sync"
	"testing"

	"simplegoactor/server/alliance/modules/actorhandler"
	"simplegoactor/server/alliance/modules/alliance"
	"simplegoactor/server/alliance/modules/alliance/manager"
	"simplegoactor/server/alliance/modules/alliancemgr"
	mgrmanager "simplegoactor/server/alliance/modules/alliancemgr/manager"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
)

type recordedNotify struct {
	serverID int32
	ask      *rpcpb.GameAllianceNotifyAsk
}

func setupAllianceTest(t *testing.T) (*alliance.AllianceService, *alliancemgr.AllianceMgrService, *manager.AllianceManager, *[]recordedNotify, *sync.Mutex) {
	t.Helper()
	cfgSvc := config.NewConfigService("")
	if err := cfgSvc.Load(); err != nil {
		t.Fatalf("load config failed: %v", err)
	}

	c := di.NewContainer()
	mgrMgr := &mgrmanager.AllianceMgrManager{}
	mgrSvc := &alliancemgr.AllianceMgrService{}
	mgr := &manager.AllianceManager{}
	svc := &alliance.AllianceService{}
	mgrH := &actorhandler.AllianceMgrActorHandler{}
	actH := &actorhandler.AllianceActorHandler{}
	c.Provide(
		actor.NewActorManager(),
		&id.IDService{},
		mgrMgr,
		mgrSvc,
		&manager.AllianceProtoManager{},
		mgr,
		svc,
		mgrH,
		actH,
	)
	if err := c.ValidateWiring(); err != nil {
		t.Fatalf("DI wiring failed: %v", err)
	}
	mgrH.RegisterActorHandlers()
	actH.RegisterActorHandlers()

	var mu sync.Mutex
	var events []recordedNotify
	mgr.SetNotifier(func(targetServerID int32, ask *rpcpb.GameAllianceNotifyAsk) {
		mu.Lock()
		events = append(events, recordedNotify{serverID: targetServerID, ask: ask})
		mu.Unlock()
	})

	t.Cleanup(func() {
		_ = svc.Stop()
		_ = mgrSvc.Stop()
	})
	return svc, mgrSvc, mgr, &events, &mu
}

func TestAllianceSectorIsolationHelpAndTechActivePush(t *testing.T) {
	svc, mgrSvc, _, events, mu := setupAllianceTest(t)

	//1. 1服玩家 10001 创建联盟
	createAns, err := svc.CallAllianceActorInitNew(&rpcpb.AllianceRpcCreateAsk{
		SectorId:        1,
		CurrentServerId: 1,
		PlayerId:        10001,
		Nickname:        "Arthur",
		Power:           50000,
		Name:            "荣耀骑士团",
		Tag:             "KNT",
	})
	if err != nil || createAns.GetErrorCode() != int32(clientpb.ErrorCode_ERROR_CODE_OK) {
		t.Fatalf("create alliance failed: code=%v err=%v", createAns.GetErrorCode(), err)
	}
	aid := createAns.GetAllianceId()

	//验证分服列表查询隔离：1服可见，2服不可见
	listS1, _ := mgrSvc.CallAllianceMgrActorList(&rpcpb.AllianceRpcListAsk{SectorId: 1})
	listS2, _ := mgrSvc.CallAllianceMgrActorList(&rpcpb.AllianceRpcListAsk{SectorId: 2})
	if listS1.GetErrorCode() != 0 || len(listS1.GetPayloadRaw()) == 0 || listS2.GetErrorCode() != 0 {
		t.Fatalf("list alliances failed")
	}

	//2. 2服玩家 20001 严禁跨服加入 1服联盟
	crossAns, _ := svc.CallAllianceActorApply(&rpcpb.AllianceRpcApplyAsk{
		SectorId:        2,
		CurrentServerId: 2,
		AllianceId:      aid,
		PlayerId:        20001,
		Nickname:        "Sector2Lord",
	})
	if crossAns.GetErrorCode() != int32(clientpb.ErrorCode_ALLIANCE_CROSS_SECTOR_FORBIDDEN) {
		t.Fatalf("expected ALLIANCE_CROSS_SECTOR_FORBIDDEN, got %d", crossAns.GetErrorCode())
	}

	//3. 1服玩家 10002 申请入盟并获批
	applyAns, _ := svc.CallAllianceActorApply(&rpcpb.AllianceRpcApplyAsk{
		SectorId:        1,
		CurrentServerId: 1,
		AllianceId:      aid,
		PlayerId:        10002,
		Nickname:        "Lancelot",
		Power:           30000,
	})
	if applyAns.GetErrorCode() != 0 {
		t.Fatalf("apply failed: %d", applyAns.GetErrorCode())
	}
	approveAns, _ := svc.CallAllianceActorApprove(&rpcpb.AllianceRpcApproveAsk{
		SectorId:          1,
		AllianceId:        aid,
		OperatorPlayerId:  10001,
		ApplicantPlayerId: 10002,
		Approve:           true,
	})
	if approveAns.GetErrorCode() != 0 {
		t.Fatalf("approve failed: %d", approveAns.GetErrorCode())
	}

	//4. 玩家 10002 进入 KvK 1001 服后发起队列求助，1服盟主点击帮助应主动推送至 game1001
	_, _ = svc.CallAllianceActorUpdateMemberServer(&rpcpb.AllianceRpcUpdateMemberServerAsk{
		SectorId:        1,
		PlayerId:        10002,
		AllianceId:      aid,
		CurrentServerId: 1001,
		Online:          true,
		Power:           32000,
	})
	reqHelpAns, _ := svc.CallAllianceActorRequestHelp(&rpcpb.AllianceRpcHelpRequestAsk{
		SectorId:        1,
		AllianceId:      aid,
		PlayerId:        10002,
		Nickname:        "Lancelot",
		CurrentServerId: 1001,
		QueueId:         "q-build-1",
		QueueType:       1,
		MaxHelpCount:    5,
	})
	if reqHelpAns.GetErrorCode() != 0 {
		t.Fatalf("request help failed: %d", reqHelpAns.GetErrorCode())
	}
	clickAns, _ := svc.CallAllianceActorClickHelpAll(&rpcpb.AllianceRpcHelpClickAsk{
		SectorId:   1,
		AllianceId: aid,
		HelperId:   10001,
		HelperName: "Arthur",
	})
	if clickAns.GetHelpedCount() != 1 {
		t.Fatalf("expected helpedCount=1, got %d", clickAns.GetHelpedCount())
	}

	mu.Lock()
	foundKvkHelpPush := false
	for _, ev := range *events {
		if ev.serverID == 1001 && ev.ask.GetEventType() == 4 && ev.ask.GetPlayerId() == 10002 && ev.ask.GetQueueId() == "q-build-1" {
			foundKvkHelpPush = true
		}
	}
	mu.Unlock()
	if !foundKvkHelpPush {
		t.Fatalf("expected active help push routed to game1001 for player 10002")
	}

	//5. 捐献联盟科技 302 升级，验证主动推送给 1服 与 1001服 全部在线成员
	donateAns, _ := svc.CallAllianceActorDonateTech(&rpcpb.AllianceRpcTechDonateAsk{
		SectorId:   1,
		AllianceId: aid,
		PlayerId:   10001,
		TechId:     302,
		ExpGain:    500,
	})
	if donateAns.GetErrorCode() != 0 || !donateAns.GetLeveledUp() || donateAns.GetTechLevels()[302] != 1 {
		t.Fatalf("expected tech 302 level up to 1, got %+v", donateAns)
	}
	mu.Lock()
	pushedServers := map[int32]bool{}
	for _, ev := range *events {
		if ev.ask.GetEventType() == 5 && ev.ask.GetTechLevels()[302] == 1 {
			pushedServers[ev.serverID] = true
		}
	}
	mu.Unlock()
	if !pushedServers[1] || !pushedServers[1001] {
		t.Fatalf("expected tech upgrade push to both server 1 and 1001, got %+v", pushedServers)
	}
}
