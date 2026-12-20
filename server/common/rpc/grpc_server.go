package rpc

import (
	"fmt"
	"log/slog"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
)

// GRPCServerService 节点内部 gRPC 服务端（含标准健康检查），实现统一 Lifecycle 接口
type GRPCServerService struct {
	appConfig *config.AppConfig `inject:""`

	grpcServer   *grpc.Server
	healthServer *health.Server
	tcpListener  net.Listener
}

// Name 返回服务名称
func (grpcServerService *GRPCServerService) Name() string {
	return "GRPCServerService"
}

// Order 返回 gRPC 服务端启动优先级
func (grpcServerService *GRPCServerService) Order() int {
	return di.OrderGRPC
}

// Server 暴露底层 *grpc.Server 供容器自动挂载全部 GRPCRegistrar
func (grpcServerService *GRPCServerService) Server() *grpc.Server {
	return grpcServerService.grpcServer
}

// Init 创建 gRPC 实例、注册健康检查并绑定 TCP 监听端口
func (grpcServerService *GRPCServerService) Init() error {
	grpcServer := grpc.NewServer()
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	grpcServerService.grpcServer = grpcServer
	grpcServerService.healthServer = healthServer

	listenAddr := fmt.Sprintf("0.0.0.0:%d", grpcServerService.appConfig.Node.ListenRPCPort())
	tcpListener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return fmt.Errorf("listen grpc %s failed: %w", listenAddr, err)
	}
	grpcServerService.tcpListener = tcpListener
	return nil
}

// Start 启动 gRPC 服务监听循环
func (grpcServerService *GRPCServerService) Start() error {
	slog.Info("grpc server listening", "addr", grpcServerService.tcpListener.Addr().String())
	go func() {
		if err := grpcServerService.grpcServer.Serve(grpcServerService.tcpListener); err != nil {
			slog.Error("grpc server serve exited", "error", err)
		}
	}()
	return nil
}

// Stop 标记健康检查下线并优雅停止 gRPC 服务
func (grpcServerService *GRPCServerService) Stop() error {
	grpcServerService.healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_NOT_SERVING)
	stoppedCh := make(chan struct{})
	go func() {
		grpcServerService.grpcServer.GracefulStop()
		close(stoppedCh)
	}()

	stopTimer := time.NewTimer(10 * time.Second)
	defer stopTimer.Stop()

	select {
	case <-stoppedCh:
		return nil
	case <-stopTimer.C:
		grpcServerService.grpcServer.Stop()
		return nil
	}
}
