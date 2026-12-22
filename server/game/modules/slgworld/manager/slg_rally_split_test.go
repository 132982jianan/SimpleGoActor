package manager

import (
	"testing"

	"simplegoactor/server/common/db/world"
)

// TestSplitUnitsByContributorsZeroLoss 验证集结战毕按兵种占比分兵严格守恒（零舍入吞兵、零翻倍）
func TestSplitUnitsByContributorsZeroLoss(t *testing.T) {
	contributors := []world.SlgRallyContributor{
		{PlayerID: 1, InitialUnits: map[int32]int32{11: 1000, 12: 333}},
		{PlayerID: 2, InitialUnits: map[int32]int32{11: 1000, 12: 333}},
		{PlayerID: 3, InitialUnits: map[int32]int32{11: 1000, 12: 334}},
	}
	totalSurvived := map[int32]int32{11: 2000, 12: 700}

	shares := splitUnitsByContributors(totalSurvived, contributors)
	if len(shares) != 3 {
		t.Fatalf("expected 3 shares, got %d", len(shares))
	}

	var sum11, sum12 int32
	for _, share := range shares {
		sum11 += share[11]
		sum12 += share[12]
	}
	if sum11 != 2000 || sum12 != 700 {
		t.Fatalf("unit conservation violated: sum11=%d sum12=%d shares=%+v", sum11, sum12, shares)
	}
	if shares[0][11] < 666 || shares[1][11] < 666 || shares[2][11] < 666 {
		t.Fatalf("unexpected uneven split for unit 11: %+v", shares)
	}
}
