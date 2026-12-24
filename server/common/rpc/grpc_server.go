package rpc

import (
	"fmt"
	"log/slog"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/configcenter"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
节点内部 gRPC 服务端（含标准健康检查与通用运行态监控），实现统一 Lifecycle 接口
*/
type GRPCServerService struct {
	appConfig           *config.AppConfig                 `inject:""`         //读取当前节点配置、业务服号、监听端口与运行模式
	actorManager        *actor.ActorManager               `inject:""`         //提供当前节点各 ActorGroup 运行时统计快照给监控 RPC
	configCenterService *configcenter.ConfigCenterService `inject:"optional"` //提供当前节点已加载与监听的配置中心快照给监控 RPC

	grpcServer   *grpc.Server   //当前节点承载对外内部接口的 gRPC Server 实例
	healthServer *health.Server //gRPC 标准健康检查服务实例
	tcpListener  net.Listener   //gRPC 服务绑定的底层 TCP 监听器
}

/*
功能: Name 返回服务名称
*/
func (grpcServerService *GRPCServerService) Name() string {
	return "GRPCServerService"
}

/*
功能: Order 返回 gRPC 服务端启动优先级
*/
func (grpcServerService *GRPCServerService) Order() int {
	return di.OrderGRPC
}

/*
功能: Server 暴露底层 *grpc.Server 供容器自动挂载全部 GRPCRegistrar
*/
func (grpcServerService *GRPCServerService) Server() *grpc.Server {
	return grpcServerService.grpcServer
}

/*
功能: Init 创建 gRPC 实例、注册健康检查并绑定 TCP 监听端口
*/
func (grpcServerService *GRPCServerService) Init() error {
	// 1. 创建 gRPC Server 实例并注册标准健康检查与全集群通用节点运行态监控服务
	grpcServer := grpc.NewServer()
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	rpcpb.RegisterNodeRuntimeRpcServiceServer(grpcServer, NewNodeRuntimeRpcImpl(grpcServerService.appConfig, grpcServerService.actorManager, grpcServerService.configCenterService))

	grpcServerService.grpcServer = grpcServer
	grpcServerService.healthServer = healthServer

	// 2. 绑定节点配置的内部 RPC TCP 监听端口
	listenAddr := fmt.Sprintf("0.0.0.0:%d", grpcServerService.appConfig.Node.ListenRPCPort())
	tcpListener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return fmt.Errorf("listen grpc %s failed: %w", listenAddr, err)
	}
	grpcServerService.tcpListener = tcpListener
	return nil
}

/*
功能: Start 启动 gRPC 服务监听循环
*/
func (grpcServerService *GRPCServerService) Start() error {
	slog.Info("grpc server listening", "addr", grpcServerService.tcpListener.Addr().String())
	go func() {
		if err := grpcServerService.grpcServer.Serve(grpcServerService.tcpListener); err != nil {
			slog.Error("grpc server serve exited", "error", err)
		}
	}()
	return nil
}

/*
功能: Stop 标记健康检查下线并优雅停止 gRPC 服务
*/
func (grpcServerService *GRPCServerService) Stop() error {
	// 1. 将健康检查置为下线并异步触发 gRPC GracefulStop
	grpcServerService.healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_NOT_SERVING)
	stoppedCh := make(chan struct{})
	go func() {
		grpcServerService.grpcServer.GracefulStop()
		close(stoppedCh)
	}()

	// 2. 限时 10 秒等待优雅排空，超时则强制调用 Stop 结束服务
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
