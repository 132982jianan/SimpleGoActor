package skiplist

import (
	"math/rand/v2"
	"sort"
	"testing"
)

func TestSkipListOrderingAndRanks(t *testing.T) {
	sl := New[int64]()

	sl.Upsert(101, 5000, 100)
	sl.Upsert(102, 8000, 200)
	sl.Upsert(103, 5000, 50)  // 同分比 101 先达成，应排在 101 前面
	sl.Upsert(104, 5000, 100) // 同分同时刻，Key 更大，应排在 101 后面
	sl.Upsert(105, 12000, 300)

	top := sl.TopN(10)
	wantOrder := []int64{105, 102, 103, 101, 104}
	if len(top) != len(wantOrder) {
		t.Fatalf("len mismatch: want %d got %d", len(wantOrder), len(top))
	}
	for idx, wantID := range wantOrder {
		if top[idx].Key != wantID {
			t.Fatalf("pos %d: want %d got %d", idx, wantID, top[idx].Key)
		}
		rank, entry, ok := sl.GetRank(wantID)
		if !ok || rank != idx+1 || entry.Key != wantID {
			t.Fatalf("GetRank(%d): want rank %d, got rank=%d ok=%v", wantID, idx+1, rank, ok)
		}
	}

	// 更新 104 分数登顶
	sl.Upsert(104, 20000, 400)
	rank, _, ok := sl.GetRank(104)
	if !ok || rank != 1 {
		t.Fatalf("expected 104 rank 1 after upsert, got %d (ok=%v)", rank, ok)
	}

	// 删除 102 并验证剩余排名
	if !sl.Delete(102) {
		t.Fatalf("expected Delete(102) == true")
	}
	if sl.Delete(102) {
		t.Fatalf("expected second Delete(102) == false")
	}
	if _, _, exists := sl.GetRank(102); exists {
		t.Fatalf("expected 102 removed")
	}
	if sl.Len() != 4 {
		t.Fatalf("expected len 4, got %d", sl.Len())
	}
}

func TestSkipListRandomFuzzAgainstSort(t *testing.T) {
	sl := New[int64]()
	truth := make(map[int64]Entry[int64])
	rng := rand.New(rand.NewPCG(42, 99))

	for step := 0; step < 2000; step++ {
		key := int64(rng.IntN(200) + 1)
		if rng.IntN(5) == 0 {
			sl.Delete(key)
			delete(truth, key)
		} else {
			score := int64(rng.IntN(500))
			ts := int64(step)
			sl.Upsert(key, score, ts)
			truth[key] = Entry[int64]{Key: key, Score: score, UpdatedAt: ts}
		}
	}

	expected := make([]Entry[int64], 0, len(truth))
	for _, entry := range truth {
		expected = append(expected, entry)
	}
	sort.Slice(expected, func(i, j int) bool {
		return less(expected[i], expected[j])
	})

	actual := sl.All()
	if len(actual) != len(expected) {
		t.Fatalf("len mismatch: want %d got %d", len(expected), len(actual))
	}
	for i := range expected {
		if actual[i] != expected[i] {
			t.Fatalf("index %d mismatch: want %+v got %+v", i, expected[i], actual[i])
		}
		rank, _, ok := sl.GetRank(expected[i].Key)
		if !ok || rank != i+1 {
			t.Fatalf("GetRank(%d) mismatch: want %d got %d (ok=%v)", expected[i].Key, i+1, rank, ok)
		}
	}
}
