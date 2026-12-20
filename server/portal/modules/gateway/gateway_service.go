package gateway

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"simplegoactor/server/common/rpc"
	"simplegoactor/server/portal/modules/gateway/controller"
)

// GatewayService Portal HTTP 网关服务，实现统一 Lifecycle 接口
type GatewayService struct {
	listenPort     int32
	gameController *controller.GameController
	httpServer     *http.Server
}

// NewGatewayService 创建 Portal HTTP 网关服务
func NewGatewayService(listenPort int32, cluster *rpc.Cluster) *GatewayService {
	return &GatewayService{
		listenPort:     listenPort,
		gameController: controller.NewGameController(cluster),
	}
}

// Name 返回服务名称
func (gatewayService *GatewayService) Name() string {
	return "PortalGatewayService"
}

// Init 初始化 HTTP 路由与服务器实例
func (gatewayService *GatewayService) Init(_ context.Context) error {
	serveMux := http.NewServeMux()
	gatewayService.gameController.RegisterRoutes(serveMux)

	gatewayService.httpServer = &http.Server{
		Addr:              fmt.Sprintf("0.0.0.0:%d", gatewayService.listenPort),
		Handler:           serveMux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return nil
}

// Start 启动 Portal HTTP 监听
func (gatewayService *GatewayService) Start(_ context.Context) error {
	slog.Info("portal http server listening", "addr", gatewayService.httpServer.Addr)
	go func() {
		if err := gatewayService.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("portal http server exited unexpectedly", "error", err)
		}
	}()
	return nil
}

// Stop 优雅关闭 Portal HTTP 服务
func (gatewayService *GatewayService) Stop(ctx context.Context) error {
	if gatewayService.httpServer == nil {
		return nil
	}
	shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return gatewayService.httpServer.Shutdown(shutdownCtx)
}
