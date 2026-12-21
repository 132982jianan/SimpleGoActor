package rpc

import "simplegoactor/server/common/actor"

/*
异步保序 RPC 的单分片串行消费队列通道
*/
type postLane struct {
	mailbox *actor.UnboundedMailbox[postTask] //无锁 MPSC 无界消息邮箱指针
	doneCh  chan struct{}                     //后台消费协程退出完成信号通道
}
