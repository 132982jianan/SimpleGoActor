package gateway

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/portal/modules/gateway/controller"
)

// GatewayService Portal HTTP 网关服务，实现统一 Lifecycle 接口
type GatewayService struct {
	appConfig      *config.AppConfig          `inject:""`
	gameController *controller.GameController `inject:""`

	httpServer *http.Server
}

// Name 返回服务名称
func (gatewayService *GatewayService) Name() string {
	return "PortalGatewayService"
}

// Order 返回网关层启动优先级（最后启动、最先停止）
func (gatewayService *GatewayService) Order() int {
	return di.OrderGateway
}

// Init 初始化 HTTP 路由与服务器实例
func (gatewayService *GatewayService) Init() error {
	serveMux := http.NewServeMux()
	gatewayService.gameController.RegisterRoutes(serveMux)

	gatewayService.httpServer = &http.Server{
		Addr:              fmt.Sprintf("0.0.0.0:%d", gatewayService.appConfig.Node.ListenHTTPPort()),
		Handler:           serveMux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return nil
}

// Start 启动 Portal HTTP 监听
func (gatewayService *GatewayService) Start() error {
	slog.Info("portal http server listening", "addr", gatewayService.httpServer.Addr)
	go func() {
		if err := gatewayService.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("portal http server exited unexpectedly", "error", err)
		}
	}()
	return nil
}

// Stop 优雅关闭 Portal HTTP 服务
func (gatewayService *GatewayService) Stop() error {
	if gatewayService.httpServer == nil {
		return nil
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return gatewayService.httpServer.Shutdown(shutdownCtx)
}
