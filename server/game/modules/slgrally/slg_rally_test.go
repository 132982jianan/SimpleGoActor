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

/*
测试用集结大地图回调桩：记录发车大军载荷、驰援摘除与迟到/踢人召回事件
*/
type stubRallyLaunchCallback struct {
	launched []rallymgr.RallyLaunchPayload //收到的发车大军载荷列表
	recalled []int64                       //收到的召回部队 ID 列表
	consumed []int64                       //收到的抵达摘除部队 ID 列表
}

func (stub *stubRallyLaunchCallback) PostSlgMapActorLaunchRallyArmy(launch rallymgr.RallyLaunchPayload) {
	stub.launched = append(stub.launched, launch)
}

func (stub *stubRallyLaunchCallback) PostSlgMapActorRecallTroop(_ int64, troopID int64) {
	stub.recalled = append(stub.recalled, troopID)
}

func (stub *stubRallyLaunchCallback) PostSlgMapActorConsumeRallyTroop(troopID int64) {
	stub.consumed = append(stub.consumed, troopID)
}

// TestSlgRallyJoinMarchArriveAndLateRecall 验证万国觉醒式驰援行军抵达、中途撤军、迟到召回与按贡献者发车闭环
func TestSlgRallyJoinMarchArriveAndLateRecall(t *testing.T) {
	clock.SetOffsetMillis(0)
	defer clock.SetOffsetMillis(0)

	appConfig := config.DefaultConfig()
	appConfig.Node.Kind = "game"
	appConfig.Node.ID = 1
	appConfig.Node.ServerID = 1

	callbackStub := &stubRallyLaunchCallback{}
	rallyManager := &rallymgr.SlgRallyManager{}

	container := di.NewContainer()
	container.Provide(
		appConfig,
		&id.IDService{},
		actor.NewActorManager(),
		&rallymgrmgr.SlgRallyMgrManager{},
		&slgrallymgr.SlgRallyMgrService{},
		&rallymgr.SlgRallyProtoManager{},
		rallyManager,
		&slgrally.SlgRallyService{},
		&actorhandler.SlgRallyMgrActorHandler{},
		&actorhandler.SlgRallyActorHandler{},
	)
	holder := &struct {
		rallyService    *slgrally.SlgRallyService              `inject:""`
		rallyMgrService *slgrallymgr.SlgRallyMgrService        `inject:""`
		rallyHandler    *actorhandler.SlgRallyActorHandler     `inject:""`
		rallyMgrHandler *actorhandler.SlgRallyMgrActorHandler  `inject:""`
	}{}
	container.Provide(holder)
	if err := container.ValidateWiring(); err != nil {
		t.Fatalf("di wiring failed: %v", err)
	}
	rallyManager.SetLaunchCallback(callbackStub)
	holder.rallyMgrHandler.RegisterActorHandlers()
	holder.rallyHandler.RegisterActorHandlers()
	defer func() {
		_ = holder.rallyService.Stop()
		_ = holder.rallyMgrService.Stop()
		actor.SetDefaultActorManager(nil)
	}()

	const allianceID int64 = 99001

	// 1. 队长发起集结（30秒准备），自动处于已集结状态并携带 LeaderCityX/Y
	rallyInfo, code := holder.rallyService.CallSlgRallyActorCreate(allianceID, &rpcpb.SlgRallyCreateAsk{
		ServerId:       1,
		AllianceId:     allianceID,
		AllianceTag:    "ROK",
		HomeSectorId:   1,
		LeaderPlayerId: 20001,
		LeaderName:     "leader1",
		LeaderCityX:    120,
		LeaderCityY:    130,
		TargetX:        140,
		TargetY:        145,
		PrepareSec:     30,
		MaxTroops:      20000,
		HeroIds:        []int32{101},
		Units:          map[int32]int32{11: 1000},
		LeaderTroopId:  50001,
	})
	if code != clientpb.ErrorCode_ERROR_CODE_OK || rallyInfo == nil {
		t.Fatalf("create rally failed: code=%v", code)
	}
	if rallyInfo.GetLeaderCityX() != 120 || rallyInfo.GetLeaderCityY() != 130 {
		t.Fatalf("expected leader city (120,130), got (%d,%d)", rallyInfo.GetLeaderCityX(), rallyInfo.GetLeaderCityY())
	}
	rallyID := rallyInfo.GetRallyId()

	// 2. 队长不可重复加入自己的集结
	if _, selfCode := holder.rallyService.CallSlgRallyActorJoin(rallyID, &rpcpb.SlgRallyJoinAsk{
		PlayerId:   20001,
		AllianceId: allianceID,
		Units:      map[int32]int32{11: 500},
		TroopId:    50002,
	}); selfCode != clientpb.ErrorCode_SLG_RALLY_NO_PERMISSION {
		t.Fatalf("expected leader self-join rejected, got %v", selfCode)
	}

	// 3. 盟友 2、盟友 3、盟友 4 加入集结，初始状态必须均为 Arrived=false（驰援行军中）
	joinRes2, code2 := holder.rallyService.CallSlgRallyActorJoin(rallyID, &rpcpb.SlgRallyJoinAsk{
		PlayerId:   20002,
		Nickname:   "ally2",
		AllianceId: allianceID,
		HeroIds:    []int32{102},
		Units:      map[int32]int32{11: 1500},
		HomeCityX:  110,
		HomeCityY:  125,
		TroopId:    50002,
	})
	if code2 != clientpb.ErrorCode_ERROR_CODE_OK || joinRes2 == nil || joinRes2.LeaderCityX != 120 || joinRes2.LeaderCityY != 130 {
		t.Fatalf("ally2 join failed: code=%v res=%+v", code2, joinRes2)
	}
	if joinRes2.RallyInfo.GetMembers()[1].GetArrived() {
		t.Fatalf("ally2 must start as Arrived=false while marching to leader city")
	}

	// 盟友 2 不可重复加入同一集结
	if _, dupCode := holder.rallyService.CallSlgRallyActorJoin(rallyID, &rpcpb.SlgRallyJoinAsk{
		PlayerId:   20002,
		AllianceId: allianceID,
		Units:      map[int32]int32{11: 200},
		TroopId:    50099,
	}); dupCode != clientpb.ErrorCode_SLG_RALLY_NO_PERMISSION {
		t.Fatalf("expected duplicate join rejected, got %v", dupCode)
	}

	_, code3 := holder.rallyService.CallSlgRallyActorJoin(rallyID, &rpcpb.SlgRallyJoinAsk{
		PlayerId:   20003,
		Nickname:   "ally3_late",
		AllianceId: allianceID,
		Units:      map[int32]int32{12: 800},
		HomeCityX:  200,
		HomeCityY:  200,
		TroopId:    50003,
	})
	if code3 != clientpb.ErrorCode_ERROR_CODE_OK {
		t.Fatalf("ally3 join failed: %v", code3)
	}
	_, code4 := holder.rallyService.CallSlgRallyActorJoin(rallyID, &rpcpb.SlgRallyJoinAsk{
		PlayerId:   20004,
		Nickname:   "ally4_leave",
		AllianceId: allianceID,
		Units:      map[int32]int32{11: 600},
		HomeCityX:  130,
		HomeCityY:  140,
		TroopId:    50004,
	})
	if code4 != clientpb.ErrorCode_ERROR_CODE_OK {
		t.Fatalf("ally4 join failed: %v", code4)
	}

	// 4. 盟友 4 中途主动撤军 -> 移出未抵达成员；盟友 2 抵达队长主城 -> Arrived=true 并触发摘除驰援部队回调
	leaveAnswer, err := actor.CallProto[*rpcpb.SlgRallyLeaveAnswer](
		rallyactor.SlgRallyActorID{RallyID: rallyID},
		&rpcpb.SlgRallyLeaveAsk{PlayerId: 20004, TroopId: 50004},
	)
	if err != nil || !leaveAnswer.GetOk() {
		t.Fatalf("ally4 leave failed: err=%v ans=%v", err, leaveAnswer)
	}
	arriveAnswer, err := actor.CallProto[*rpcpb.SlgRallyArriveAnswer](
		rallyactor.SlgRallyActorID{RallyID: rallyID},
		&rpcpb.SlgRallyArriveAsk{PlayerId: 20002, TroopId: 50002},
	)
	if err != nil || !arriveAnswer.GetOk() {
		t.Fatalf("ally2 arrive failed: err=%v ans=%v", err, arriveAnswer)
	}
	if len(callbackStub.consumed) != 1 || callbackStub.consumed[0] != 50002 {
		t.Fatalf("expected consume callback for troop 50002, got %+v", callbackStub.consumed)
	}

	// 5. 推进逻辑时钟超过 30 秒并触发 Tick：盟友 1+2 合成大军发车（2500兵、2名贡献者），迟到的盟友 3 收到大地图召回回调
	clock.SetOffsetMillis(35 * 1000)
	if _, tickErr := actor.CallProto[*rpcpb.SlgRallyTickAnswer](
		rallyactor.SlgRallyActorID{RallyID: rallyID},
		&rpcpb.SlgRallyTickAsk{},
	); tickErr != nil {
		t.Fatalf("rally tick failed: %v", tickErr)
	}

	if len(callbackStub.launched) != 1 {
		t.Fatalf("expected 1 launched rally army, got %d", len(callbackStub.launched))
	}
	launched := callbackStub.launched[0]
	if launched.LeaderTroopID != 50001 {
		t.Fatalf("expected leader troop id 50001, got %d", launched.LeaderTroopID)
	}
	if launched.MergedUnits[11] != 2500 || launched.MergedUnits[12] != 0 {
		t.Fatalf("expected merged units {11:2500}, got %+v", launched.MergedUnits)
	}
	if len(launched.Contributors) != 2 {
		t.Fatalf("expected 2 arrived contributors, got %d", len(launched.Contributors))
	}
	if len(callbackStub.recalled) != 1 || callbackStub.recalled[0] != 50003 {
		t.Fatalf("expected late ally3 troop 50003 recalled on map, got %+v", callbackStub.recalled)
	}
}
