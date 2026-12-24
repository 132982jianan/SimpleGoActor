package rpc

import "testing"

/*
功能: TestAllianceRouterFixedSlots 验证对齐 LF 的固定 2^n 槽位路由（不随健康节点数动态漂移）
*/
func TestAllianceRouterFixedSlots(t *testing.T) {
	allianceRouter := NewAllianceRouter(4)

	expected := map[int32]int32{
		1: 1, // S1 -> slot 0 -> alliance-1
		2: 2, // S2 -> slot 1 -> alliance-2
		3: 3, // S3 -> slot 2 -> alliance-3
		4: 4, // S4 -> slot 3 -> alliance-4
		5: 1, // S5 -> slot 0 -> alliance-1
		6: 2, // S6 -> slot 1 -> alliance-2
	}

	for sectorID, wantNodeID := range expected {
		gotNodeID, err := allianceRouter.ResolveNodeID(sectorID)
		if err != nil {
			t.Fatalf("sector %d unexpected err: %v", sectorID, err)
		}
		if gotNodeID != wantNodeID {
			t.Fatalf("sector %d: want alliance node %d, got %d", sectorID, wantNodeID, gotNodeID)
		}
	}
}

/*
功能: TestAllianceRouterReplaceSpecFailover 验证 LF replace_server 单槽位热备切换与恢复（其他槽位零漂移）
*/
func TestAllianceRouterReplaceSpecFailover(t *testing.T) {
	allianceRouter := NewAllianceRouter(4)

	// 1. 模拟 alliance-2（slot 1）故障，运维将其定向切至 99 号热备节点，并把 slot 3 切至 alliance-1
	changed, err := allianceRouter.ApplyReplaceSpec("1;99|3;1")
	if err != nil || !changed {
		t.Fatalf("apply replace spec failed: changed=%v err=%v", changed, err)
	}
	// 相同规范表达式重复应用必须幂等返回 changed=false（避免周期刷屏与冗余写锁）
	if repeatChanged, repeatErr := allianceRouter.ApplyReplaceSpec("3;1|1;99"); repeatErr != nil || repeatChanged {
		t.Fatalf("duplicate replace spec should be no-op: changed=%v err=%v", repeatChanged, repeatErr)
	}

	expectedAfterReplace := map[int32]int32{
		1: 1,  // S1 -> slot 0 -> 不受影响，仍为 alliance-1
		2: 99, // S2 -> slot 1 -> 定向切至热备 alliance-99
		3: 3,  // S3 -> slot 2 -> 不受影响，仍为 alliance-3
		4: 1,  // S4 -> slot 3 -> 定向切至 alliance-1
		5: 1,  // S5 -> slot 0 -> 不受影响，仍为 alliance-1
		6: 99, // S6 -> slot 1 -> 定向切至热备 alliance-99
	}
	for sectorID, wantNodeID := range expectedAfterReplace {
		gotNodeID, err := allianceRouter.ResolveNodeID(sectorID)
		if err != nil {
			t.Fatalf("sector %d unexpected err: %v", sectorID, err)
		}
		if gotNodeID != wantNodeID {
			t.Fatalf("after replace sector %d: want %d, got %d", sectorID, wantNodeID, gotNodeID)
		}
	}

	// 2. 非法表达式应报错且保留原有覆写路由不破坏
	if _, err := allianceRouter.ApplyReplaceSpec("9;99"); err == nil {
		t.Fatalf("expected error for out-of-range slot, got nil")
	}
	if gotNodeID, _ := allianceRouter.ResolveNodeID(2); gotNodeID != 99 {
		t.Fatalf("invalid spec should preserve old mapping, got %d", gotNodeID)
	}

	// 3. 清空覆写表后自动恢复默认槽位映射
	if cleared, err := allianceRouter.ApplyReplaceSpec(""); err != nil || !cleared {
		t.Fatalf("clear replace spec failed: changed=%v err=%v", cleared, err)
	}
	if clearedAgain, err := allianceRouter.ApplyReplaceSpec(""); err != nil || clearedAgain {
		t.Fatalf("clearing empty spec again should return changed=false, got changed=%v err=%v", clearedAgain, err)
	}
	if gotNodeID, _ := allianceRouter.ResolveNodeID(2); gotNodeID != 2 {
		t.Fatalf("after clear sector 2: want 2, got %d", gotNodeID)
	}
	snapshot := allianceRouter.Snapshot()
	if snapshot.ShardCount != 4 || snapshot.ReplaceSpec != "" || snapshot.Slot2Node[1] != 2 {
		t.Fatalf("unexpected routing snapshot after clear: %+v", snapshot)
	}
}
