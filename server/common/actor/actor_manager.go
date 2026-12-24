package actor

import (
	"fmt"
	"reflect"
	"sort"
	"sync"
	"sync/atomic"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/di"
)

var defaultActorManagerRef atomic.Pointer[ActorManager]

/*
功能: SetDefaultActorManager 绑定当前进程默认全局 ActorManager（由 DI 容器启动期自动调用）
*/
func SetDefaultActorManager(actorManager *ActorManager) {
	defaultActorManagerRef.Store(actorManager)
}

/*
功能: HasDefaultActorManager 返回当前进程默认全局 ActorManager 是否已初始化
*/
func HasDefaultActorManager() bool {
	return defaultActorManagerRef.Load() != nil
}

/*
功能: defaultActorManager 获取全局默认 ActorManager 单例实例
*/
func defaultActorManager() *ActorManager {
	actorManager := defaultActorManagerRef.Load()
	if actorManager == nil {
		panic("default actor manager not initialized: ensure ActorManager is registered in di.Container")
	}
	return actorManager
}

/*
节点级全局 Actor 管理入口 负责管理各类 ActorGroup 与消息路由；作为 DI 单例在 PostInject 阶段自动绑定为包级默认实例， 业务层可直接调用 actor.CallProto / actor.PostProto / actor.BroadcastProto / actor.FinalizeProto / actor.Serve。
*/
type ActorManager struct {
	mu                 sync.RWMutex                       //保护内部并发结构读写的互斥锁或读写锁
	idType2GroupMap    map[reflect.Type]actorGroupRuntime //ActorID 反射类型到对应 ActorGroupRuntime 的映射表
	handlerKey2DescMap map[handlerKey]*handlerDescriptor  //全局路由键到 Actor 消息处理器描述符的映射表
}

/*
功能: NewActorManager 创建独立的 ActorManager（主要用于单元测试隔离）
*/
func NewActorManager() *ActorManager {
	return &ActorManager{
		idType2GroupMap:    make(map[reflect.Type]actorGroupRuntime),
		handlerKey2DescMap: make(map[handlerKey]*handlerDescriptor),
	}
}

/*
功能: PostInject 在 DI 容器注入完成后自动将本实例设为节点默认 ActorManager
*/
func (actorManager *ActorManager) PostInject(_ *di.Container) error {
	SetDefaultActorManager(actorManager)
	return nil
}

/*
功能: ensureGroup 按 ActorID 类型获取或延迟创建对应的 ActorGroupRuntime
*/
func (actorManager *ActorManager) ensureGroup(actorIDType reflect.Type, groupFactory func() actorGroupRuntime) {
	actorManager.mu.Lock()
	defer actorManager.mu.Unlock()
	if actorManager.idType2GroupMap == nil {
		actorManager.idType2GroupMap = make(map[reflect.Type]actorGroupRuntime)
	}
	if _, exists := actorManager.idType2GroupMap[actorIDType]; !exists {
		actorManager.idType2GroupMap[actorIDType] = groupFactory()
	}
}

/*
功能: registerDescriptor 将解析好的 Actor 消息处理器描述符注册至路由表
*/
func (actorManager *ActorManager) registerDescriptor(routeKey handlerKey, descriptor *handlerDescriptor) {
	actorManager.mu.Lock()
	defer actorManager.mu.Unlock()
	if actorManager.handlerKey2DescMap == nil {
		actorManager.handlerKey2DescMap = make(map[handlerKey]*handlerDescriptor)
	}
	if _, exists := actorManager.handlerKey2DescMap[routeKey]; exists {
		panic(fmt.Sprintf("duplicate actor handler registration: actorID=%v ask=%v", routeKey.actorIDType, routeKey.askType))
	}
	actorManager.handlerKey2DescMap[routeKey] = descriptor
}

/*
功能: resolve 按类型或接口在 DI 容器中查找唯一匹配的已注册 Bean
*/
func (actorManager *ActorManager) resolve(actorIDType reflect.Type, askMessage proto.Message) (actorGroupRuntime, *handlerDescriptor, error) {
	// 1. 校验请求消息非空并提取消息反射类型
	if askMessage == nil {
		return nil, nil, fmt.Errorf("actor ask message cannot be nil")
	}
	askType := reflect.TypeOf(askMessage)

	// 2. 加读锁查找对应的 ActorGroupRuntime 与消息处理器描述符
	actorManager.mu.RLock()
	actorGroup := actorManager.idType2GroupMap[actorIDType]
	descriptor := actorManager.handlerKey2DescMap[handlerKey{actorIDType: actorIDType, askType: askType}]
	actorManager.mu.RUnlock()

	if actorGroup == nil || descriptor == nil {
		return nil, nil, fmt.Errorf("%w: actorID=%v ask=%v", ErrHandlerNotRegistered, actorIDType, askType)
	}
	return actorGroup, descriptor, nil
}

/*
功能: CallProto 向默认 ActorManager 中的目标 Actor 同步投递 Ask 消息并等待强类型 Answer 返回
*/
func CallProto[Answer proto.Message](
	actorID ActorKey,
	askMessage proto.Message,
	initialState ...any,
) (Answer, error) {
	return CallProtoWith[Answer](defaultActorManager(), actorID, askMessage, initialState...)
}

/*
功能: CallProtoWith 向指定 ActorManager 中的目标 Actor 同步投递 Ask 消息（供单元测试多实例隔离使用）
*/
func CallProtoWith[Answer proto.Message](
	actorManager *ActorManager,
	actorID ActorKey,
	askMessage proto.Message,
	initialState ...any,
) (Answer, error) {
	var zeroAnswer Answer
	if actorManager == nil || actorID == nil {
		return zeroAnswer, fmt.Errorf("actor manager or id is nil")
	}
	actorIDType := reflect.TypeOf(actorID)
	actorGroup, descriptor, err := actorManager.resolve(actorIDType, askMessage)
	if err != nil {
		return zeroAnswer, err
	}

	var resolvedInitialState any
	if len(initialState) > 0 {
		if !descriptor.allowSpawn {
			return zeroAnswer, fmt.Errorf("initialState is only allowed for ProtoSpawn / ProtoRequestSpawn")
		}
		resolvedInitialState = initialState[0]
	}

	rawAnswer, err := actorGroup.dispatchCall(actorID, askMessage, descriptor, resolvedInitialState)
	if err != nil {
		return zeroAnswer, err
	}
	if rawAnswer == nil {
		return zeroAnswer, nil
	}
	typedAnswer, ok := rawAnswer.(Answer)
	if !ok {
		return zeroAnswer, fmt.Errorf("actor answer type mismatch: want %T, got %T", zeroAnswer, rawAnswer)
	}
	return typedAnswer, nil
}

/*
功能: PostProto 向默认 ActorManager 中的目标 Actor 异步非阻塞投递 Ask 消息
*/
func PostProto(actorID ActorKey, askMessage proto.Message, initialState ...any) error {
	return defaultActorManager().PostProto(actorID, askMessage, initialState...)
}

/*
功能: PostProto 向当前 ActorManager 中的目标 Actor 异步非阻塞投递 Ask 消息
*/
func (actorManager *ActorManager) PostProto(actorID ActorKey, askMessage proto.Message, initialState ...any) error {
	// 1. 校验 ActorID 并解析路由对应的 ActorGroup 与处理器描述符
	if actorID == nil {
		return fmt.Errorf("actor id is nil")
	}
	actorIDType := reflect.TypeOf(actorID)
	actorGroup, descriptor, err := actorManager.resolve(actorIDType, askMessage)
	if err != nil {
		return err
	}

	// 2. 校验可选初始状态约束并向目标 Actor 异步非阻塞投递消息
	var resolvedInitialState any
	if len(initialState) > 0 {
		if !descriptor.allowSpawn {
			return fmt.Errorf("initialState is only allowed for ProtoSpawn / ProtoRequestSpawn")
		}
		resolvedInitialState = initialState[0]
	}
	return actorGroup.dispatchPost(actorID, askMessage, descriptor, resolvedInitialState)
}

/*
功能: BroadcastProto 向默认 ActorManager 中指定 ActorID 类型的全部存活 Actor 异步广播 Ask 消息
*/
func BroadcastProto[ID ActorID](askMessage proto.Message) error {
	return BroadcastProtoWith[ID](defaultActorManager(), askMessage)
}

/*
功能: BroadcastProtoWith 向指定 ActorManager 中指定 ActorID 类型的全部存活 Actor 异步广播 Ask 消息
*/
func BroadcastProtoWith[ID ActorID](actorManager *ActorManager, askMessage proto.Message) error {
	if actorManager == nil {
		return fmt.Errorf("actor manager is nil")
	}
	actorIDType := reflect.TypeOf((*ID)(nil)).Elem()
	actorGroup, descriptor, err := actorManager.resolve(actorIDType, askMessage)
	if err != nil {
		return err
	}
	actorGroup.broadcastPost(askMessage, descriptor)
	return nil
}

/*
功能: FinalizeProto 优雅停服默认 ActorManager 中指定类型的 ActorGroup：先拒绝新建，广播停服消息，等待全部实例退出
*/
func FinalizeProto[ID ActorID](shutdownAskMessage proto.Message) error {
	return FinalizeProtoWith[ID](defaultActorManager(), shutdownAskMessage)
}

/*
功能: FinalizeProtoWith 优雅停服指定 ActorManager 中指定类型的 ActorGroup
*/
func FinalizeProtoWith[ID ActorID](actorManager *ActorManager, shutdownAskMessage proto.Message) error {
	if actorManager == nil {
		return fmt.Errorf("actor manager is nil")
	}
	actorIDType := reflect.TypeOf((*ID)(nil)).Elem()

	actorManager.mu.RLock()
	actorGroup := actorManager.idType2GroupMap[actorIDType]
	var descriptor *handlerDescriptor
	if shutdownAskMessage != nil {
		descriptor = actorManager.handlerKey2DescMap[handlerKey{
			actorIDType: actorIDType,
			askType:     reflect.TypeOf(shutdownAskMessage),
		}]
	}
	actorManager.mu.RUnlock()

	if actorGroup == nil {
		return nil
	}
	return actorGroup.finalize(shutdownAskMessage, descriptor)
}

/*
功能: ActiveCount 返回默认 ActorManager 中指定 ActorID 类型的当前存活实例数量
*/
func ActiveCount[ID ActorID]() int {
	return ActiveCountWith[ID](defaultActorManager())
}

/*
功能: ActiveCountWith 返回指定 ActorManager 中指定 ActorID 类型的当前存活实例数量
*/
func ActiveCountWith[ID ActorID](actorManager *ActorManager) int {
	if actorManager == nil {
		return 0
	}
	actorIDType := reflect.TypeOf((*ID)(nil)).Elem()
	actorManager.mu.RLock()
	actorGroup := actorManager.idType2GroupMap[actorIDType]
	actorManager.mu.RUnlock()
	if actorGroup == nil {
		return 0
	}
	return actorGroup.activeCount()
}

/*
功能: IsActive 判断默认 ActorManager 中指定 ActorID 实例当前是否处于存活状态
*/
func IsActive(actorID ActorKey) bool {
	if !HasDefaultActorManager() || actorID == nil {
		return false
	}
	actorManager := defaultActorManager()
	actorIDType := reflect.TypeOf(actorID)
	actorManager.mu.RLock()
	actorGroup := actorManager.idType2GroupMap[actorIDType]
	actorManager.mu.RUnlock()
	if actorGroup == nil {
		return false
	}
	return actorGroup.hasActive(actorID)
}

/*
功能: SnapshotGroupStats 汇总当前节点全部已注册 ActorGroup 的存活实例、邮箱积压与消息耗时快照
*/
func (actorManager *ActorManager) SnapshotGroupStats() []ActorGroupStats {
	if actorManager == nil {
		return nil
	}
	actorManager.mu.RLock()
	typeNames := make([]string, 0, len(actorManager.idType2GroupMap))
	name2Group := make(map[string]actorGroupRuntime, len(actorManager.idType2GroupMap))
	for idType, groupRuntime := range actorManager.idType2GroupMap {
		typeName := idType.Name()
		if typeName == "" {
			typeName = idType.String()
		}
		typeNames = append(typeNames, typeName)
		name2Group[typeName] = groupRuntime
	}
	actorManager.mu.RUnlock()

	sort.Strings(typeNames)
	snapshots := make([]ActorGroupStats, 0, len(typeNames))
	for _, typeName := range typeNames {
		snapshots = append(snapshots, name2Group[typeName].statsSnapshot(typeName))
	}
	return snapshots
}
