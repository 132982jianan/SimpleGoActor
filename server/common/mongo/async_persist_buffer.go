package mongo

import (
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"
)

const (
	defaultPersistBaseInterval = 25 * time.Second //默认基准异步落盘周期（仿 LF_20250513 defaultSec=25）
	defaultPersistJitterWindow = 5 * time.Second  //默认随机错峰抖动上限（仿 LF_20250513 scopeSec=5，避免多表同秒打爆 DB）
	defaultPersistPageSize     = 100              //默认单次 BulkWrite 分页批量大小（仿 LF_20250513 pageCount=100）
)

/*
参考 LF_20250513 AnsyncPersistanceService 设计的泛型纯内存异步写回缓冲区（Write-Behind + 主键写合并 + I/D 零写抵消 + 分页 BulkWrite + 失败自动回填）
*/
type AsyncPersistBuffer[ID comparable, Data any] struct {
	name             string                                       //缓冲区集合标识名（用于日志与排障）
	collectionGetter func() *DbCollection[ID, Data]               //延迟获取目标 MongoDB 集合句柄的函数
	deletePageFunc   func(deleteIDs []ID) error                   //自定义分页删除回调（为空时默认调用集合 BulkWriteDeletes，便于单测注入）
	upsertPageFunc   func(items []BulkUpsertItem[ID, Data]) error //自定义分页写回回调（为空时默认调用集合 BulkWriteUpserts，便于单测注入）
	baseInterval     time.Duration                                //定时落盘基准间隔
	jitterWindow     time.Duration                                //随机错峰抖动窗口上限
	pageSize         int                                          //单次 BulkWrite 分页大小

	pendingMu sync.Mutex                         //保护 pending 脏表与启停状态的微秒级互斥锁
	pending   map[ID]*WriteBehindEntry[ID, Data] //按主键合并的待落盘内存缓冲区
	flushMu   sync.Mutex                         //串行化后台定时落盘与停服排空，保证同一批次写删因果有序
	started   bool                               //后台定时落盘协程是否已启动
	stopped   bool                               //是否已进入停服关闭态
	wakeCh    chan struct{}                      //1 缓冲非阻塞即时唤醒通道（关键变更可提前落盘而不阻塞 Actor）
	stopCh    chan struct{}                      //通知后台落盘协程退出的信号通道
	doneCh    chan struct{}                      //后台落盘协程完全退出后的同步通道
}

/*
功能: NewAsyncPersistBuffer 创建指定集合的 LF 风格纯内存异步写回缓冲区
*/
func NewAsyncPersistBuffer[ID comparable, Data any](
	name string,
	collectionGetter func() *DbCollection[ID, Data],
	baseInterval time.Duration,
	jitterWindow time.Duration,
	pageSize int,
) *AsyncPersistBuffer[ID, Data] {
	if baseInterval <= 0 {
		baseInterval = defaultPersistBaseInterval
	}
	if jitterWindow < 0 {
		jitterWindow = defaultPersistJitterWindow
	}
	if pageSize <= 0 {
		pageSize = defaultPersistPageSize
	}
	return &AsyncPersistBuffer[ID, Data]{
		name:             name,
		collectionGetter: collectionGetter,
		baseInterval:     baseInterval,
		jitterWindow:     jitterWindow,
		pageSize:         pageSize,
		pending:          make(map[ID]*WriteBehindEntry[ID, Data]),
		wakeCh:           make(chan struct{}, 1),
	}
}

/*
功能: SetCustomWriters 注入自定义分页写删函数（主要用于单元测试验证状态机合并与失败回填逻辑）
*/
func (asyncPersistBuffer *AsyncPersistBuffer[ID, Data]) SetCustomWriters(
	deletePageFunc func(deleteIDs []ID) error,
	upsertPageFunc func(items []BulkUpsertItem[ID, Data]) error,
) {
	asyncPersistBuffer.flushMu.Lock()
	asyncPersistBuffer.deletePageFunc = deletePageFunc
	asyncPersistBuffer.upsertPageFunc = upsertPageFunc
	asyncPersistBuffer.flushMu.Unlock()
}

/*
功能: Start 幂等启动后台随机错峰定时落盘协程（仿 LF 25s + rand(0..5s) 打散各集合落盘尖刺）
*/
func (asyncPersistBuffer *AsyncPersistBuffer[ID, Data]) Start() {
	asyncPersistBuffer.pendingMu.Lock()
	if asyncPersistBuffer.started || asyncPersistBuffer.stopped {
		asyncPersistBuffer.pendingMu.Unlock()
		return
	}
	asyncPersistBuffer.started = true
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	asyncPersistBuffer.stopCh = stopCh
	asyncPersistBuffer.doneCh = doneCh
	asyncPersistBuffer.pendingMu.Unlock()

	// 计算本集合随机错峰后的固定落盘间隔
	fixedInterval := asyncPersistBuffer.baseInterval
	if asyncPersistBuffer.jitterWindow > 0 {
		fixedInterval += time.Duration(rand.Int64N(int64(asyncPersistBuffer.jitterWindow) + 1))
	}
	go asyncPersistBuffer.runLoop(fixedInterval, stopCh, doneCh)
}

/*
功能: runLoop 在后台协程中监听错峰定时器、即时唤醒信号与优雅停服信号
*/
func (asyncPersistBuffer *AsyncPersistBuffer[ID, Data]) runLoop(
	interval time.Duration,
	stopCh <-chan struct{},
	doneCh chan<- struct{},
) {
	defer close(doneCh)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			_ = asyncPersistBuffer.FlushNow()
		case <-asyncPersistBuffer.wakeCh:
			_ = asyncPersistBuffer.FlushNow()
		}
	}
}

/*
功能: Insert 登记新建文档快照（I）；若同周期曾先删后建则退化为 Update 以覆盖数据库旧记录
*/
func (asyncPersistBuffer *AsyncPersistBuffer[ID, Data]) Insert(id ID, snapshot *Data) {
	if snapshot == nil {
		return
	}
	asyncPersistBuffer.pendingMu.Lock()
	existing := asyncPersistBuffer.pending[id]
	if existing == nil {
		asyncPersistBuffer.pending[id] = &WriteBehindEntry[ID, Data]{
			ID:             id,
			Op:             WriteBehindOpInsert,
			CreatedInCycle: true,
			Data:           snapshot,
		}
	} else if existing.Op == WriteBehindOpDelete {
		existing.Op = WriteBehindOpUpdate
		existing.CreatedInCycle = false
		existing.Data = snapshot
	} else {
		existing.Data = snapshot
	}
	asyncPersistBuffer.pendingMu.Unlock()
}

/*
功能: Update 登记文档最新更新快照（I+U 仍保持 I，U+U 合并为单次 U，D+U 覆写为 U）
*/
func (asyncPersistBuffer *AsyncPersistBuffer[ID, Data]) Update(id ID, snapshot *Data) {
	if snapshot == nil {
		return
	}
	asyncPersistBuffer.pendingMu.Lock()
	existing := asyncPersistBuffer.pending[id]
	if existing == nil {
		asyncPersistBuffer.pending[id] = &WriteBehindEntry[ID, Data]{
			ID:             id,
			Op:             WriteBehindOpUpdate,
			CreatedInCycle: false,
			Data:           snapshot,
		}
	} else if existing.CreatedInCycle {
		existing.Op = WriteBehindOpInsert
		existing.Data = snapshot
	} else {
		existing.Op = WriteBehindOpUpdate
		existing.Data = snapshot
	}
	asyncPersistBuffer.pendingMu.Unlock()
}

/*
功能: Delete 登记文档删除操作；若文档在本周期新建且尚未落库（I+D 或 I+U+D），直接内存抵消为零 DB IO
*/
func (asyncPersistBuffer *AsyncPersistBuffer[ID, Data]) Delete(id ID) {
	asyncPersistBuffer.pendingMu.Lock()
	existing := asyncPersistBuffer.pending[id]
	if existing != nil && existing.CreatedInCycle {
		delete(asyncPersistBuffer.pending, id)
		asyncPersistBuffer.pendingMu.Unlock()
		return
	}
	asyncPersistBuffer.pending[id] = &WriteBehindEntry[ID, Data]{
		ID:             id,
		Op:             WriteBehindOpDelete,
		CreatedInCycle: false,
		Data:           nil,
	}
	asyncPersistBuffer.pendingMu.Unlock()
}

/*
功能: TriggerFlushAsync 非阻塞唤醒后台落盘协程提前执行一次批量刷盘（供主城迁城/打飞等关键变更使用）
*/
func (asyncPersistBuffer *AsyncPersistBuffer[ID, Data]) TriggerFlushAsync() {
	select {
	case asyncPersistBuffer.wakeCh <- struct{}{}:
	default:
	}
}

/*
功能: PendingCount 返回当前内存中尚未排空的待落盘主键数量
*/
func (asyncPersistBuffer *AsyncPersistBuffer[ID, Data]) PendingCount() int {
	asyncPersistBuffer.pendingMu.Lock()
	count := len(asyncPersistBuffer.pending)
	asyncPersistBuffer.pendingMu.Unlock()
	return count
}

/*
功能: FlushNow 原子交换当前待落盘脏表，并按分页顺序先删后写执行 MongoDB BulkWrite（失败分页自动回填重试）
*/
func (asyncPersistBuffer *AsyncPersistBuffer[ID, Data]) FlushNow() error {
	asyncPersistBuffer.flushMu.Lock()
	defer asyncPersistBuffer.flushMu.Unlock()

	// 1. 微秒级加锁 O(1) 交换 pending 脏表并立即释放，彻底消除写盘期间对业务 Actor 的阻塞
	asyncPersistBuffer.pendingMu.Lock()
	if len(asyncPersistBuffer.pending) == 0 {
		asyncPersistBuffer.pendingMu.Unlock()
		return nil
	}
	drained := asyncPersistBuffer.pending
	asyncPersistBuffer.pending = make(map[ID]*WriteBehindEntry[ID, Data])
	asyncPersistBuffer.pendingMu.Unlock()

	// 2. 将合并后的条目拆分为删除列表与写回列表
	deleteEntries := make([]*WriteBehindEntry[ID, Data], 0)
	upsertEntries := make([]*WriteBehindEntry[ID, Data], 0, len(drained))
	for _, entry := range drained {
		if entry.Op == WriteBehindOpDelete {
			deleteEntries = append(deleteEntries, entry)
		} else if entry.Data != nil {
			upsertEntries = append(upsertEntries, entry)
		}
	}

	// 3. 解析分页执行器（无 MongoDB 且无自定义 writer 时直接静默返回，兼容纯内存单测）
	deleteFn, upsertFn := asyncPersistBuffer.resolvePageWriters()
	if deleteFn == nil && upsertFn == nil {
		return nil
	}

	// 4. 先按 pageSize 分页批量执行删除（确保同玩家换 ID 建城等场景绝不撞唯一部分索引）
	var firstErr error
	for start := 0; start < len(deleteEntries); start += asyncPersistBuffer.pageSize {
		end := start + asyncPersistBuffer.pageSize
		if end > len(deleteEntries) {
			end = len(deleteEntries)
		}
		pageEntries := deleteEntries[start:end]
		pageIDs := make([]ID, len(pageEntries))
		for idx, entry := range pageEntries {
			pageIDs[idx] = entry.ID
		}
		if err := deleteFn(pageIDs); err != nil {
			slog.Warn("async persist bulk delete page failed, requeuing",
				"buffer", asyncPersistBuffer.name,
				"count", len(pageIDs),
				"error", err,
			)
			asyncPersistBuffer.requeueFailedEntries(pageEntries)
			if firstErr == nil {
				firstErr = err
			}
		}
	}

	// 5. 再按 pageSize 分页批量执行 Upsert 写回（单页失败仅回填该页，不覆盖期间产生的新变更）
	for start := 0; start < len(upsertEntries); start += asyncPersistBuffer.pageSize {
		end := start + asyncPersistBuffer.pageSize
		if end > len(upsertEntries) {
			end = len(upsertEntries)
		}
		pageEntries := upsertEntries[start:end]
		pageItems := make([]BulkUpsertItem[ID, Data], len(pageEntries))
		for idx, entry := range pageEntries {
			pageItems[idx] = BulkUpsertItem[ID, Data]{
				ID:   entry.ID,
				Data: entry.Data,
			}
		}
		if err := upsertFn(pageItems); err != nil {
			slog.Warn("async persist bulk upsert page failed, requeuing",
				"buffer", asyncPersistBuffer.name,
				"count", len(pageItems),
				"error", err,
			)
			asyncPersistBuffer.requeueFailedEntries(pageEntries)
			if firstErr == nil {
				firstErr = err
			}
		}
	}

	return firstErr
}

/*
功能: resolvePageWriters 获取当前生效的分页删除与分页写回执行函数
*/
func (asyncPersistBuffer *AsyncPersistBuffer[ID, Data]) resolvePageWriters() (
	func(deleteIDs []ID) error,
	func(items []BulkUpsertItem[ID, Data]) error,
) {
	if asyncPersistBuffer.deletePageFunc != nil || asyncPersistBuffer.upsertPageFunc != nil {
		return asyncPersistBuffer.deletePageFunc, asyncPersistBuffer.upsertPageFunc
	}
	if asyncPersistBuffer.collectionGetter == nil {
		return nil, nil
	}
	collection := asyncPersistBuffer.collectionGetter()
	if collection == nil {
		return nil, nil
	}
	return collection.BulkWriteDeletes, collection.BulkWriteUpserts
}

/*
功能: requeueFailedEntries 将落盘失败的条目安全回填至 pending（仅当业务侧尚未写入更新状态时回填，防止旧快照覆盖新数据）
*/
func (asyncPersistBuffer *AsyncPersistBuffer[ID, Data]) requeueFailedEntries(failed []*WriteBehindEntry[ID, Data]) {
	if len(failed) == 0 {
		return
	}
	asyncPersistBuffer.pendingMu.Lock()
	for _, entry := range failed {
		if _, hasNewer := asyncPersistBuffer.pending[entry.ID]; !hasNewer {
			asyncPersistBuffer.pending[entry.ID] = entry
		}
	}
	asyncPersistBuffer.pendingMu.Unlock()
}

/*
功能: Stop 停止后台定时协程并同步执行最终全量落盘排空（供优雅停服使用）
*/
func (asyncPersistBuffer *AsyncPersistBuffer[ID, Data]) Stop() error {
	asyncPersistBuffer.pendingMu.Lock()
	asyncPersistBuffer.stopped = true
	stopCh := asyncPersistBuffer.stopCh
	doneCh := asyncPersistBuffer.doneCh
	asyncPersistBuffer.stopCh = nil
	asyncPersistBuffer.doneCh = nil
	asyncPersistBuffer.started = false
	asyncPersistBuffer.pendingMu.Unlock()

	if stopCh != nil {
		close(stopCh)
		<-doneCh
	}
	return asyncPersistBuffer.FlushNow()
}
