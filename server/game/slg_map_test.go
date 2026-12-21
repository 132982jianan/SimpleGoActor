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
	worldsub "simplegoactor/server/common/db/subdoc/world"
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
		Waypoints: []worldsub.SlgTilePos{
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
