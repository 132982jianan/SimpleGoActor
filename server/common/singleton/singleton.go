package singleton

import (
	"fmt"
	"reflect"
	"sync"
)

var (
	registryMu       sync.RWMutex
	type2InstanceMap = make(map[reflect.Type]any)
)

// Register 将任意类型的全局单例实例注册到容器中（按具体类型 T 索引，重复注册会覆盖）
func Register[T any](instance T) T {
	targetType := reflect.TypeOf((*T)(nil)).Elem()
	registryMu.Lock()
	type2InstanceMap[targetType] = instance
	registryMu.Unlock()
	return instance
}

// Get 获取已注册的强类型全局单例（对齐 Kotlin SingletonFactory.getInst(XxxService::class.java)）
// 若目标类型尚未注册则立即 panic，方便启动或联调阶段快速定位缺失注册。
func Get[T any]() T {
	targetType := reflect.TypeOf((*T)(nil)).Elem()
	registryMu.RLock()
	instance, exists := type2InstanceMap[targetType]
	registryMu.RUnlock()
	if !exists {
		panic(fmt.Sprintf("singleton not registered for type %v", targetType))
	}
	return instance.(T)
}

// TryGet 尝试获取已注册的强类型全局单例，未注册时返回 (zero, false)
func TryGet[T any]() (T, bool) {
	targetType := reflect.TypeOf((*T)(nil)).Elem()
	registryMu.RLock()
	instance, exists := type2InstanceMap[targetType]
	registryMu.RUnlock()
	if !exists {
		var zero T
		return zero, false
	}
	return instance.(T), true
}

// Reset 清空单例容器（仅限单元测试隔离使用）
func Reset() {
	registryMu.Lock()
	type2InstanceMap = make(map[reflect.Type]any)
	registryMu.Unlock()
}
