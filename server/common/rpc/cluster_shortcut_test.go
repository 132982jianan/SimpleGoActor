package rpc

import (
	"testing"

	"simplegoactor/server/common/etcd"
)

func TestPickAllianceNodeIDFromListConsistentLB(t *testing.T) {
	// 模拟 4 个独立联盟服节点（乱序输入验证确定性排序与一致性分片）
	nodes := []etcd.NodeInfo{
		{Kind: etcd.NodeKindAlliance, NodeID: 4},
		{Kind: etcd.NodeKindAlliance, NodeID: 2},
		{Kind: etcd.NodeKindAlliance, NodeID: 1},
		{Kind: etcd.NodeKindAlliance, NodeID: 3},
	}

	expected := map[int32]int32{
		1: 1, // S1 -> alliance-1
		2: 2, // S2 -> alliance-2
		3: 3, // S3 -> alliance-3
		4: 4, // S4 -> alliance-4
		5: 1, // S5 -> alliance-1
	}

	for sectorID, wantNodeID := range expected {
		got, err := pickAllianceNodeIDFromList(nodes, sectorID)
		if err != nil {
			t.Fatalf("sector %d unexpected err: %v", sectorID, err)
		}
		if got != wantNodeID {
			t.Fatalf("sector %d: want alliance node %d, got %d", sectorID, wantNodeID, got)
		}
	}
}
