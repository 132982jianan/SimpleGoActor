package di

import (
	"fmt"
	"log/slog"
	"reflect"
	"sort"
	"strings"
	"unsafe"

	"google.golang.org/grpc"

	"simplegoactor/server/common/lifecycle"
)

// 统一生命周期启动分层常量（数值越小越先 Init/Start，停服时严格逆序越晚 Stop）
// Game 停服严格遵循：WSServer -> SlgBattle -> SlgRegion -> SlgWorld -> Session -> Account -> Player -> ServerRank -> Cluster -> NodeSubscriber -> Etcd -> GRPC -> Mongo -> Config
const (
	OrderConfig     = -500
	OrderDatabase   = -400
	OrderGRPC       = -300
	OrderEtcd       = -250
	OrderSubscriber = -200
	OrderCluster    = -150
	OrderRank       = -50
	OrderDefault    = 0
	OrderPlayer     = 0
	OrderAccount    = 10
	OrderSession    = 20
	OrderSlgWorld   = 30
	OrderSlgRegion  = 40
	OrderSlgBattle  = 50
	OrderGateway    = 100
)

/*
可选接口：需要显式锚定启停顺序的 Bean 实现此接口，未实现则默认为 OrderDefault(0)
*/
type Ordered interface {
	Order() int
}

/*
可选接口：在全部字段注入完成后、IService.Init 之前执行自定义校验与装配
*/
type PostInject interface {
	PostInject(container *Container) error
}

/*
可选接口：节点内 Actor 协议注册器（对齐 Kotlin IActorHandler），在 Init 完成后自动触发
*/
type ActorHandler interface {
	RegisterActorHandlers()
}

/*
可选接口：暴露底层 *grpc.Server 供容器自动挂载全部 GRPCRegistrar
*/
type GRPCServerProvider interface {
	Server() *grpc.Server
}

/*
可选接口：对外 gRPC 服务实现（如 GameRpcImpl / CenterRpcImpl / GomokuRoomRpcImpl）
*/
type GRPCRegistrar interface {
	RegisterGRPC(grpcServer *grpc.Server)
}

/*
DI 容器内单个已注册 Bean 的类型与实例元数据
*/
type registeredBean struct {
	instance any          //DI 容器中注册的 Bean 单例对象值
	beanType reflect.Type //已注册 Bean 的 Go 反射类型
	regIndex int          //注册序列索引
}

/*
轻量级结构体字段自动依赖注入容器（纯标准库实现，支持小写私有字段与接口自动注入） - 各子模块通过 <module>_start.go 集中调用 Provide(&Xxx{}, ...) 统一登记全部单例； - 通过字段标签 `inject:""` / `inject:"optional"` 在启动期一次性完成自动依赖注入与全量校验； - 自动托管 lifecycle.IService、PostInject、ActorHandler 与 GRPCRegistrar 的启停编排。
*/
type Container struct {
	beans        []registeredBean     //DI 容器按注册顺序保存的全部 Bean 列表
	type2BeanMap map[reflect.Type]any //反射类型到已注册 Bean 列表的快速索引映射
	lifecycleMgr *lifecycle.Lifecycle //负责全节点服务顺序启动与逆序停服的生命周期管理器
	injected     bool                 //标记 DI 容器是否已完成全量字段依赖注入
	started      bool                 //标记服务或容器是否已完成启动
}

/*
功能: NewContainer 创建独立的 DI 容器实例
*/
func NewContainer() *Container {
	return &Container{
		type2BeanMap: make(map[reflect.Type]any),
		lifecycleMgr: lifecycle.NewLifecycle(),
	}
}

/*
功能: Provide 向容器注册一个或多个 Bean（每个 Bean 必须是非 nil 的结构体指针，重复注册同类型直接 panic）
*/
func (container *Container) Provide(beans ...any) *Container {
	for _, bean := range beans {
		if bean == nil {
			panic("di: cannot provide nil bean")
		}
		beanValue := reflect.ValueOf(bean)
		beanType := beanValue.Type()
		if beanType.Kind() != reflect.Ptr || beanValue.IsNil() || beanType.Elem().Kind() != reflect.Struct {
			panic(fmt.Sprintf("di: bean must be non-nil pointer to struct, got %T", bean))
		}
		if _, exists := container.type2BeanMap[beanType]; exists {
			panic(fmt.Sprintf("di: duplicate bean registration for type %v", beanType))
		}

		container.type2BeanMap[beanType] = bean
		container.beans = append(container.beans, registeredBean{
			instance: bean,
			beanType: beanType,
			regIndex: len(container.beans),
		})
	}
	return container
}

/*
功能: Resolve 按目标反射类型解析 Bean（同时支持具体指针类型与接口类型）
*/
func (container *Container) Resolve(targetType reflect.Type) (any, error) {
	if targetType == nil {
		return nil, fmt.Errorf("di: target type cannot be nil")
	}

	if targetType.Kind() != reflect.Interface {
		bean, exists := container.type2BeanMap[targetType]
		if !exists {
			return nil, fmt.Errorf("di: missing bean of type %v", targetType)
		}
		return bean, nil
	}

	var matchedBeans []registeredBean
	for _, entry := range container.beans {
		if entry.beanType.Implements(targetType) {
			matchedBeans = append(matchedBeans, entry)
		}
	}
	if len(matchedBeans) == 0 {
		return nil, fmt.Errorf("di: no bean implements interface %v", targetType)
	}
	if len(matchedBeans) > 1 {
		candidateNames := make([]string, 0, len(matchedBeans))
		for _, candidate := range matchedBeans {
			candidateNames = append(candidateNames, candidate.beanType.String())
		}
		return nil, fmt.Errorf("di: ambiguous interface %v implemented by multiple beans: %s",
			targetType, strings.Join(candidateNames, ", "))
	}
	return matchedBeans[0].instance, nil
}

/*
功能: Get 按泛型类型 T 从容器获取已注册 Bean（支持具体指针类型与接口类型）
*/
func Get[T any](container *Container) (T, error) {
	var zero T
	if container == nil {
		return zero, fmt.Errorf("di: container is nil")
	}
	targetType := reflect.TypeOf((*T)(nil)).Elem()
	resolved, err := container.Resolve(targetType)
	if err != nil {
		return zero, err
	}
	return resolved.(T), nil
}

/*
功能: MustGet 按泛型类型 T 获取 Bean，失败则 panic
*/
func MustGet[T any](container *Container) T {
	resolved, err := Get[T](container)
	if err != nil {
		panic(err)
	}
	return resolved
}

/*
功能: Inject 扫描容器内全部 Bean 的 `inject` 字段标签并执行自动依赖注入与完整性校验 支持小写私有字段（通过 reflect.NewAt + unsafe.Pointer 在启动期单线程安全写入）与大写导出字段。
*/
func (container *Container) Inject() error {
	if container.injected {
		return nil
	}

	for _, entry := range container.beans {
		if err := container.injectBean(entry.instance); err != nil {
			return err
		}
	}

	container.injected = true
	return nil
}

/*
功能: ValidateWiring 执行字段自动注入与全部 PostInject 校验（不启动网络/数据库 I/O，适用于纯单元测试验证装配完整性）
*/
func (container *Container) ValidateWiring() error {
	if err := container.Inject(); err != nil {
		return err
	}
	for _, entry := range container.beans {
		if postInjectBean, ok := entry.instance.(PostInject); ok {
			if err := postInjectBean.PostInject(container); err != nil {
				return fmt.Errorf("di: post-inject %v failed: %w", entry.beanType, err)
			}
		}
	}
	return nil
}

/*
功能: injectBean 反射遍历结构体中带有 inject 标签的私有字段并自动完成类型/接口装配
*/
func (container *Container) injectBean(bean any) error {
	beanValue := reflect.ValueOf(bean)
	beanType := beanValue.Type()
	structValue := beanValue.Elem()
	structType := structValue.Type()

	for fieldIndex := 0; fieldIndex < structType.NumField(); fieldIndex++ {
		fieldMeta := structType.Field(fieldIndex)
		tagValue, hasInjectTag := fieldMeta.Tag.Lookup("inject")
		if !hasInjectTag {
			continue
		}

		optional := false
		switch strings.TrimSpace(tagValue) {
		case "":
			optional = false
		case "optional":
			optional = true
		default:
			return fmt.Errorf("di: unsupported inject tag %q on %v.%s (allowed: \"\" or \"optional\")",
				tagValue, beanType, fieldMeta.Name)
		}

		fieldValue := structValue.Field(fieldIndex)
		// 尊重调用方在 Provide 前已显式填入的非零值（如单元测试手动传入的 Mock）
		if !fieldValue.IsZero() {
			continue
		}

		resolvedBean, err := container.Resolve(fieldMeta.Type)
		if err != nil {
			if optional && isNotFoundError(err) {
				continue
			}
			return fmt.Errorf("di: inject %v.%s failed: %w", beanType, fieldMeta.Name, err)
		}

		resolvedValue := reflect.ValueOf(resolvedBean)
		if fieldValue.CanSet() {
			fieldValue.Set(resolvedValue)
			continue
		}
		if !fieldValue.CanAddr() {
			return fmt.Errorf("di: inject field %v.%s is not addressable", beanType, fieldMeta.Name)
		}
		// 对未导出私有字段，通过可寻址指针视图在启动阶段安全写入同类型依赖
		writableField := reflect.NewAt(fieldValue.Type(), unsafe.Pointer(fieldValue.UnsafeAddr())).Elem()
		writableField.Set(resolvedValue)
	}

	return nil
}

/*
功能: isNotFoundError 判断错误是否为 MongoDB 文档不存在错误
*/
func isNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	errMsg := err.Error()
	return strings.Contains(errMsg, "di: missing bean of type") ||
		strings.Contains(errMsg, "di: no bean implements interface")
}

/*
功能: Start 执行完整装配与启动流程： 1. Inject 全部 `inject` 字段并执行全部 PostInject 钩子； 2. 按 Order 升序收集全部 lifecycle.IService 并执行 InitAll； 3. 自动调用全部 ActorHandler.RegisterActorHandlers； 4. 自动挂载全部 GRPCRegistrar 到 GRPCServerProvider； 5. 按 Order 升序执行全部 lifecycle.IService.Start。
*/
func (container *Container) Start() error {
	if container.started {
		return fmt.Errorf("di: container already started")
	}

	if err := container.ValidateWiring(); err != nil {
		return err
	}

	/*
	   DI 容器内带启动顺序权重的生命周期服务条目
	*/
	type orderedService struct {
		service  lifecycle.IService //生命周期服务接口实现
		order    int                //生命周期服务启动优先级数值（越小越先启动）
		regIndex int                //注册序列索引
	}

	var services []orderedService
	for _, entry := range container.beans {
		service, ok := entry.instance.(lifecycle.IService)
		if !ok {
			continue
		}
		serviceOrder := OrderDefault
		if orderedBean, hasOrder := entry.instance.(Ordered); hasOrder {
			serviceOrder = orderedBean.Order()
		}
		services = append(services, orderedService{
			service:  service,
			order:    serviceOrder,
			regIndex: entry.regIndex,
		})
	}

	sort.SliceStable(services, func(leftIndex, rightIndex int) bool {
		if services[leftIndex].order != services[rightIndex].order {
			return services[leftIndex].order < services[rightIndex].order
		}
		return services[leftIndex].regIndex < services[rightIndex].regIndex
	})

	for _, item := range services {
		container.lifecycleMgr.Register(item.service)
	}

	if err := container.lifecycleMgr.InitAll(); err != nil {
		return err
	}

	for _, entry := range container.beans {
		if actorHandler, ok := entry.instance.(ActorHandler); ok {
			actorHandler.RegisterActorHandlers()
		}
	}

	var grpcServer *grpc.Server
	for _, entry := range container.beans {
		if serverProvider, ok := entry.instance.(GRPCServerProvider); ok {
			grpcServer = serverProvider.Server()
			break
		}
	}
	for _, entry := range container.beans {
		if grpcRegistrar, ok := entry.instance.(GRPCRegistrar); ok {
			if grpcServer == nil {
				return fmt.Errorf("di: bean %v implements GRPCRegistrar but no GRPCServerProvider registered", entry.beanType)
			}
			grpcRegistrar.RegisterGRPC(grpcServer)
		}
	}

	if err := container.lifecycleMgr.StartServices(); err != nil {
		container.lifecycleMgr.StopAll()
		return err
	}

	container.started = true
	slog.Info("di container started", "beans", len(container.beans), "services", len(services))
	return nil
}

/*
功能: Stop 按启动的严格逆序优雅停止全部受管服务
*/
func (container *Container) Stop() {
	if container == nil {
		return
	}
	container.lifecycleMgr.StopAll()
	container.started = false
}
