package actor

import (
	"context"
	"fmt"
	"reflect"
	"sync"

	"google.golang.org/protobuf/proto"
)

// ActorManager 节点级全局 Actor 管理入口
// 负责管理各类 ActorGroup 与消息路由，对外提供 CallProto / PostProto / BroadcastProto / FinalizeProto。
type ActorManager struct {
	mu                 sync.RWMutex
	idType2GroupMap    map[reflect.Type]actorGroupRuntime
	handlerKey2DescMap map[handlerKey]*handlerDescriptor
}

// NewActorManager 创建节点级 ActorManager
func NewActorManager() *ActorManager {
	return &ActorManager{
		idType2GroupMap:    make(map[reflect.Type]actorGroupRuntime),
		handlerKey2DescMap: make(map[handlerKey]*handlerDescriptor),
	}
}

func (actorManager *ActorManager) ensureGroup(idType reflect.Type, factory func() actorGroupRuntime) {
	actorManager.mu.Lock()
	defer actorManager.mu.Unlock()
	if _, exists := actorManager.idType2GroupMap[idType]; !exists {
		actorManager.idType2GroupMap[idType] = factory()
	}
}

func (actorManager *ActorManager) registerDescriptor(key handlerKey, descriptor *handlerDescriptor) {
	actorManager.mu.Lock()
	defer actorManager.mu.Unlock()
	if _, exists := actorManager.handlerKey2DescMap[key]; exists {
		panic(fmt.Sprintf("duplicate actor handler registration: actorID=%v ask=%v", key.actorIDType, key.askType))
	}
	actorManager.handlerKey2DescMap[key] = descriptor
}

func (actorManager *ActorManager) resolve(idType reflect.Type, ask proto.Message) (actorGroupRuntime, *handlerDescriptor, error) {
	if ask == nil {
		return nil, nil, fmt.Errorf("actor ask message cannot be nil")
	}
	askType := reflect.TypeOf(ask)

	actorManager.mu.RLock()
	actorGroup := actorManager.idType2GroupMap[idType]
	descriptor := actorManager.handlerKey2DescMap[handlerKey{actorIDType: idType, askType: askType}]
	actorManager.mu.RUnlock()

	if actorGroup == nil || descriptor == nil {
		return nil, nil, fmt.Errorf("%w: actorID=%v ask=%v", ErrHandlerNotRegistered, idType, askType)
	}
	return actorGroup, descriptor, nil
}

// CallProto 同步向目标 Actor 投递 Ask 消息并等待强类型 Answer 返回
func CallProto[Answer proto.Message](
	ctx context.Context,
	actorManager *ActorManager,
	actorID ActorKey,
	ask proto.Message,
	initialState ...any,
) (Answer, error) {
	var zero Answer
	if actorManager == nil || actorID == nil {
		return zero, fmt.Errorf("actor manager or id is nil")
	}
	idType := reflect.TypeOf(actorID)
	actorGroup, descriptor, err := actorManager.resolve(idType, ask)
	if err != nil {
		return zero, err
	}

	var initState any
	if len(initialState) > 0 {
		if !descriptor.allowSpawn {
			return zero, fmt.Errorf("initialState is only allowed for ProtoSpawn / ProtoRequestSpawn")
		}
		initState = initialState[0]
	}

	rawAnswer, err := actorGroup.dispatchCall(ctx, actorID, ask, descriptor, initState)
	if err != nil {
		return zero, err
	}
	if rawAnswer == nil {
		return zero, nil
	}
	typedAnswer, ok := rawAnswer.(Answer)
	if !ok {
		return zero, fmt.Errorf("actor answer type mismatch: want %T, got %T", zero, rawAnswer)
	}
	return typedAnswer, nil
}

// PostProto 异步非阻塞向目标 Actor 投递 Ask 消息
func (actorManager *ActorManager) PostProto(actorID ActorKey, ask proto.Message, initialState ...any) error {
	if actorID == nil {
		return fmt.Errorf("actor id is nil")
	}
	idType := reflect.TypeOf(actorID)
	actorGroup, descriptor, err := actorManager.resolve(idType, ask)
	if err != nil {
		return err
	}

	var initState any
	if len(initialState) > 0 {
		if !descriptor.allowSpawn {
			return fmt.Errorf("initialState is only allowed for ProtoSpawn / ProtoRequestSpawn")
		}
		initState = initialState[0]
	}
	return actorGroup.dispatchPost(actorID, ask, descriptor, initState)
}

// BroadcastProto 向指定 ActorID 类型的全部存活 Actor 异步广播 Ask 消息
func BroadcastProto[ID ActorID](actorManager *ActorManager, ask proto.Message) error {
	if actorManager == nil {
		return fmt.Errorf("actor manager is nil")
	}
	idType := reflect.TypeOf((*ID)(nil)).Elem()
	actorGroup, descriptor, err := actorManager.resolve(idType, ask)
	if err != nil {
		return err
	}
	actorGroup.broadcastPost(ask, descriptor)
	return nil
}

// FinalizeProto 优雅停服指定类型 ActorGroup：先拒绝新建，广播停服消息，等待全部实例退出
func FinalizeProto[ID ActorID](ctx context.Context, actorManager *ActorManager, shutdownAsk proto.Message) error {
	if actorManager == nil {
		return fmt.Errorf("actor manager is nil")
	}
	idType := reflect.TypeOf((*ID)(nil)).Elem()

	actorManager.mu.RLock()
	actorGroup := actorManager.idType2GroupMap[idType]
	var descriptor *handlerDescriptor
	if shutdownAsk != nil {
		descriptor = actorManager.handlerKey2DescMap[handlerKey{
			actorIDType: idType,
			askType:     reflect.TypeOf(shutdownAsk),
		}]
	}
	actorManager.mu.RUnlock()

	if actorGroup == nil {
		return nil
	}
	return actorGroup.finalize(ctx, shutdownAsk, descriptor)
}

// ActiveCount 返回指定 ActorID 类型的当前存活实例数量
func ActiveCount[ID ActorID](actorManager *ActorManager) int {
	if actorManager == nil {
		return 0
	}
	idType := reflect.TypeOf((*ID)(nil)).Elem()
	actorManager.mu.RLock()
	actorGroup := actorManager.idType2GroupMap[idType]
	actorManager.mu.RUnlock()
	if actorGroup == nil {
		return 0
	}
	return actorGroup.activeCount()
}
