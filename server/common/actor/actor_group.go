package actor

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/protobuf/proto"
)

const (
	defaultCallTimeout     = 10 * time.Second //单次同步 Actor.Call 默认超时时长
	defaultFinalizeTimeout = 15 * time.Second //优雅停服批量 Finalize 关闭 Actor 组默认超时时长
)

/*
单类 ActorID 对应的实例表与优雅关闭协调运行时
*/
type actorGroupRuntime interface {
	dispatchCall(actorIDAny any, askMessage proto.Message, descriptor *handlerDescriptor, initialState any) (proto.Message, error)
	dispatchPost(actorIDAny any, askMessage proto.Message, descriptor *handlerDescriptor, initialState any) error
	broadcastPost(askMessage proto.Message, descriptor *handlerDescriptor)
	finalize(shutdownAskMessage proto.Message, descriptor *handlerDescriptor) error
	activeCount() int
	hasActive(actorIDAny any) bool
	statsSnapshot(actorTypeName string) ActorGroupStats
}

/*
管理同一类型 ActorID 的所有存活实例 内置关闭窗口竞态处理：若同 ID 旧实例正在关闭中，新的可 Spawn 请求会等待旧实例彻底退出后再重建。
*/
type ActorGroup[ID ActorID, State any] struct {
	mu               sync.Mutex               //保护内部并发结构读写的互斥锁或读写锁
	actorID2ActorMap map[ID]*Actor[ID, State] //同组内 ActorID 到存活 Actor 实例的映射表
	acceptingSpawn   atomic.Bool              //ActorGroup 是否允许按需拉起新 Actor 实例
	stateFactory     func() State             //为新 Actor 实例构造初始状态的工厂函数
}

/*
功能: NewActorGroup 创建指定类型的 ActorGroup
*/
func NewActorGroup[ID ActorID, State any](stateFactory func() State) *ActorGroup[ID, State] {
	actorGroup := &ActorGroup[ID, State]{
		actorID2ActorMap: make(map[ID]*Actor[ID, State]),
		stateFactory:     stateFactory,
	}
	actorGroup.acceptingSpawn.Store(true)
	return actorGroup
}

/*
功能: activeCount 统计当前活跃实例或进行中的队列数量
*/
func (actorGroup *ActorGroup[ID, State]) activeCount() int {
	actorGroup.mu.Lock()
	defer actorGroup.mu.Unlock()
	return len(actorGroup.actorID2ActorMap)
}

/*
功能: hasActive 判断指定 ActorID 对应的实例当前是否存活且未关闭
*/
func (actorGroup *ActorGroup[ID, State]) hasActive(actorIDAny any) bool {
	actorID, ok := actorIDAny.(ID)
	if !ok {
		return false
	}
	actorGroup.mu.Lock()
	existingActor, exists := actorGroup.actorID2ActorMap[actorID]
	actorGroup.mu.Unlock()
	return exists && existingActor != nil && !existingActor.IsClosed()
}

/*
功能: statsSnapshot 汇总当前 ActorGroup 全部存活实例的邮箱积压与消息处理耗时快照
*/
func (actorGroup *ActorGroup[ID, State]) statsSnapshot(actorTypeName string) ActorGroupStats {
	actorGroup.mu.Lock()
	activeActors := make([]*Actor[ID, State], 0, len(actorGroup.actorID2ActorMap))
	for _, currentActor := range actorGroup.actorID2ActorMap {
		activeActors = append(activeActors, currentActor)
	}
	actorGroup.mu.Unlock()

	stats := ActorGroupStats{
		ActorType:   actorTypeName,
		ActiveCount: int32(len(activeActors)),
	}
	for _, currentActor := range activeActors {
		stats.MailboxDepth += currentActor.mailbox.Len()
		stats.ProcessedCount += currentActor.processedCount.Load()
		stats.TotalCostUs += currentActor.totalCostMicros.Load()
		if actorMax := currentActor.maxCostMicros.Load(); actorMax > stats.MaxCostUs {
			stats.MaxCostUs = actorMax
		}
	}
	return stats
}

/*
功能: removeInstance 从 ActorGroup 活跃实例映射表中移除已关闭的 Actor
*/
func (actorGroup *ActorGroup[ID, State]) removeInstance(actorID ID, targetActor *Actor[ID, State]) {
	actorGroup.mu.Lock()
	if currentActor, exists := actorGroup.actorID2ActorMap[actorID]; exists && currentActor == targetActor {
		delete(actorGroup.actorID2ActorMap, actorID)
	}
	actorGroup.mu.Unlock()
}

/*
功能: buildInitialState 为新创建的 Actor 实例构造初始内存状态对象
*/
func (actorGroup *ActorGroup[ID, State]) buildInitialState(initialState any) (State, error) {
	if initialState != nil {
		typedState, ok := initialState.(State)
		if !ok {
			var zeroState State
			return zeroState, fmt.Errorf("%w: got %T", ErrInvalidInitialState, initialState)
		}
		return typedState, nil
	}
	if actorGroup.stateFactory != nil {
		return actorGroup.stateFactory(), nil
	}
	var zeroState State
	return zeroState, nil
}

/*
功能: getOrSpawn 获取指定 ActorID 对应的存活 Actor，若不存在且允许创建则原子拉起
*/
func (actorGroup *ActorGroup[ID, State]) getOrSpawn(
	timeoutChannel <-chan time.Time,
	actorID ID,
	allowSpawn bool,
	allowRequest bool,
	initialState any,
) (*Actor[ID, State], bool, error) {
	for {
		actorGroup.mu.Lock()
		existingActor, exists := actorGroup.actorID2ActorMap[actorID]
		if exists {
			if !existingActor.IsClosed() {
				actorGroup.mu.Unlock()
				if !allowRequest {
					return nil, false, ErrActorAlreadyExists
				}
				return existingActor, false, nil
			}
			// 旧实例已标记关闭但尚未执行完 OnClose 移除
			actorGroup.mu.Unlock()
			if !allowSpawn {
				return nil, false, ErrActorNotFound
			}
			if timeoutChannel == nil {
				<-existingActor.Done()
			} else {
				select {
				case <-existingActor.Done():
				case <-timeoutChannel:
					return nil, false, ErrActorTimeout
				}
			}
			continue
		}

		if !allowSpawn {
			actorGroup.mu.Unlock()
			return nil, false, ErrActorNotFound
		}
		if !actorGroup.acceptingSpawn.Load() {
			actorGroup.mu.Unlock()
			return nil, false, ErrActorGroupShuttingDown
		}

		actorState, err := actorGroup.buildInitialState(initialState)
		if err != nil {
			actorGroup.mu.Unlock()
			return nil, false, err
		}

		var createdActor *Actor[ID, State]
		createdActor = newActor[ID, State](actorID, actorState, func() {
			actorGroup.removeInstance(actorID, createdActor)
		})
		actorGroup.actorID2ActorMap[actorID] = createdActor
		actorGroup.mu.Unlock()

		go createdActor.mainLoop()
		return createdActor, true, nil
	}
}

/*
功能: dispatchCall 在 Actor 邮箱内执行同步 CallProto 消息处理器并回传结果
*/
func (actorGroup *ActorGroup[ID, State]) dispatchCall(
	actorIDAny any,
	askMessage proto.Message,
	descriptor *handlerDescriptor,
	initialState any,
) (proto.Message, error) {
	actorID, ok := actorIDAny.(ID)
	if !ok {
		return nil, fmt.Errorf("actor id type mismatch: got %T", actorIDAny)
	}

	callTimer := time.NewTimer(defaultCallTimeout)
	defer callTimer.Stop()

	for {
		targetActor, spawning, err := actorGroup.getOrSpawn(callTimer.C, actorID, descriptor.allowSpawn, descriptor.allowRequest, initialState)
		if err != nil {
			return nil, err
		}

		replyChannel := make(chan callResult, 1)
		envelope := &messageEnvelope{
			ask:      askMessage,
			spawning: spawning,
			invoke:   descriptor.invoke,
			replyCh:  replyChannel,
		}

		if !targetActor.enqueue(envelope) {
			if descriptor.allowSpawn {
				select {
				case <-targetActor.Done():
					continue
				case <-callTimer.C:
					return nil, ErrActorTimeout
				}
			}
			return nil, ErrActorNotFound
		}

		select {
		case callResultValue := <-replyChannel:
			return callResultValue.answer, callResultValue.err
		case <-callTimer.C:
			return nil, ErrActorTimeout
		}
	}
}

/*
功能: dispatchPost 在 Actor 邮箱内执行异步 PostProto 消息处理器
*/
func (actorGroup *ActorGroup[ID, State]) dispatchPost(
	actorIDAny any,
	askMessage proto.Message,
	descriptor *handlerDescriptor,
	initialState any,
) error {
	actorID, ok := actorIDAny.(ID)
	if !ok {
		return fmt.Errorf("actor id type mismatch: got %T", actorIDAny)
	}

	// 若需要等待关闭窗口竞态，PostProto 依然允许在必要时等待旧实例退出后重建
	for {
		targetActor, spawning, err := actorGroup.getOrSpawn(nil, actorID, descriptor.allowSpawn, descriptor.allowRequest, initialState)
		if err != nil {
			return err
		}

		envelope := &messageEnvelope{
			ask:      askMessage,
			spawning: spawning,
			invoke:   descriptor.invoke,
		}
		if targetActor.enqueue(envelope) {
			return nil
		}
		if descriptor.allowSpawn {
			<-targetActor.Done()
			continue
		}
		return ErrActorNotFound
	}
}

/*
功能: broadcastPost 向集群内同类型全部健康节点并行异步投递 gRPC 通知
*/
func (actorGroup *ActorGroup[ID, State]) broadcastPost(askMessage proto.Message, descriptor *handlerDescriptor) {
	actorGroup.mu.Lock()
	targetActors := make([]*Actor[ID, State], 0, len(actorGroup.actorID2ActorMap))
	for _, targetActor := range actorGroup.actorID2ActorMap {
		if !targetActor.IsClosed() {
			targetActors = append(targetActors, targetActor)
		}
	}
	actorGroup.mu.Unlock()

	for _, targetActor := range targetActors {
		envelope := &messageEnvelope{
			ask:      askMessage,
			spawning: false,
			invoke:   descriptor.invoke,
		}
		targetActor.enqueue(envelope)
	}
}

/*
功能: finalize 向单类 ActorGroup 下全部存活 Actor 并行发送停服收尾消息并等待退出
*/
func (actorGroup *ActorGroup[ID, State]) finalize(
	shutdownAskMessage proto.Message,
	descriptor *handlerDescriptor,
) error {
	actorGroup.acceptingSpawn.Store(false)

	actorGroup.mu.Lock()
	targetActors := make([]*Actor[ID, State], 0, len(actorGroup.actorID2ActorMap))
	for _, targetActor := range actorGroup.actorID2ActorMap {
		targetActors = append(targetActors, targetActor)
	}
	actorGroup.mu.Unlock()

	for _, targetActor := range targetActors {
		if !targetActor.IsClosed() && descriptor != nil && shutdownAskMessage != nil {
			envelope := &messageEnvelope{
				ask:      shutdownAskMessage,
				spawning: false,
				invoke:   descriptor.invoke,
			}
			if !targetActor.enqueue(envelope) {
				targetActor.Close()
			}
		} else {
			targetActor.Close()
		}
	}

	finalizeTimer := time.NewTimer(defaultFinalizeTimeout)
	defer finalizeTimer.Stop()

	for _, targetActor := range targetActors {
		select {
		case <-targetActor.Done():
		case <-finalizeTimer.C:
			return ErrActorTimeout
		}
	}
	return nil
}
