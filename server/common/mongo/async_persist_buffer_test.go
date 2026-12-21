package mongo

import (
	"errors"
	"testing"
	"time"
)

/*
异步持久化单元测试专用文档结构体
*/
type testPersistDoc struct {
	ID    int64  //主键
	Value string //测试载荷值
}

/*
功能: TestAsyncPersistBufferOpFoldingAndPagination 验证 LF 风格写合并（I+D 零写抵消、I+U->I、U+D->D、D+I->U）、分页 BulkWrite 与失败自动回填不覆盖新值
*/
func TestAsyncPersistBufferOpFoldingAndPagination(t *testing.T) {
	buffer := NewAsyncPersistBuffer[int64, testPersistDoc](
		"test_docs",
		nil,
		time.Hour,
		0,
		2,
	)

	var deletePages [][]int64
	var upsertPages [][]BulkUpsertItem[int64, testPersistDoc]
	buffer.SetCustomWriters(
		func(deleteIDs []int64) error {
			copied := append([]int64(nil), deleteIDs...)
			deletePages = append(deletePages, copied)
			return nil
		},
		func(items []BulkUpsertItem[int64, testPersistDoc]) error {
			copied := append([]BulkUpsertItem[int64, testPersistDoc](nil), items...)
			upsertPages = append(upsertPages, copied)
			return nil
		},
	)

	// 1. 验证短命实体 I -> U -> D 直接抵消为零 DB 操作
	buffer.Insert(1, &testPersistDoc{ID: 1, Value: "short-v1"})
	buffer.Update(1, &testPersistDoc{ID: 1, Value: "short-v2"})
	buffer.Delete(1)

	// 2. 验证 I -> U -> U 合并为 1 条最新快照
	buffer.Insert(2, &testPersistDoc{ID: 2, Value: "v1"})
	buffer.Update(2, &testPersistDoc{ID: 2, Value: "v2"})
	buffer.Update(2, &testPersistDoc{ID: 2, Value: "v3"})

	// 3. 验证 U -> D 合并为 1 条删除
	buffer.Update(3, &testPersistDoc{ID: 3, Value: "old"})
	buffer.Delete(3)

	// 4. 验证 D -> I 合并为 1 条 Upsert（确保覆盖 DB）
	buffer.Delete(4)
	buffer.Insert(4, &testPersistDoc{ID: 4, Value: "reborn"})

	// 5. 追加第 3 个 Upsert 以验证 pageSize=2 分页（3 条拆为 2+1 两页）
	buffer.Update(5, &testPersistDoc{ID: 5, Value: "extra"})

	if got := buffer.PendingCount(); got != 4 {
		t.Fatalf("expected 4 pending entries after I+D cancellation, got %d", got)
	}

	if err := buffer.FlushNow(); err != nil {
		t.Fatalf("FlushNow failed: %v", err)
	}

	// 验证删除仅包含 ID=3（ID=1 已被零 IO 抵消）
	if len(deletePages) != 1 || len(deletePages[0]) != 1 || deletePages[0][0] != 3 {
		t.Fatalf("expected single delete for ID=3, got %v", deletePages)
	}

	// 验证 Upsert 按 pageSize=2 分页为 2 页，总计 3 条最新值
	if len(upsertPages) != 2 {
		t.Fatalf("expected 2 upsert pages for 3 items with pageSize=2, got %d", len(upsertPages))
	}
	gotUpserts := make(map[int64]string)
	for _, page := range upsertPages {
		for _, item := range page {
			gotUpserts[item.ID] = item.Data.Value
		}
	}
	if gotUpserts[2] != "v3" || gotUpserts[4] != "reborn" || gotUpserts[5] != "extra" || len(gotUpserts) != 3 {
		t.Fatalf("unexpected upserts: %v", gotUpserts)
	}

	// 6. 验证落盘失败时自动回填，且不覆盖期间业务写入的新值
	failOnce := true
	buffer.SetCustomWriters(
		func(deleteIDs []int64) error { return nil },
		func(items []BulkUpsertItem[int64, testPersistDoc]) error {
			if failOnce {
				failOnce = false
				// 模拟写盘期间业务侧更新了 ID=10 的最新值
				buffer.Update(10, &testPersistDoc{ID: 10, Value: "newer-during-failure"})
				return errors.New("transient mongodb error")
			}
			upsertPages = append(upsertPages, items)
			return nil
		},
	)
	upsertPages = nil
	buffer.Update(10, &testPersistDoc{ID: 10, Value: "stale-failed"})
	buffer.Update(11, &testPersistDoc{ID: 11, Value: "requeued-ok"})

	if err := buffer.FlushNow(); err == nil {
		t.Fatalf("expected transient error on first flush")
	}
	if got := buffer.PendingCount(); got != 2 {
		t.Fatalf("expected 2 entries in pending after partial requeue, got %d", got)
	}

	if err := buffer.Stop(); err != nil {
		t.Fatalf("Stop drain failed: %v", err)
	}
	retryGot := make(map[int64]string)
	for _, page := range upsertPages {
		for _, item := range page {
			retryGot[item.ID] = item.Data.Value
		}
	}
	if retryGot[10] != "newer-during-failure" || retryGot[11] != "requeued-ok" {
		t.Fatalf("expected newer value preserved and failed value requeued, got %v", retryGot)
	}
}
