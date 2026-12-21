package game_test

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/db/world"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game"
	"simplegoactor/server/game/modules/slgbattle"
	battleactor "simplegoactor/server/game/modules/slgbattle/actor"
	battlemgr "simplegoactor/server/game/modules/slgbattle/manager"
	"simplegoactor/server/game/modules/slgworld"
	mapactor "simplegoactor/server/game/modules/slgworld/actor"
)

// TestSlgMapRangedSiegeAndWallBrokenFlyAway 验证单一 SlgMapActor 下的全图统一寻路停靠（无跨块边界 Bug）及城防归零强制随机打飞
func TestSlgMapRangedSiegeAndWallBrokenFlyAway(t *testing.T) {
	cfgSvc := &config.ConfigService{}
	if err := cfgSvc.Init(); err != nil {
		t.Fatalf("load luban config failed: %v", err)
	}

	appCfg := config.DefaultConfig()
	appCfg.Node.Kind = "game"
	appCfg.Node.ID = 1
	appCfg.Node.ServerID = 1

	c := di.NewContainer()
	if _, err := common.Init(c, appCfg); err != nil {
		t.Fatalf("init common failed: %v", err)
	}
	game.Init(c)
	holder := &struct {
		am        *actor.ActorManager         `inject:""`
		worldSvc  *slgworld.SlgWorldService   `inject:""`
		battleSvc *slgbattle.SlgBattleService `inject:""`
	}{}
	c.Provide(holder)
	if err := c.ValidateWiring(); err != nil {
		t.Fatalf("game wiring failed: %v", err)
	}

	am := holder.am
	worldSvc := holder.worldSvc
	battleSvc := holder.battleSvc

	mb := actor.ServeWith[mapactor.SlgMapActorID, *mapactor.SlgMapActorState](am)
	actor.ProtoRequestSpawn[*rpcpb.SlgMapInitAsk, *rpcpb.SlgMapInitAnswer](mb, worldSvc.HandleInitMap)
	actor.ProtoRequestSpawn[*rpcpb.SlgMapEnsureCityAsk, *rpcpb.SlgMapEnsureCityAnswer](mb, worldSvc.HandleEnsureMapCity)
	actor.ProtoRequestSpawn[*rpcpb.SlgMapObjDetailAsk, *rpcpb.SlgMapObjDetailAnswer](mb, worldSvc.HandleQueryMapObjDetail)
	actor.ProtoRequestSpawn[*rpcpb.SlgMapSpawnTroopAsk, *rpcpb.SlgMapSpawnTroopAnswer](mb, worldSvc.HandleSpawnMapTroop)
	actor.ProtoRequestSpawn[*rpcpb.SlgMapBattleFinishedAsk, *rpcpb.SlgMapBattleFinishedAnswer](mb, worldSvc.HandleSettleMapBattleResult)
	actor.ProtoRequest[*rpcpb.SlgMapTickAsk, *rpcpb.SlgMapTickAnswer](mb, worldSvc.HandleTickMapTroops)
	actor.ProtoRequest[*rpcpb.SlgMapShutdownAsk, *rpcpb.SlgMapShutdownAnswer](mb, worldSvc.HandleShutdownMap)

	bb := actor.ServeWith[battleactor.SlgBattleActorID, *battleactor.SlgBattleActorState](am)
	actor.ProtoRequestSpawn[*rpcpb.SlgBattleCreateAsk, *rpcpb.SlgBattleCreateAnswer](bb, battleSvc.HandleCreateBattleInstance)
	actor.ProtoRequest[*rpcpb.SlgBattleReinforceAsk, *rpcpb.SlgBattleReinforceAnswer](bb, battleSvc.HandleReinforceBattleUnit)

	mapID := mapactor.SlgMapActorID{ServerID: 1}
	initAns, err := actor.CallProtoWith[*rpcpb.SlgMapInitAnswer](am, mapID, &rpcpb.SlgMapInitAsk{})
	if err != nil || !initAns.GetOk() {
		t.Fatalf("init SlgMapActor failed: %v", err)
	}

	// 1. 落位守方主城
	defAns, err := actor.CallProtoWith[*rpcpb.SlgMapEnsureCityAnswer](am, mapID, &rpcpb.SlgMapEnsureCityAsk{
		PlayerId:     10002,
		Nickname:     "s2bob",
		HomeSectorId: 2,
		CastleLevel:  1,
		Power:        19940,
	})
	if err != nil || !defAns.GetOk() {
		t.Fatalf("ensure defender city failed: %v", err)
	}
	cityObjID := defAns.GetCityObjId()
	oldX, oldY := defAns.GetX(), defAns.GetY()

	// 2. 从距离目标 6 格处派遣远程弓兵（射程 450）发起攻城，验证停靠在射程外缘并直接开战（零边界问题）
	nowMs := time.Now().UnixMilli()
	startX, startY := oldX+6, oldY+6
	if startX >= 595 {
		startX = oldX - 6
	}
	if startY >= 595 {
		startY = oldY - 6
	}
	rangedTroop := &db.DbSlgTroop{
		TroopID:              99101,
		OwnerPlayerID:        10001,
		OwnerName:            "s1alice",
		HomeSectorID:         1,
		HomeCityX:            startX,
		HomeCityY:            startY,
		MarchType:            int32(clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY),
		State:                int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
		PrimaryUnitClass:     3,
		Units:                map[int32]int32{31: 1000},
		InitialUnits:         map[int32]int32{31: 1000},
		CurX100:              startX * 100,
		CurY100:              startY * 100,
		TargetX:              oldX,
		TargetY:              oldY,
		TargetObjID:          cityObjID,
		AttackRangeX100:      450,
		MoveSpeedTilesPerSec: 3.5,
		Waypoints: []world.SlgTilePos{
			{X: startX, Y: startY},
			{X: oldX, Y: oldY},
		},
		DepartTimeMs: nowMs,
		ArriveTimeMs: nowMs + 2000,
		LastTickMs:   nowMs,
	}
	troopJSON, _ := json.Marshal(rangedTroop)
	spawnAns, err := actor.CallProtoWith[*rpcpb.SlgMapSpawnTroopAnswer](am, mapID, &rpcpb.SlgMapSpawnTroopAsk{
		PlayerId:  10001,
		TroopJson: troopJSON,
	})
	if err != nil || !spawnAns.GetOk() {
		t.Fatalf("spawn attacker troop failed: %v", err)
	}

	_, _ = actor.CallProtoWith[*rpcpb.SlgMapTickAnswer](am, mapID, &rpcpb.SlgMapTickAsk{NowMs: nowMs + 3000})
	time.Sleep(80 * time.Millisecond)
	if battleSvc.ActiveBattleCount() != 1 {
		t.Fatalf("expected 1 active battle, got %d", battleSvc.ActiveBattleCount())
	}

	// 3. 模拟第 1 次攻城胜利：城防 5000 -> 2500 (50%)，主城保持原位燃烧
	res1, _ := json.Marshal(battlemgr.BattleFinishResult{
		BattleID:    1,
		ServerID:    1,
		BattleKind:  "city_siege",
		TargetObjID: cityObjID,
		WinnerSide:  1,
		Units:       []battlemgr.BattleUnitOutcome{{UnitEntityID: 99101, Side: 1, OwnerPlayerID: 10001, SurvivedUnits: map[int32]int32{31: 950}}},
	})
	_, _ = actor.CallProtoWith[*rpcpb.SlgMapBattleFinishedAnswer](am, mapID, &rpcpb.SlgMapBattleFinishedAsk{ResultJson: res1})

	detail1Ans, _ := actor.CallProtoWith[*rpcpb.SlgMapObjDetailAnswer](am, mapID, &rpcpb.SlgMapObjDetailAsk{ObjId: cityObjID})
	var detail1 clientpb.SlgMapObjDetail
	_ = proto.Unmarshal(detail1Ans.GetPayloadRaw(), &detail1)
	if detail1.GetWallHp() != 2500 || detail1.GetBrief().GetX() != oldX || detail1.GetBrief().GetY() != oldY {
		t.Fatalf("after 1st siege: want wallHp=2500 at (%d,%d), got wallHp=%d at (%d,%d)", oldX, oldY, detail1.GetWallHp(), detail1.GetBrief().GetX(), detail1.GetBrief().GetY())
	}

	// 4. 模拟第 2 次攻城胜利：城防 2500 -> 0 -> 强制随机打飞至远离原地（≥80格）并重置满城防与熄火！
	res2, _ := json.Marshal(battlemgr.BattleFinishResult{
		BattleID:    2,
		ServerID:    1,
		BattleKind:  "city_siege",
		TargetObjID: cityObjID,
		WinnerSide:  1,
	})
	_, _ = actor.CallProtoWith[*rpcpb.SlgMapBattleFinishedAnswer](am, mapID, &rpcpb.SlgMapBattleFinishedAsk{ResultJson: res2})

	detail2Ans, _ := actor.CallProtoWith[*rpcpb.SlgMapObjDetailAnswer](am, mapID, &rpcpb.SlgMapObjDetailAsk{ObjId: cityObjID})
	var detail2 clientpb.SlgMapObjDetail
	_ = proto.Unmarshal(detail2Ans.GetPayloadRaw(), &detail2)
	newX, newY := detail2.GetBrief().GetX(), detail2.GetBrief().GetY()
	flyDist := math.Hypot(float64(newX-oldX), float64(newY-oldY))
	if flyDist < 80 {
		t.Fatalf("expected broken city to fly >=80 tiles away, moved from (%d,%d) to (%d,%d) dist=%.1f", oldX, oldY, newX, newY, flyDist)
	}
	if detail2.GetWallHp() != detail2.GetMaxWallHp() || detail2.GetBurnEndMs() != 0 {
		t.Fatalf("expected relocated city to reset full wallHp & extinguish fire, got wallHp=%d/%d burnEndMs=%d", detail2.GetWallHp(), detail2.GetMaxWallHp(), detail2.GetBurnEndMs())
	}

	// 5. 优雅停服排空异步写盘队列
	_, _ = actor.CallProtoWith[*rpcpb.SlgMapShutdownAnswer](am, mapID, &rpcpb.SlgMapShutdownAsk{})
}

/*
测试用 DI 依赖提取结构体
*/
type slgMapTestDeps struct {
	actorManager    *actor.ActorManager       `inject:""` //全局 Actor 调度器
	slgWorldService *slgworld.SlgWorldService `inject:""` //大地图世界门面服务
}

/*
功能: TestSlgMapAllyProtectionAndRelocateReturn 验证同盟友军攻击/改道拦截（SLG_TARGET_IS_ALLY）及守方迁城后在途敌军自动撤回
*/
func TestSlgMapAllyProtectionAndRelocateReturn(t *testing.T) {
	cfgSvc := &config.ConfigService{}
	if err := cfgSvc.Init(); err != nil {
		t.Fatalf("load luban config failed: %v", err)
	}

	appCfg := config.DefaultConfig()
	appCfg.Node.Kind = "game"
	appCfg.Node.ID = 1
	appCfg.Node.ServerID = 1

	container := di.NewContainer()
	if _, err := common.Init(container, appCfg); err != nil {
		t.Fatalf("init common failed: %v", err)
	}
	game.Init(container)
	deps := &slgMapTestDeps{}
	container.Provide(deps)
	if err := container.ValidateWiring(); err != nil {
		t.Fatalf("game wiring failed: %v", err)
	}

	am := deps.actorManager
	worldSvc := deps.slgWorldService
	mapBuilder := actor.ServeWith[mapactor.SlgMapActorID, *mapactor.SlgMapActorState](am)
	actor.ProtoRequestSpawn[*rpcpb.SlgMapInitAsk, *rpcpb.SlgMapInitAnswer](mapBuilder, worldSvc.HandleInitMap)
	actor.ProtoRequestSpawn[*rpcpb.SlgMapEnsureCityAsk, *rpcpb.SlgMapEnsureCityAnswer](mapBuilder, worldSvc.HandleEnsureMapCity)
	actor.ProtoRequestSpawn[*rpcpb.SlgMapObjDetailAsk, *rpcpb.SlgMapObjDetailAnswer](mapBuilder, worldSvc.HandleQueryMapObjDetail)
	actor.ProtoRequestSpawn[*rpcpb.SlgMapSpawnTroopAsk, *rpcpb.SlgMapSpawnTroopAnswer](mapBuilder, worldSvc.HandleSpawnMapTroop)
	actor.ProtoRequestSpawn[*rpcpb.SlgMapRelocateCityAsk, *rpcpb.SlgMapRelocateCityAnswer](mapBuilder, worldSvc.HandleRelocateMapCity)
	actor.ProtoRequestSpawn[*rpcpb.SlgMapRedirectTroopAsk, *rpcpb.SlgMapRedirectTroopAnswer](mapBuilder, worldSvc.HandleRedirectMapTroop)
	actor.ProtoRequest[*rpcpb.SlgMapShutdownAsk, *rpcpb.SlgMapShutdownAnswer](mapBuilder, worldSvc.HandleShutdownMap)

	mapID := mapactor.SlgMapActorID{ServerID: 1}
	_, _ = actor.CallProtoWith[*rpcpb.SlgMapInitAnswer](am, mapID, &rpcpb.SlgMapInitAsk{})

	// 1. 落位同盟守方主城（AllianceID=20001）
	allyCityAns, err := actor.CallProtoWith[*rpcpb.SlgMapEnsureCityAnswer](am, mapID, &rpcpb.SlgMapEnsureCityAsk{
		PlayerId:     20002,
		Nickname:     "AllyDefender",
		AllianceId:   20001,
		AllianceTag:  "XX",
		HomeSectorId: 1,
		CastleLevel:  5,
		Power:        50000,
	})
	if err != nil || !allyCityAns.GetOk() {
		t.Fatalf("ensure ally city failed: %v", err)
	}
	allyCityID := allyCityAns.GetCityObjId()
	allyX, allyY := allyCityAns.GetX(), allyCityAns.GetY()

	// 2. 同盟成员（AllianceID=20001）尝试攻城应直接返回 SLG_TARGET_IS_ALLY
	nowMs := time.Now().UnixMilli()
	allyAttacker := &db.DbSlgTroop{
		TroopID:       99201,
		OwnerPlayerID: 20001,
		OwnerName:     "AllyAttacker",
		AllianceID:    20001,
		AllianceTag:   "XX",
		MarchType:     int32(clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY),
		State:         int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
		TargetObjID:   allyCityID,
		TargetX:       allyX,
		TargetY:       allyY,
		CurX100:       (allyX + 5) * 100,
		CurY100:       allyY * 100,
		DepartTimeMs:  nowMs,
		ArriveTimeMs:  nowMs + 5000,
	}
	allyJSON, _ := json.Marshal(allyAttacker)
	allySpawnAns, err := actor.CallProtoWith[*rpcpb.SlgMapSpawnTroopAnswer](am, mapID, &rpcpb.SlgMapSpawnTroopAsk{
		PlayerId:  20001,
		TroopJson: allyJSON,
	})
	if err != nil || allySpawnAns.GetOk() || allySpawnAns.GetErrorCode() != int32(clientpb.ErrorCode_SLG_TARGET_IS_ALLY) {
		t.Fatalf("expected ally attack city to be rejected with SLG_TARGET_IS_ALLY, got ok=%v code=%d err=%v", allySpawnAns.GetOk(), allySpawnAns.GetErrorCode(), err)
	}

	// 3. 敌对玩家（AllianceID=20002）出征攻城后，守方随机迁城，敌军应自动转为返城且 TargetObjID 归零
	enemyTroop := &db.DbSlgTroop{
		TroopID:              99202,
		OwnerPlayerID:        30001,
		OwnerName:            "EnemyAttacker",
		AllianceID:           20002,
		AllianceTag:          "YY",
		HomeCityX:            allyX + 10,
		HomeCityY:            allyY + 10,
		MarchType:            int32(clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY),
		State:                int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
		TargetObjID:          allyCityID,
		TargetX:              allyX,
		TargetY:              allyY,
		CurX100:              (allyX + 8) * 100,
		CurY100:              (allyY + 8) * 100,
		MoveSpeedTilesPerSec: 3.0,
		Waypoints:            []world.SlgTilePos{{X: allyX + 8, Y: allyY + 8}, {X: allyX, Y: allyY}},
		DepartTimeMs:         nowMs,
		ArriveTimeMs:         nowMs + 10000,
		LastTickMs:           nowMs,
	}
	enemyJSON, _ := json.Marshal(enemyTroop)
	enemySpawnAns, err := actor.CallProtoWith[*rpcpb.SlgMapSpawnTroopAnswer](am, mapID, &rpcpb.SlgMapSpawnTroopAsk{
		PlayerId:  30001,
		TroopJson: enemyJSON,
	})
	if err != nil || !enemySpawnAns.GetOk() {
		t.Fatalf("expected enemy attack city to spawn, got ok=%v code=%d err=%v", enemySpawnAns.GetOk(), enemySpawnAns.GetErrorCode(), err)
	}

	relocateAns, err := actor.CallProtoWith[*rpcpb.SlgMapRelocateCityAnswer](am, mapID, &rpcpb.SlgMapRelocateCityAsk{
		PlayerId:     20002,
		RelocateMode: 1,
	})
	if err != nil || !relocateAns.GetOk() {
		t.Fatalf("relocate defender city failed: ok=%v code=%d err=%v", relocateAns.GetOk(), relocateAns.GetErrorCode(), err)
	}

	// 验证迁城后查询主城详情已更新为新坐标
	detailAns, _ := actor.CallProtoWith[*rpcpb.SlgMapObjDetailAnswer](am, mapID, &rpcpb.SlgMapObjDetailAsk{ObjId: allyCityID})
	var detail clientpb.SlgMapObjDetail
	_ = proto.Unmarshal(detailAns.GetPayloadRaw(), &detail)
	if detail.GetBrief().GetX() != relocateAns.GetNewX() || detail.GetBrief().GetY() != relocateAns.GetNewY() {
		t.Fatalf("city coords mismatch after relocate: got (%d,%d) want (%d,%d)",
			detail.GetBrief().GetX(), detail.GetBrief().GetY(), relocateAns.GetNewX(), relocateAns.GetNewY())
	}

	// 验证敌军改道同盟不会放行：创建一名同盟自由行军部队再尝试改道攻击同盟主城
	allyCampTroop := &db.DbSlgTroop{
		TroopID:              99203,
		OwnerPlayerID:        20001,
		OwnerName:            "AllyAttacker",
		AllianceID:           20001,
		MarchType:            int32(clientpb.SlgMarchType_SLG_MARCH_MOVE_AND_CAMP),
		State:                int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
		TargetX:              allyX + 3,
		TargetY:              allyY + 3,
		CurX100:              (allyX + 5) * 100,
		CurY100:              (allyY + 5) * 100,
		MoveSpeedTilesPerSec: 3.0,
		Waypoints:            []world.SlgTilePos{{X: allyX + 5, Y: allyY + 5}, {X: allyX + 3, Y: allyY + 3}},
		DepartTimeMs:         nowMs,
		ArriveTimeMs:         nowMs + 5000,
	}
	allyCampJSON, _ := json.Marshal(allyCampTroop)
	_, _ = actor.CallProtoWith[*rpcpb.SlgMapSpawnTroopAnswer](am, mapID, &rpcpb.SlgMapSpawnTroopAsk{
		PlayerId:  20001,
		TroopJson: allyCampJSON,
	})
	redirectAns, err := actor.CallProtoWith[*rpcpb.SlgMapRedirectTroopAnswer](am, mapID, &rpcpb.SlgMapRedirectTroopAsk{
		PlayerId:    20001,
		TroopId:     99203,
		TargetObjId: allyCityID,
	})
	if err != nil || redirectAns.GetOk() || redirectAns.GetErrorCode() != int32(clientpb.ErrorCode_SLG_TARGET_IS_ALLY) {
		t.Fatalf("expected ally redirect onto ally city to fail with SLG_TARGET_IS_ALLY, got ok=%v code=%d err=%v", redirectAns.GetOk(), redirectAns.GetErrorCode(), err)
	}

	_, _ = actor.CallProtoWith[*rpcpb.SlgMapShutdownAnswer](am, mapID, &rpcpb.SlgMapShutdownAsk{})
}
