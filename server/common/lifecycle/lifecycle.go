package lifecycle

import (
	"context"
	"fmt"
	"log/slog"
)

// IService 统一服务生命周期接口，所有基础组件与业务服务均实现该接口
type IService interface {
	// Name 返回服务名称，用于日志与排障
	Name() string
	// Init 执行依赖初始化与资源校验
	Init(ctx context.Context) error
	// Start 启动对外监听或后台任务
	Start(ctx context.Context) error
	// Stop 优雅停止服务并释放资源
	Stop(ctx context.Context) error
}

// Lifecycle 管理服务的顺序初始化、顺序启动与逆序优雅停服
type Lifecycle struct {
	registeredServices []IService
	startedServices    []IService
}

// NewLifecycle 创建统一生命周期管理器
func NewLifecycle() *Lifecycle {
	return &Lifecycle{}
}

// Register 按依赖顺序注册服务
func (lifecycle *Lifecycle) Register(service IService) {
	if service == nil {
		return
	}
	lifecycle.registeredServices = append(lifecycle.registeredServices, service)
}

// StartAll 先按注册顺序执行全部 Init，再按注册顺序执行全部 Start
func (lifecycle *Lifecycle) StartAll(ctx context.Context) error {
	for _, service := range lifecycle.registeredServices {
		slog.Info("initializing service", "service", service.Name())
		if err := service.Init(ctx); err != nil {
			return fmt.Errorf("init service %s failed: %w", service.Name(), err)
		}
	}

	for _, service := range lifecycle.registeredServices {
		slog.Info("starting service", "service", service.Name())
		if err := service.Start(ctx); err != nil {
			return fmt.Errorf("start service %s failed: %w", service.Name(), err)
		}
		lifecycle.startedServices = append(lifecycle.startedServices, service)
	}
	return nil
}

// StopAll 按启动的严格逆序执行 Stop，确保上层业务先停、底层中间件后停
func (lifecycle *Lifecycle) StopAll(ctx context.Context) {
	for i := len(lifecycle.startedServices) - 1; i >= 0; i-- {
		service := lifecycle.startedServices[i]
		slog.Info("stopping service", "service", service.Name())
		if err := service.Stop(ctx); err != nil {
			slog.Error("stop service failed", "service", service.Name(), "error", err)
		}
	}
	lifecycle.startedServices = nil
}
