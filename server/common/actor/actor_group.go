package actor

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"google.golang.org/protobuf/proto"
)

type actorGroupRuntime interface {
	dispatchCall(ctx context.Context, actorIDAny any, ask proto.Message, descriptor *handlerDescriptor, initialState any) (proto.Message, error)
	dispatchPost(actorIDAny any, ask proto.Message, descriptor *handlerDescriptor, initialState any) error
	broadcastPost(ask proto.Message, descriptor *handlerDescriptor)
	finalize(ctx context.Context, shutdownAsk proto.Message, descriptor *handlerDescriptor) error
	activeCount() int
}

// ActorGroup 管理同一类型 ActorID 的所有存活实例
// 内置关闭窗口竞态处理：若同 ID 旧实例正在关闭中，新的可 Spawn 请求会等待旧实例彻底退出后再重建。
type ActorGroup[ID ActorID, State any] struct {
	mu               sync.Mutex
	actorID2ActorMap map[ID]*Actor[ID, State]
	acceptingSpawn   atomic.Bool
	stateFactory     func() State
}

// NewActorGroup 创建指定类型的 ActorGroup
func NewActorGroup[ID ActorID, State any](stateFactory func() State) *ActorGroup[ID, State] {
	actorGroup := &ActorGroup[ID, State]{
		actorID2ActorMap: make(map[ID]*Actor[ID, State]),
		stateFactory:     stateFactory,
	}
	actorGroup.acceptingSpawn.Store(true)
	return actorGroup
}

func (actorGroup *ActorGroup[ID, State]) activeCount() int {
	actorGroup.mu.Lock()
	defer actorGroup.mu.Unlock()
	return len(actorGroup.actorID2ActorMap)
}

func (actorGroup *ActorGroup[ID, State]) removeInstance(actorID ID, targetActor *Actor[ID, State]) {
	actorGroup.mu.Lock()
	if currentActor, exists := actorGroup.actorID2ActorMap[actorID]; exists && currentActor == targetActor {
		delete(actorGroup.actorID2ActorMap, actorID)
	}
	actorGroup.mu.Unlock()
}

func (actorGroup *ActorGroup[ID, State]) buildInitialState(initialState any) (State, error) {
	if initialState != nil {
		typedState, ok := initialState.(State)
		if !ok {
			var zero State
			return zero, fmt.Errorf("%w: got %T", ErrInvalidInitialState, initialState)
		}
		return typedState, nil
	}
	if actorGroup.stateFactory != nil {
		return actorGroup.stateFactory(), nil
	}
	var zero State
	return zero, nil
}

func (actorGroup *ActorGroup[ID, State]) getOrSpawn(
	ctx context.Context,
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
			if ctx == nil {
				<-existingActor.Done()
			} else {
				select {
				case <-existingActor.Done():
				case <-ctx.Done():
					return nil, false, ctx.Err()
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

		state, err := actorGroup.buildInitialState(initialState)
		if err != nil {
			actorGroup.mu.Unlock()
			return nil, false, err
		}

		var createdActor *Actor[ID, State]
		createdActor = newActor[ID, State](actorID, state, func() {
			actorGroup.removeInstance(actorID, createdActor)
		})
		actorGroup.actorID2ActorMap[actorID] = createdActor
		actorGroup.mu.Unlock()

		go createdActor.mainLoop()
		return createdActor, true, nil
	}
}

func (actorGroup *ActorGroup[ID, State]) dispatchCall(
	ctx context.Context,
	actorIDAny any,
	ask proto.Message,
	descriptor *handlerDescriptor,
	initialState any,
) (proto.Message, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	actorID, ok := actorIDAny.(ID)
	if !ok {
		return nil, fmt.Errorf("actor id type mismatch: got %T", actorIDAny)
	}

	for {
		targetActor, spawning, err := actorGroup.getOrSpawn(ctx, actorID, descriptor.allowSpawn, descriptor.allowRequest, initialState)
		if err != nil {
			return nil, err
		}

		replyCh := make(chan callResult, 1)
		envelope := &messageEnvelope{
			ctx:      ctx,
			ask:      ask,
			spawning: spawning,
			invoke:   descriptor.invoke,
			replyCh:  replyCh,
		}

		if !targetActor.enqueue(envelope) {
			if descriptor.allowSpawn {
				select {
				case <-targetActor.Done():
					continue
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
			return nil, ErrActorNotFound
		}

		select {
		case result := <-replyCh:
			return result.answer, result.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (actorGroup *ActorGroup[ID, State]) dispatchPost(
	actorIDAny any,
	ask proto.Message,
	descriptor *handlerDescriptor,
	initialState any,
) error {
	actorID, ok := actorIDAny.(ID)
	if !ok {
		return fmt.Errorf("actor id type mismatch: got %T", actorIDAny)
	}

	// 若需要等待关闭窗口竞态，PostProto 依然允许在必要时等待旧实例退出后重建
	for {
		targetActor, spawning, err := actorGroup.getOrSpawn(context.Background(), actorID, descriptor.allowSpawn, descriptor.allowRequest, initialState)
		if err != nil {
			return err
		}

		envelope := &messageEnvelope{
			ctx:      context.Background(),
			ask:      ask,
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

func (actorGroup *ActorGroup[ID, State]) broadcastPost(ask proto.Message, descriptor *handlerDescriptor) {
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
			ctx:      context.Background(),
			ask:      ask,
			spawning: false,
			invoke:   descriptor.invoke,
		}
		targetActor.enqueue(envelope)
	}
}

func (actorGroup *ActorGroup[ID, State]) finalize(
	ctx context.Context,
	shutdownAsk proto.Message,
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
		if !targetActor.IsClosed() && descriptor != nil && shutdownAsk != nil {
			envelope := &messageEnvelope{
				ctx:      ctx,
				ask:      shutdownAsk,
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

	for _, targetActor := range targetActors {
		select {
		case <-targetActor.Done():
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}
