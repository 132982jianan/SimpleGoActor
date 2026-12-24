package lifecycle

import (
	"fmt"
	"log/slog"
)

/*
统一服务生命周期接口，所有基础组件与业务服务均实现该接口
*/
type IService interface {
	// Name 返回服务名称，用于日志与排障
	Name() string
	// Init 执行依赖初始化与资源校验
	Init() error
	// Start 启动对外监听或后台任务
	Start() error
	// Stop 优雅停止服务并释放资源
	Stop() error
}

/*
管理服务的顺序初始化、顺序启动与逆序优雅停服
*/
type Lifecycle struct {
	registeredServices []IService //已注册到当前生命周期管理器的服务列表
	startedServices    []IService //按实际启动顺序记录的已启动服务列表（用于逆序停服）
}

/*
功能: NewLifecycle 创建统一生命周期管理器
*/
func NewLifecycle() *Lifecycle {
	return &Lifecycle{}
}

/*
功能: Register 按依赖顺序注册服务
*/
func (lifecycle *Lifecycle) Register(service IService) {
	if service == nil {
		return
	}
	lifecycle.registeredServices = append(lifecycle.registeredServices, service)
}

/*
功能: RegisteredCount 返回已注册到生命周期管理器的服务数量
*/
func (lifecycle *Lifecycle) RegisteredCount() int {
	return len(lifecycle.registeredServices)
}

/*
功能: InitAll 按注册顺序执行全部 Init
*/
func (lifecycle *Lifecycle) InitAll() error {
	for _, service := range lifecycle.registeredServices {
		slog.Debug("initializing service", "service", service.Name())
		if err := service.Init(); err != nil {
			return fmt.Errorf("init service %s failed: %w", service.Name(), err)
		}
	}
	slog.Info("lifecycle services initialized", "count", len(lifecycle.registeredServices))
	return nil
}

/*
功能: StartServices 按注册顺序执行全部 Start
*/
func (lifecycle *Lifecycle) StartServices() error {
	for _, service := range lifecycle.registeredServices {
		slog.Debug("starting service", "service", service.Name())
		if err := service.Start(); err != nil {
			return fmt.Errorf("start service %s failed: %w", service.Name(), err)
		}
		lifecycle.startedServices = append(lifecycle.startedServices, service)
	}
	slog.Info("lifecycle services started", "count", len(lifecycle.startedServices))
	return nil
}

/*
功能: StartAll 先按注册顺序执行全部 Init，再按注册顺序执行全部 Start
*/
func (lifecycle *Lifecycle) StartAll() error {
	if err := lifecycle.InitAll(); err != nil {
		return err
	}
	return lifecycle.StartServices()
}

/*
功能: StopAll 按启动的严格逆序执行 Stop，确保上层业务先停、底层中间件后停
*/
func (lifecycle *Lifecycle) StopAll() {
	stoppedCount := len(lifecycle.startedServices)
	for i := len(lifecycle.startedServices) - 1; i >= 0; i-- {
		service := lifecycle.startedServices[i]
		slog.Debug("stopping service", "service", service.Name())
		if err := service.Stop(); err != nil {
			slog.Error("stop service failed", "service", service.Name(), "error", err)
		}
	}
	lifecycle.startedServices = nil
	if stoppedCount > 0 {
		slog.Info("lifecycle services stopped", "count", stoppedCount)
	}
}
