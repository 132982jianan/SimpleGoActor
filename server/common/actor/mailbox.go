package actor

import (
	"runtime"
	"sync/atomic"
)

/*
基于 Dmitry Vyukov MPSC 无锁链表实现的无界邮箱 多生产者并发 Push 无锁且永不阻塞，单消费者串行 Pop 搭配 1 缓冲 notifyCh 唤醒。
*/
type UnboundedMailbox[T any] struct {
	head       atomic.Pointer[unboundedMailboxNode[T]] //无锁 MPSC 队列或跳表的头哨兵节点指针
	tail       *unboundedMailboxNode[T]                //无锁 MPSC 队列尾节点原子指针
	stub       unboundedMailboxNode[T]                 //无锁 MPSC 队列尾节点占位哨兵
	notifyCh   chan struct{}                           //1 缓冲通道用于非阻塞唤醒休眠中的 Actor 消费协程
	closed     atomic.Bool                             //标记邮箱、连接或 Actor 是否已关闭
	activePush atomic.Int64                            //并发写入计数（供 Drain 安全等待）
	pending    atomic.Int64                            //当前邮箱中尚未出队的积压消息数
}

/*
功能: NewUnboundedMailbox 创建一个新的无锁无界邮箱
*/
func NewUnboundedMailbox[T any]() *UnboundedMailbox[T] {
	unboundedMailbox := &UnboundedMailbox[T]{
		notifyCh: make(chan struct{}, 1),
	}
	unboundedMailbox.head.Store(&unboundedMailbox.stub)
	unboundedMailbox.tail = &unboundedMailbox.stub
	return unboundedMailbox
}

/*
功能: Push 无锁入队，若邮箱已关闭则返回 false
*/
func (unboundedMailbox *UnboundedMailbox[T]) Push(value T) bool {
	if unboundedMailbox.closed.Load() {
		return false
	}
	unboundedMailbox.activePush.Add(1)
	if unboundedMailbox.closed.Load() {
		unboundedMailbox.activePush.Add(-1)
		return false
	}

	newNode := &unboundedMailboxNode[T]{value: value}
	prevNode := unboundedMailbox.head.Swap(newNode)
	prevNode.next.Store(newNode)
	unboundedMailbox.pending.Add(1)

	unboundedMailbox.signal()
	unboundedMailbox.activePush.Add(-1)
	return true
}

/*
功能: Len 返回当前邮箱中尚未出队的消息积压估算数量
*/
func (unboundedMailbox *UnboundedMailbox[T]) Len() int64 {
	depth := unboundedMailbox.pending.Load()
	if depth < 0 {
		return 0
	}
	return depth
}

/*
功能: Pop 由单消费者调用，取出队首元素；若当前为空返回 (zero, false)
*/
func (unboundedMailbox *UnboundedMailbox[T]) Pop() (T, bool) {
	var zero T
	tailNode := unboundedMailbox.tail
	nextNode := tailNode.next.Load()

	if tailNode == &unboundedMailbox.stub {
		if nextNode == nil {
			if unboundedMailbox.head.Load() == tailNode {
				return zero, false
			}
			// 生产者已完成 Swap 但尚未完成 prevNode.next.Store，极短让出等待链接建立
			for nextNode == nil {
				runtime.Gosched()
				nextNode = tailNode.next.Load()
			}
		}
		unboundedMailbox.tail = nextNode
		tailNode = nextNode
		nextNode = tailNode.next.Load()
	}

	if nextNode != nil {
		unboundedMailbox.tail = nextNode
		value := tailNode.value
		tailNode.value = zero
		unboundedMailbox.pending.Add(-1)
		return value, true
	}

	headNode := unboundedMailbox.head.Load()
	if tailNode != headNode {
		for nextNode == nil {
			runtime.Gosched()
			nextNode = tailNode.next.Load()
		}
		unboundedMailbox.tail = nextNode
		value := tailNode.value
		tailNode.value = zero
		unboundedMailbox.pending.Add(-1)
		return value, true
	}

	// 将 stub 重新推入队尾，释放当前最后一个数据节点
	unboundedMailbox.stub.next.Store(nil)
	prevNode := unboundedMailbox.head.Swap(&unboundedMailbox.stub)
	prevNode.next.Store(&unboundedMailbox.stub)

	nextNode = tailNode.next.Load()
	for nextNode == nil {
		runtime.Gosched()
		nextNode = tailNode.next.Load()
	}
	unboundedMailbox.tail = nextNode
	value := tailNode.value
	tailNode.value = zero
	unboundedMailbox.pending.Add(-1)
	return value, true
}

/*
功能: Notify 返回唤醒信号通道，供单消费者 select 等待
*/
func (unboundedMailbox *UnboundedMailbox[T]) Notify() <-chan struct{} {
	return unboundedMailbox.notifyCh
}

/*
功能: Close 标记邮箱关闭，拒绝后续新的 Push
*/
func (unboundedMailbox *UnboundedMailbox[T]) Close() {
	if unboundedMailbox.closed.CompareAndSwap(false, true) {
		unboundedMailbox.signal()
	}
}

/*
功能: Drain 等待所有进行中的 Push 完成后，排空邮箱中所有剩余元素
*/
func (unboundedMailbox *UnboundedMailbox[T]) Drain() []T {
	unboundedMailbox.Close()
	for unboundedMailbox.activePush.Load() > 0 {
		runtime.Gosched()
	}
	var remainingItems []T
	for {
		item, ok := unboundedMailbox.Pop()
		if !ok {
			break
		}
		remainingItems = append(remainingItems, item)
	}
	return remainingItems
}

/*
功能: signal 以非阻塞方式向 1 缓冲唤醒通道发送信号唤醒 Actor 消费循环
*/
func (unboundedMailbox *UnboundedMailbox[T]) signal() {
	select {
	case unboundedMailbox.notifyCh <- struct{}{}:
	default:
	}
}
