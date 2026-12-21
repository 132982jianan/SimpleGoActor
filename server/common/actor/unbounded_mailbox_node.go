package actor

import "sync/atomic"

/*
无锁 MPSC 无界队列单向链表节点
*/
type unboundedMailboxNode[T any] struct {
	next  atomic.Pointer[unboundedMailboxNode[T]] //链表下一节点原子指针
	value T                                       //节点承载的实际数据值
}
