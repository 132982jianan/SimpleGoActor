package actor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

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
)

const defaultCloseHookTimeout = 15 * time.Second

// ActorKey ActorID 的运行时接口约束（用于 CallProto / PostProto 参数传递）
type ActorKey interface {
	String() string
}

// ActorID 定义 Actor 实例的唯一标识类型约束（可作为 map key 且实现 String()）
type ActorID interface {
	comparable
	ActorKey
}

type callResult struct {
	answer proto.Message
	err    error
}

type messageEnvelope struct {
	ctx      context.Context
	ask      proto.Message
	spawning bool
	invoke   func(ctx context.Context, actorAny any, ask proto.Message, spawning bool) (proto.Message, error)
	replyCh  chan callResult
}

// Actor 组合式 Go Actor 运行时容器
// 每个 Actor 拥有唯一 mainLoop goroutine 串行消费无锁邮箱，保证 State 读写天然无锁安全。
type Actor[ID ActorID, State any] struct {
	ID         ID
	State      State
	currentCtx context.Context
	mailbox    *UnboundedMailbox[*messageEnvelope]
	closeCh    chan struct{}
	doneCh     chan struct{}
	closed     atomic.Bool
	hooksMu    sync.Mutex
	closeHooks []func(context.Context)
	onExit     func()
}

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

// Context 返回当前正在处理消息的上下文（仅限 Actor 邮箱主循环内调用）
func (actorInstance *Actor[ID, State]) Context() context.Context {
	if actorInstance.currentCtx != nil {
		return actorInstance.currentCtx
	}
	return context.Background()
}

// OnClose 注册 Actor 退出前执行的清理钩子（按注册顺序串行执行，使用独立超时 context）
func (actorInstance *Actor[ID, State]) OnClose(hook func(context.Context)) {
	if hook == nil {
		return
	}
	actorInstance.hooksMu.Lock()
	actorInstance.closeHooks = append(actorInstance.closeHooks, hook)
	actorInstance.hooksMu.Unlock()
}

// Close 标记 Actor 关闭并通知主循环退出（幂等安全）
func (actorInstance *Actor[ID, State]) Close() {
	if actorInstance.closed.CompareAndSwap(false, true) {
		actorInstance.mailbox.Close()
		close(actorInstance.closeCh)
	}
}

// IsClosed 返回 Actor 是否已标记关闭
func (actorInstance *Actor[ID, State]) IsClosed() bool {
	return actorInstance.closed.Load()
}

// Done 返回 Actor 完全完成清理与注销后关闭的信号通道
func (actorInstance *Actor[ID, State]) Done() <-chan struct{} {
	return actorInstance.doneCh
}

func (actorInstance *Actor[ID, State]) enqueue(envelope *messageEnvelope) bool {
	if actorInstance.closed.Load() {
		return false
	}
	return actorInstance.mailbox.Push(envelope)
}

func (actorInstance *Actor[ID, State]) mainLoop() {
	defer actorInstance.cleanup()

	for {
		if actorInstance.closed.Load() {
			return
		}
		envelope, ok := actorInstance.mailbox.Pop()
		if ok {
			actorInstance.processEnvelope(envelope)
			continue
		}

		select {
		case <-actorInstance.closeCh:
			return
		case <-actorInstance.mailbox.Notify():
		}
	}
}

func (actorInstance *Actor[ID, State]) processEnvelope(envelope *messageEnvelope) {
	var (
		answer proto.Message
		err    error
	)

	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				stackTrace := string(debug.Stack())
				slog.Error("actor handler panic recovered",
					"actorId", actorInstance.ID.String(),
					"askType", fmt.Sprintf("%T", envelope.ask),
					"panic", recovered,
					"stack", stackTrace,
				)
				err = fmt.Errorf("actor panic: %v", recovered)
			}
		}()

		messageCtx := envelope.ctx
		if messageCtx == nil {
			messageCtx = context.Background()
		}
		actorInstance.currentCtx = messageCtx
		defer func() {
			actorInstance.currentCtx = nil
		}()
		answer, err = envelope.invoke(messageCtx, actorInstance, envelope.ask, envelope.spawning)
	}()

	// 若首次 Spawn 失败且业务未手动关闭，自动关闭避免留下半初始化僵尸实例
	if envelope.spawning && err != nil && !actorInstance.IsClosed() {
		actorInstance.Close()
	}

	if envelope.replyCh != nil {
		envelope.replyCh <- callResult{answer: answer, err: err}
	} else if err != nil {
		slog.Warn("actor post handler returned error",
			"actorId", actorInstance.ID.String(),
			"askType", fmt.Sprintf("%T", envelope.ask),
			"error", err,
		)
	}
}

func (actorInstance *Actor[ID, State]) cleanup() {
	// 1. 排空邮箱残留消息并向等待中的 CallProto 返回 ErrActorNotFound
	remainingEnvelopes := actorInstance.mailbox.Drain()
	for _, envelope := range remainingEnvelopes {
		if envelope != nil && envelope.replyCh != nil {
			envelope.replyCh <- callResult{err: ErrActorNotFound}
		}
	}

	// 2. 依次执行所有 OnClose 钩子（使用独立超时 context，避免外部取消导致刷盘失败）
	actorInstance.hooksMu.Lock()
	hooks := make([]func(context.Context), len(actorInstance.closeHooks))
	copy(hooks, actorInstance.closeHooks)
	actorInstance.hooksMu.Unlock()

	for _, hook := range hooks {
		func() {
			hookCtx, cancel := context.WithTimeout(context.Background(), defaultCloseHookTimeout)
			defer cancel()
			defer func() {
				if recovered := recover(); recovered != nil {
					slog.Error("actor OnClose hook panic recovered",
						"actorId", actorInstance.ID.String(),
						"panic", recovered,
						"stack", string(debug.Stack()),
					)
				}
			}()
			hook(hookCtx)
		}()
	}

	// 3. 从 ActorGroup 移除自身
	if actorInstance.onExit != nil {
		actorInstance.onExit()
	}

	// 4. 关闭 doneCh 唤醒所有 Join / 关闭竞态重建等待者
	close(actorInstance.doneCh)
}
