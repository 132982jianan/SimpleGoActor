package rpc

import (
	"fmt"
	"log/slog"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// GRPCServerService 节点内部 gRPC 服务端（含标准健康检查），实现统一 Lifecycle 接口
type GRPCServerService struct {
	listenPort   int32
	grpcServer   *grpc.Server
	healthServer *health.Server
	tcpListener  net.Listener
}

// NewGRPCServerService 创建内部 gRPC 服务端
func NewGRPCServerService(listenPort int32) *GRPCServerService {
	grpcServer := grpc.NewServer()
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	return &GRPCServerService{
		listenPort:   listenPort,
		grpcServer:   grpcServer,
		healthServer: healthServer,
	}
}

// Name 返回服务名称
func (grpcService *GRPCServerService) Name() string {
	return "GRPCServerService"
}

// Server 暴露底层 *grpc.Server 供节点注册业务 gRPC Service
func (grpcService *GRPCServerService) Server() *grpc.Server {
	return grpcService.grpcServer
}

// Init 绑定 gRPC TCP 监听端口
func (grpcService *GRPCServerService) Init() error {
	listenAddr := fmt.Sprintf("0.0.0.0:%d", grpcService.listenPort)
	tcpListener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return fmt.Errorf("listen grpc %s failed: %w", listenAddr, err)
	}
	grpcService.tcpListener = tcpListener
	return nil
}

// Start 启动 gRPC 服务监听循环
func (grpcService *GRPCServerService) Start() error {
	slog.Info("grpc server listening", "addr", grpcService.tcpListener.Addr().String())
	go func() {
		if err := grpcService.grpcServer.Serve(grpcService.tcpListener); err != nil {
			slog.Error("grpc server serve exited", "error", err)
		}
	}()
	return nil
}

// Stop 标记健康检查下线并优雅停止 gRPC 服务
func (grpcService *GRPCServerService) Stop() error {
	grpcService.healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_NOT_SERVING)
	stoppedCh := make(chan struct{})
	go func() {
		grpcService.grpcServer.GracefulStop()
		close(stoppedCh)
	}()

	stopTimer := time.NewTimer(10 * time.Second)
	defer stopTimer.Stop()

	select {
	case <-stoppedCh:
		return nil
	case <-stopTimer.C:
		grpcService.grpcServer.Stop()
		return nil
	}
}
