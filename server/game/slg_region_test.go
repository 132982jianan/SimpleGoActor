package game_test

import (
	"encoding/json"
	"testing"
	"time"

	"simplegoactor/server/common"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	worldsub "simplegoactor/server/common/db/subdoc/world"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game"
	"simplegoactor/server/game/modules/slgregion"
	regionactor "simplegoactor/server/game/modules/slgregion/actor"
	worldmodel "simplegoactor/server/game/modules/slgworld/model"
)

// TestSlgRegionCrossBoundaryHandover 验证在真实完整 Game DI 容器下，2Hz 行军穿格与跨 Region 异步无锁 Handover 交接（零锁、不丢部队、不重复）
func TestSlgRegionCrossBoundaryHandover(t *testing.T) {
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
		t.Fatalf("register common failed: %v", err)
	}
	game.Init(c)
	holder := &struct {
		am        *actor.ActorManager         `inject:""`
		regionSvc *slgregion.SlgRegionService `inject:""`
	}{}
	c.Provide(holder)
	if err := c.ValidateWiring(); err != nil {
		t.Fatalf("game wiring failed: %v", err)
	}

	am := holder.am
	regionSvc := holder.regionSvc

	// 注册 RegionActor 处理器（真实节点在 container.Start 时统一执行 RegisterActorHandlers）
	rb := actor.ServeWith[regionactor.SlgRegionActorID, *regionactor.SlgRegionActorState](am)
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionInitAsk, *rpcpb.SlgRegionInitAnswer](rb, regionSvc.HandleInitRegion)
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionSpawnTroopAsk, *rpcpb.SlgRegionSpawnTroopAnswer](rb, regionSvc.HandleSpawnRegionTroop)
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionTroopHandoverAsk, *rpcpb.SlgRegionTroopHandoverAnswer](rb, regionSvc.HandleHandoverRegionTroop)
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionLineSyncAsk, *rpcpb.SlgRegionLineSyncAnswer](rb, regionSvc.HandleSyncRegionMarchLine)
	actor.ProtoRequestSpawn[*rpcpb.SlgRegionCountPlayerTroopsAsk, *rpcpb.SlgRegionCountPlayerTroopsAnswer](rb, regionSvc.HandleCountRegionPlayerTroops)
	actor.ProtoRequest[*rpcpb.SlgRegionTickAsk, *rpcpb.SlgRegionTickAnswer](rb, regionSvc.HandleTickRegionTroops)

	// 初始化相邻两个 Region：(0, 0) [x:0..99] 与 (1, 0) [x:100..199]
	for _, coord := range [][2]int32{{0, 0}, {1, 0}} {
		ans, err := actor.CallProtoWith[*rpcpb.SlgRegionInitAnswer](am, regionactor.SlgRegionActorID{
			ServerID: 1, RX: coord[0], RY: coord[1],
		}, &rpcpb.SlgRegionInitAsk{Rx: coord[0], Ry: coord[1]})
		if err != nil || !ans.GetOk() {
			t.Fatalf("init region (%d,%d) failed: %v", coord[0], coord[1], err)
		}
	}

	nowMs := time.Now().UnixMilli()
	tr := &db.DbSlgTroop{
		TroopID:              99001,
		OwnerPlayerID:        10001,
		OwnerName:            "交接先锋",
		HomeSectorID:         1,
		RegionX:              0,
		RegionY:              0,
		MarchType:            int32(clientpb.SlgMarchType_SLG_MARCH_MOVE_AND_CAMP),
		State:                int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
		PrimaryUnitClass:     2,
		Units:                map[int32]int32{21: 500},
		InitialUnits:         map[int32]int32{21: 500},
		CurX100:              9850,
		CurY100:              5000,
		TargetX:              104,
		TargetY:              50,
		MoveSpeedTilesPerSec: 4.0,
		Waypoints: []worldsub.SlgTilePos{
			{X: 99, Y: 50},
			{X: 104, Y: 50},
		},
		DepartTimeMs: nowMs,
		ArriveTimeMs: nowMs + 2000,
		LastTickMs:   nowMs,
	}

	troopJSON, _ := json.Marshal(tr)
	ans, err := actor.CallProtoWith[*rpcpb.SlgRegionSpawnTroopAnswer](
		am,
		regionactor.SlgRegionActorID{ServerID: 1, RX: 0, RY: 0},
		&rpcpb.SlgRegionSpawnTroopAsk{TroopJson: troopJSON},
	)
	if err != nil || !ans.GetOk() {
		t.Fatalf("spawn troop in Region(0,0) failed: %v", err)
	}

	// 推进 +1000ms，触发 Region(0,0) -> Region(1,0) 异步无锁 Handover
	_, _ = actor.CallProtoWith[*rpcpb.SlgRegionTickAnswer](am, regionactor.SlgRegionActorID{ServerID: 1, RX: 0, RY: 0}, &rpcpb.SlgRegionTickAsk{
		NowMs: nowMs + 1000,
	})
	time.Sleep(80 * time.Millisecond)

	ans0, err0 := actor.CallProtoWith[*rpcpb.SlgRegionCountPlayerTroopsAnswer](
		am,
		regionactor.SlgRegionActorID{ServerID: 1, RX: 0, RY: 0},
		&rpcpb.SlgRegionCountPlayerTroopsAsk{PlayerId: 10001},
	)
	if err0 != nil || ans0 == nil || !ans0.GetOk() {
		t.Fatalf("count troops in (0,0) failed: %v", err0)
	}
	ans1, err1 := actor.CallProtoWith[*rpcpb.SlgRegionCountPlayerTroopsAnswer](
		am,
		regionactor.SlgRegionActorID{ServerID: 1, RX: 1, RY: 0},
		&rpcpb.SlgRegionCountPlayerTroopsAsk{PlayerId: 10001},
	)
	if err1 != nil || ans1 == nil || !ans1.GetOk() {
		t.Fatalf("count troops in (1,0) failed: %v", err1)
	}
	if ans0.GetCount() != 0 || ans1.GetCount() != 1 {
		t.Fatalf("cross-region handover mismatch: Region(0,0)=%d (want 0), Region(1,0)=%d (want 1)", ans0.GetCount(), ans1.GetCount())
	}
	if rx, ry := worldmodel.SharedTerrainMap().RegionOf(102, 50); rx != 1 || ry != 0 {
		t.Fatalf("unexpected region mapping: (%d,%d)", rx, ry)
	}
}
