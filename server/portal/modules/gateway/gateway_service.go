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

/*
Portal HTTP 网关服务，实现统一 Lifecycle 接口
*/
type GatewayService struct {
	appConfig      *config.AppConfig          `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	gameController *controller.GameController `inject:""` //处理 Portal 选服列表查询与 GM 调试 HTTP API 请求

	httpServer *http.Server //Go 标准库 HTTP 或 WebSocket 监听服务器实例
}

/*
功能: Name 返回服务名称
*/
func (gatewayService *GatewayService) Name() string {
	return "PortalGatewayService"
}

/*
功能: Order 返回网关层启动优先级（最后启动、最先停止）
*/
func (gatewayService *GatewayService) Order() int {
	return di.OrderGateway
}

/*
功能: Init 初始化 HTTP 路由与服务器实例
*/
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

/*
功能: Start 启动 Portal HTTP 监听
*/
func (gatewayService *GatewayService) Start() error {
	slog.Info("portal http server listening", "addr", gatewayService.httpServer.Addr)
	go func() {
		if err := gatewayService.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("portal http server exited unexpectedly", "error", err)
		}
	}()
	return nil
}

/*
功能: Stop 优雅关闭 Portal HTTP 服务
*/
func (gatewayService *GatewayService) Stop() error {
	if gatewayService.httpServer == nil {
		return nil
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return gatewayService.httpServer.Shutdown(shutdownCtx)
}
