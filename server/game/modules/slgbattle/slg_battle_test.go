package slgbattle_test

import (
	"encoding/json"
	"sync"
	"testing"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	worldsub "simplegoactor/server/common/db/subdoc/world"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	battleactor "simplegoactor/server/game/modules/slgbattle/actor"
	"simplegoactor/server/game/modules/slgbattle/manager"
	battlemodel "simplegoactor/server/game/modules/slgbattle/model"
	worldmodel "simplegoactor/server/game/modules/slgworld/model"
)

type mockBattleCallback struct {
	mu       sync.Mutex
	frames   []*clientpb.SlgBattleFramePush
	finished *manager.BattleFinishResult
}

func (m *mockBattleCallback) PostBroadcastBattleFrame(_, _ int32, frame *clientpb.SlgBattleFramePush) {
	m.mu.Lock()
	m.frames = append(m.frames, frame)
	m.mu.Unlock()
}

func (m *mockBattleCallback) PostBattleFinished(_, _ int32, result manager.BattleFinishResult) {
	m.mu.Lock()
	copied := result
	m.finished = &copied
	m.mu.Unlock()
}

func TestSlgBattleRangedKitingSkillsBuffsAndMultiTroopFlanking(t *testing.T) {
	cfgSvc := config.NewConfigService("")
	if err := cfgSvc.Load(); err != nil {
		t.Fatalf("load config failed: %v", err)
	}

	am := actor.NewActorManager()
	cb := &mockBattleCallback{}
	mgr := &manager.SlgBattleManager{}
	mgr.SetRegionCallback(cb)

	builder := actor.ServeWith[battleactor.SlgBattleActorID, *battleactor.SlgBattleActorState](am)
	actor.ProtoRequestSpawn[*rpcpb.SlgBattleCreateAsk, *rpcpb.SlgBattleCreateAnswer](builder, mgr.HandleCreateBattleInstance)
	actor.ProtoRequestSpawn[*rpcpb.SlgBattleReinforceAsk, *rpcpb.SlgBattleReinforceAnswer](builder, mgr.HandleReinforceBattleUnit)
	actor.ProtoRequestSpawn[*rpcpb.SlgBattleHalfTickAsk, *rpcpb.SlgBattleHalfTickAnswer](builder, mgr.HandleTickBattleHalfStep)

	// 1. 测试远程法师(射程 5.0 格)超距风筝静止近战步兵(射程 1.5 格)：近战不得隔空反伤！
	battleID := int64(700001)
	mage := &battlemodel.BattleParticipant{
		UnitEntityID:    500001,
		Side:            1,
		OwnerPlayerID:   10001,
		Name:            "伊格尼斯法师团",
		LeadHeroID:      1002,
		HeroIDs:         []int32{1002}, // 满怒天火流星 AoE + 灼烧 DOT
		UnitClass:       4,
		AttackRangeX100: 500,
		MoveSpeedTiles:  2.0,
		X100:            10000,
		Y100:            10000,
		InitialUnits:    map[int32]int32{41: 1200},
		CurrentTroops:   1200,
		MaxTroops:       1200,
		Attr:            worldsub.SlgBattleAttrSnapshot{Atk: 220, Def: 120, HP: 150, RageGainBps: 4000},
	}
	staticMelee := &battlemodel.BattleParticipant{
		UnitEntityID:    600001,
		IsStaticObj:     true, // 固定不移动的近战守军（测试超距风筝无反击）
		Side:            2,
		OwnerPlayerID:   0,
		Name:            "铁壁步兵守军",
		LeadHeroID:      1001,
		HeroIDs:         []int32{1001}, // 开战钢铁誓言护盾减伤 Buff
		UnitClass:       1,
		AttackRangeX100: 150,
		X100:            10400, // 距离 4.0 格（在法师 5.0 射程内，超出步兵 1.5 射程！）
		Y100:            10000,
		InitialUnits:    map[int32]int32{11: 900},
		CurrentTroops:   900,
		MaxTroops:       900,
		Attr:            worldsub.SlgBattleAttrSnapshot{Atk: 180, Def: 150, HP: 180},
		RewardExp:       400,
	}

	createPayload, _ := json.Marshal(manager.BattleCreatePayload{
		BattleID:     battleID,
		ServerID:     1,
		OriginRX:     1,
		OriginRY:     1,
		BattleKind:   "pve",
		TargetObjID:  600001,
		CenterX:      102,
		CenterY:      100,
		Participants: []*battlemodel.BattleParticipant{mage, staticMelee},
	})
	if _, err := actor.CallProtoWith[*rpcpb.SlgBattleCreateAnswer](am, battleactor.SlgBattleActorID{BattleID: battleID}, &rpcpb.SlgBattleCreateAsk{
		PayloadJson: createPayload,
	}); err != nil {
		t.Fatalf("create battle failed: %v", err)
	}

	// 推进 2 拍（4 次 2Hz 半拍）验证：远程输出造成伤害，但近战不能隔空反伤法师（法师满血 1200）
	for step := 0; step < 4; step++ {
		_, _ = actor.CallProtoWith[*rpcpb.SlgBattleHalfTickAnswer](am, battleactor.SlgBattleActorID{BattleID: battleID}, &rpcpb.SlgBattleHalfTickAsk{})
	}
	cb.mu.Lock()
	if len(cb.frames) < 2 {
		cb.mu.Unlock()
		t.Fatalf("expected >= 2 battle frames, got %d", len(cb.frames))
	}
	lastFrame := cb.frames[len(cb.frames)-1]
	cb.mu.Unlock()
	for _, u := range lastFrame.GetUnits() {
		if u.GetUnitEntityId() == 500001 && u.GetCurrentTroops() != 1200 {
			t.Fatalf("ranged mage should take 0 counter-damage from out-of-range melee, got troops=%d", u.GetCurrentTroops())
		}
		if u.GetUnitEntityId() == 600001 && u.GetCurrentTroops() >= 900 {
			t.Fatalf("expected melee defender took damage from ranged mage, got troops=%d", u.GetCurrentTroops())
		}
	}

	// 2. 动态增援第 2 支友军部队（精灵神射希尔薇 1004：扇形 AoE + 沉默控制）触发多队围殴夹击！
	archerRaw, _ := json.Marshal(&battlemodel.BattleParticipant{
		UnitEntityID:    500002,
		Side:            1,
		OwnerPlayerID:   10002,
		Name:            "希尔薇箭雨团",
		LeadHeroID:      1004,
		HeroIDs:         []int32{1004},
		UnitClass:       3,
		AttackRangeX100: 450,
		X100:            10050,
		Y100:            10050,
		InitialUnits:    map[int32]int32{31: 1000},
		CurrentTroops:   1000,
		MaxTroops:       1000,
		Attr:            worldsub.SlgBattleAttrSnapshot{Atk: 210, Def: 110, HP: 140},
	})
	_, _ = actor.CallProtoWith[*rpcpb.SlgBattleReinforceAnswer](am, battleactor.SlgBattleActorID{BattleID: battleID}, &rpcpb.SlgBattleReinforceAsk{
		ParticipantJson: archerRaw,
	})

	// 持续推进直至战局决出胜负
	for step := 0; step < 80; step++ {
		cb.mu.Lock()
		done := cb.finished != nil
		cb.mu.Unlock()
		if done {
			break
		}
		_, _ = actor.CallProtoWith[*rpcpb.SlgBattleHalfTickAnswer](am, battleactor.SlgBattleActorID{BattleID: battleID}, &rpcpb.SlgBattleHalfTickAsk{})
	}

	cb.mu.Lock()
	res := cb.finished
	cb.mu.Unlock()
	if res == nil || res.WinnerSide != 1 {
		t.Fatalf("expected side 1 victory, got %+v", res)
	}
	var report worldmodel.SlgBattleReport
	if err := json.Unmarshal([]byte(res.ReportJSON), &report); err != nil {
		t.Fatalf("unmarshal battle report json failed: %v", err)
	}
	if report.WinnerSide != 1 || len(report.Units) != 3 {
		t.Fatalf("unexpected battle report: winner=%d units=%d", report.WinnerSide, len(report.Units))
	}
}
