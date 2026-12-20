package actor

import (
	"runtime"
	"sync/atomic"
)

type mailboxNode[T any] struct {
	next  atomic.Pointer[mailboxNode[T]]
	value T
}

// UnboundedMailbox 基于 Dmitry Vyukov MPSC 无锁链表实现的无界邮箱
// 多生产者并发 Push 无锁且永不阻塞，单消费者串行 Pop 搭配 1 缓冲 notifyCh 唤醒。
type UnboundedMailbox[T any] struct {
	head       atomic.Pointer[mailboxNode[T]]
	tail       *mailboxNode[T]
	stub       mailboxNode[T]
	notifyCh   chan struct{}
	closed     atomic.Bool
	activePush atomic.Int64
}

// NewUnboundedMailbox 创建一个新的无锁无界邮箱
func NewUnboundedMailbox[T any]() *UnboundedMailbox[T] {
	mailbox := &UnboundedMailbox[T]{
		notifyCh: make(chan struct{}, 1),
	}
	mailbox.head.Store(&mailbox.stub)
	mailbox.tail = &mailbox.stub
	return mailbox
}

// Push 无锁入队，若邮箱已关闭则返回 false
func (mailbox *UnboundedMailbox[T]) Push(value T) bool {
	if mailbox.closed.Load() {
		return false
	}
	mailbox.activePush.Add(1)
	if mailbox.closed.Load() {
		mailbox.activePush.Add(-1)
		return false
	}

	newNode := &mailboxNode[T]{value: value}
	prevNode := mailbox.head.Swap(newNode)
	prevNode.next.Store(newNode)

	mailbox.signal()
	mailbox.activePush.Add(-1)
	return true
}

// Pop 由单消费者调用，取出队首元素；若当前为空返回 (zero, false)
func (mailbox *UnboundedMailbox[T]) Pop() (T, bool) {
	var zero T
	tailNode := mailbox.tail
	nextNode := tailNode.next.Load()

	if tailNode == &mailbox.stub {
		if nextNode == nil {
			if mailbox.head.Load() == tailNode {
				return zero, false
			}
			// 生产者已完成 Swap 但尚未完成 prevNode.next.Store，极短让出等待链接建立
			for nextNode == nil {
				runtime.Gosched()
				nextNode = tailNode.next.Load()
			}
		}
		mailbox.tail = nextNode
		tailNode = nextNode
		nextNode = tailNode.next.Load()
	}

	if nextNode != nil {
		mailbox.tail = nextNode
		value := tailNode.value
		tailNode.value = zero
		return value, true
	}

	headNode := mailbox.head.Load()
	if tailNode != headNode {
		for nextNode == nil {
			runtime.Gosched()
			nextNode = tailNode.next.Load()
		}
		mailbox.tail = nextNode
		value := tailNode.value
		tailNode.value = zero
		return value, true
	}

	// 将 stub 重新推入队尾，释放当前最后一个数据节点
	mailbox.stub.next.Store(nil)
	prevNode := mailbox.head.Swap(&mailbox.stub)
	prevNode.next.Store(&mailbox.stub)

	nextNode = tailNode.next.Load()
	for nextNode == nil {
		runtime.Gosched()
		nextNode = tailNode.next.Load()
	}
	mailbox.tail = nextNode
	value := tailNode.value
	tailNode.value = zero
	return value, true
}

// Notify 返回唤醒信号通道，供单消费者 select 等待
func (mailbox *UnboundedMailbox[T]) Notify() <-chan struct{} {
	return mailbox.notifyCh
}

// Close 标记邮箱关闭，拒绝后续新的 Push
func (mailbox *UnboundedMailbox[T]) Close() {
	if mailbox.closed.CompareAndSwap(false, true) {
		mailbox.signal()
	}
}

// Drain 等待所有进行中的 Push 完成后，排空邮箱中所有剩余元素
func (mailbox *UnboundedMailbox[T]) Drain() []T {
	mailbox.Close()
	for mailbox.activePush.Load() > 0 {
		runtime.Gosched()
	}
	var remainingItems []T
	for {
		item, ok := mailbox.Pop()
		if !ok {
			break
		}
		remainingItems = append(remainingItems, item)
	}
	return remainingItems
}

func (mailbox *UnboundedMailbox[T]) signal() {
	select {
	case mailbox.notifyCh <- struct{}{}:
	default:
	}
}
