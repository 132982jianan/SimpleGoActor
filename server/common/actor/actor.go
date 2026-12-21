package actor

import (
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"sync/atomic"

	"google.golang.org/protobuf/proto"
)

var (
	// ErrActorNotFound 目标 Actor 不存在或已关闭
	ErrActorNotFound = errors.New("actor not found or closed")
	// ErrActorAlreadyExists 目标 Actor 已存在（ProtoSpawn 冲突）
	ErrActorAlreadyExists = errors.New("actor already exists")
	// ErrActorGroupShuttingDown ActorGroup 正在停服，拒绝创建新实例
	ErrActorGroupShuttingDown = errors.New("actor group is shutting down")
	// ErrHandlerNotRegistered 未注册对应的 Actor 消息处理器
	ErrHandlerNotRegistered = errors.New("actor message handler not registered")
	// ErrInvalidInitialState 初始状态类型不匹配
	ErrInvalidInitialState = errors.New("invalid actor initial state type")
	// ErrActorTimeout Actor 同步调用或停服等待超时
	ErrActorTimeout = errors.New("actor operation timed out")
)

/*
ActorID 的运行时接口约束（用于 CallProto / PostProto 参数传递）
*/
type ActorKey interface {
	String() string
}

/*
定义 Actor 实例的唯一标识类型约束（可作为 map key 且实现 String()）
*/
type ActorID interface {
	comparable
	ActorKey
}

/*
Actor 同步 CallProto 调用的返回载荷与错误封装
*/
type callResult struct {
	answer proto.Message //同步调用成功返回的 Protobuf 响应消息
	err    error         //异步或同步执行产生的错误对象
}

/*
投递至 Actor 无界邮箱的异步或同步消息信封
*/
type messageEnvelope struct {
	ask      proto.Message                                                               //消息信封承载的请求 Protobuf 载荷
	spawning bool                                                                        //标记 Actor 是否正在并发初始化创建中
	invoke   func(actorAny any, ask proto.Message, spawning bool) (proto.Message, error) //封装具体业务消息处理函数的统一闭包
	replyCh  chan callResult                                                             //同步 CallProto 等待结果回传的单缓冲通道
}

/*
组合式 Go Actor 运行时容器 每个 Actor 拥有唯一 mainLoop goroutine 串行消费无锁邮箱，保证 State 读写天然无锁安全。
*/
type Actor[ID ActorID, State any] struct {
	ID         ID                                  //实体或 Actor 唯一标识
	State      State                               //实体、部队、集结或 Actor 当前状态
	mailbox    *UnboundedMailbox[*messageEnvelope] //Actor 专属无锁 MPSC 无界消息邮箱指针
	closeCh    chan struct{}                       //通知 Actor 主循环退出的关闭信号通道
	doneCh     chan struct{}                       //后台任务或协程退出完成信号通道
	closed     atomic.Bool                         //标记邮箱、连接或 Actor 是否已关闭
	hooksMu    sync.Mutex                          //保护动态回调钩子列表读写的互斥锁
	closeHooks []func()                            //Actor 关闭前需要回调执行的清理钩子列表
	onExit     func()                              //Actor 退出后通知 ActorGroup 清理实例表的回调函数
}

/*
功能: newActor 分配并初始化新的 Actor 实例及其无界邮箱
*/
func newActor[ID ActorID, State any](actorID ID, state State, onExit func()) *Actor[ID, State] {
	return &Actor[ID, State]{
		ID:      actorID,
		State:   state,
		mailbox: NewUnboundedMailbox[*messageEnvelope](),
		closeCh: make(chan struct{}),
		doneCh:  make(chan struct{}),
		onExit:  onExit,
	}
}

/*
功能: OnClose 注册 Actor 退出前执行的清理钩子（按注册顺序串行执行）
*/
func (actor *Actor[ID, State]) OnClose(hook func()) {
	if hook == nil {
		return
	}
	actor.hooksMu.Lock()
	actor.closeHooks = append(actor.closeHooks, hook)
	actor.hooksMu.Unlock()
}

/*
功能: Close 标记 Actor 关闭并通知主循环退出（幂等安全）
*/
func (actor *Actor[ID, State]) Close() {
	if actor.closed.CompareAndSwap(false, true) {
		actor.mailbox.Close()
		close(actor.closeCh)
	}
}

/*
功能: IsClosed 返回 Actor 是否已标记关闭
*/
func (actor *Actor[ID, State]) IsClosed() bool {
	return actor.closed.Load()
}

/*
功能: Done 返回 Actor 完全完成清理与注销后关闭的信号通道
*/
func (actor *Actor[ID, State]) Done() <-chan struct{} {
	return actor.doneCh
}

/*
功能: enqueue 无锁将消息信封尾插至 Actor 的 MPSC 无界链表队列
*/
func (actor *Actor[ID, State]) enqueue(envelope *messageEnvelope) bool {
	if actor.closed.Load() {
		return false
	}
	return actor.mailbox.Push(envelope)
}

/*
功能: mainLoop Actor 专属单 goroutine 串行消费邮箱消息并驱动退出的主循环
*/
func (actor *Actor[ID, State]) mainLoop() {
	defer actor.cleanup()

	for {
		if actor.closed.Load() {
			return
		}
		envelope, ok := actor.mailbox.Pop()
		if ok {
			actor.processEnvelope(envelope)
			continue
		}

		select {
		case <-actor.closeCh:
			return
		case <-actor.mailbox.Notify():
		}
	}
}

/*
功能: processEnvelope 串行消费单条邮箱消息信封并处理结果回传
*/
func (actor *Actor[ID, State]) processEnvelope(envelope *messageEnvelope) {
	var (
		answer proto.Message
		err    error
	)

	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				stackTrace := string(debug.Stack())
				slog.Error("actor handler panic recovered",
					"actorId", actor.ID.String(),
					"askType", fmt.Sprintf("%T", envelope.ask),
					"panic", recovered,
					"stack", stackTrace,
				)
				err = fmt.Errorf("actor panic: %v", recovered)
			}
		}()

		answer, err = envelope.invoke(actor, envelope.ask, envelope.spawning)
	}()

	// 若首次 Spawn 失败且业务未手动关闭，自动关闭避免留下半初始化僵尸实例
	if envelope.spawning && err != nil && !actor.IsClosed() {
		actor.Close()
	}

	if envelope.replyCh != nil {
		envelope.replyCh <- callResult{answer: answer, err: err}
	} else if err != nil {
		slog.Warn("actor post handler returned error",
			"actorId", actor.ID.String(),
			"askType", fmt.Sprintf("%T", envelope.ask),
			"error", err,
		)
	}
}

/*
功能: cleanup 清理已失效或已过期的内部缓存、连接与资源引用
*/
func (actor *Actor[ID, State]) cleanup() {
	// 1. 排空邮箱残留消息并向等待中的 CallProto 返回 ErrActorNotFound
	remainingEnvelopes := actor.mailbox.Drain()
	for _, envelope := range remainingEnvelopes {
		if envelope != nil && envelope.replyCh != nil {
			envelope.replyCh <- callResult{err: ErrActorNotFound}
		}
	}

	// 2. 依次执行所有 OnClose 钩子
	actor.hooksMu.Lock()
	hooks := make([]func(), len(actor.closeHooks))
	copy(hooks, actor.closeHooks)
	actor.hooksMu.Unlock()

	for _, hook := range hooks {
		func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					slog.Error("actor OnClose hook panic recovered",
						"actorId", actor.ID.String(),
						"panic", recovered,
						"stack", string(debug.Stack()),
					)
				}
			}()
			hook()
		}()
	}

	// 3. 从 ActorGroup 移除自身
	if actor.onExit != nil {
		actor.onExit()
	}

	// 4. 关闭 doneCh 唤醒所有 Join / 关闭竞态重建等待者
	close(actor.doneCh)
}
