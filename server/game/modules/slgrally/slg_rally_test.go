package slgrally_test

import (
	"testing"
	"time"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/actorhandler"
	"simplegoactor/server/game/modules/slgrally"
	rallyactor "simplegoactor/server/game/modules/slgrally/actor"
	rallymgr "simplegoactor/server/game/modules/slgrally/manager"
	"simplegoactor/server/game/modules/slgrallymgr"
	rallymgractor "simplegoactor/server/game/modules/slgrallymgr/actor"
	rallymgrmgr "simplegoactor/server/game/modules/slgrallymgr/manager"
)

// TestSlgRallyActorIndexLifecycle 验证集结索引完全由 SlgRallyMgrActor 无锁维护，且关闭后不泄漏僵尸 Actor
func TestSlgRallyActorIndexLifecycle(t *testing.T) {
	clock.SetOffsetMillis(0)
	defer clock.SetOffsetMillis(0)

	appConfig := config.DefaultConfig()
	appConfig.Node.Kind = "game"
	appConfig.Node.ID = 1
	appConfig.Node.ServerID = 1

	container := di.NewContainer()
	container.Provide(
		appConfig,
		&id.IDService{},
		actor.NewActorManager(),
		&rallymgrmgr.SlgRallyMgrManager{},
		&slgrallymgr.SlgRallyMgrService{},
		&rallymgr.SlgRallyProtoManager{},
		&rallymgr.SlgRallyManager{},
		&slgrally.SlgRallyService{},
		&actorhandler.SlgRallyMgrActorHandler{},
		&actorhandler.SlgRallyActorHandler{},
	)
	holder := &struct {
		rallyService    *slgrally.SlgRallyService       `inject:""`
		rallyMgrService *slgrallymgr.SlgRallyMgrService `inject:""`
		rallyHandler    *actorhandler.SlgRallyActorHandler    `inject:""`
		rallyMgrHandler *actorhandler.SlgRallyMgrActorHandler `inject:""`
	}{}
	container.Provide(holder)
	if err := container.ValidateWiring(); err != nil {
		t.Fatalf("di wiring failed: %v", err)
	}
	holder.rallyMgrHandler.RegisterActorHandlers()
	holder.rallyHandler.RegisterActorHandlers()
	defer func() {
		_ = holder.rallyService.Stop()
		_ = holder.rallyMgrService.Stop()
		actor.SetDefaultActorManager(nil)
	}()

	const allianceID int64 = 88001

	// 1. 查询无集结联盟时返回空，且绝不拉起空闲索引 Actor
	if rallies := holder.rallyService.CallSlgRallyActorListByAlliance(allianceID); len(rallies) != 0 {
		t.Fatalf("expected 0 rallies, got %d", len(rallies))
	}
	if activeMgr := actor.ActiveCount[rallymgractor.SlgRallyMgrActorID](); activeMgr != 0 {
		t.Fatalf("querying empty alliance must not spawn SlgRallyMgrActor, got %d", activeMgr)
	}

	// 2. 创建集结后可查到 1 个活跃集结房间与 1 个索引 Actor
	rallyInfo, code := holder.rallyService.CallSlgRallyActorCreate(allianceID, &rpcpb.SlgRallyCreateAsk{
		ServerId:       1,
		AllianceId:     allianceID,
		AllianceTag:    "KNT",
		HomeSectorId:   1,
		LeaderPlayerId: 10001,
		LeaderName:     "alice",
		LeaderCityX:    100,
		LeaderCityY:    100,
		TargetX:        120,
		TargetY:        120,
		PrepareSec:     60,
		MaxTroops:      20000,
		Units:          map[int32]int32{11: 500},
	})
	if code != clientpb.ErrorCode_ERROR_CODE_OK || rallyInfo == nil || rallyInfo.GetRallyId() <= 0 {
		t.Fatalf("CreateRally failed: code=%v info=%v", code, rallyInfo)
	}
	rallyID := rallyInfo.GetRallyId()

	rallies := holder.rallyService.CallSlgRallyActorListByAlliance(allianceID)
	if len(rallies) != 1 || rallies[0].GetRallyId() != rallyID {
		t.Fatalf("expected 1 active rally (%d), got %+v", rallyID, rallies)
	}

	// 3. 队长解散集结后：SlgRallyActor 关闭、SlgRallyMgrActor 收到异步注销并自动关闭、再次查询不会拉起僵尸 Actor
	_, cancelCode := holder.rallyService.CallSlgRallyActorKickOrCancel(rallyID, 10001, true, 0)
	if cancelCode != clientpb.ErrorCode_ERROR_CODE_OK {
		t.Fatalf("CancelRally failed: code=%v", cancelCode)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if actor.ActiveCount[rallyactor.SlgRallyActorID]() == 0 && actor.ActiveCount[rallymgractor.SlgRallyMgrActorID]() == 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if activeRally := actor.ActiveCount[rallyactor.SlgRallyActorID](); activeRally != 0 {
		t.Fatalf("expected 0 active SlgRallyActor after cancel, got %d", activeRally)
	}
	if activeMgr := actor.ActiveCount[rallymgractor.SlgRallyMgrActorID](); activeMgr != 0 {
		t.Fatalf("expected 0 active SlgRallyMgrActor after cancel, got %d", activeMgr)
	}

	// 4. 再次查询已解散集结或联盟列表，均不会拉起任何僵尸 Actor
	if _, err := actor.CallProto[*rpcpb.SlgRallyQueryAnswer](rallyactor.SlgRallyActorID{RallyID: rallyID}, &rpcpb.SlgRallyQueryAsk{}); err == nil {
		t.Fatalf("querying closed rally must return ErrActorNotFound")
	}
	if activeRally := actor.ActiveCount[rallyactor.SlgRallyActorID](); activeRally != 0 {
		t.Fatalf("querying closed rally spawned zombie SlgRallyActor: %d", activeRally)
	}
	if ralliesAfter := holder.rallyService.CallSlgRallyActorListByAlliance(allianceID); len(ralliesAfter) != 0 {
		t.Fatalf("expected 0 rallies after cancel, got %d", len(ralliesAfter))
	}
}
