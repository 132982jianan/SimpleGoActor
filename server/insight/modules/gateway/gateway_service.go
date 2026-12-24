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
	authcontroller "simplegoactor/server/insight/modules/auth/controller"
	blockcontroller "simplegoactor/server/insight/modules/block/controller"
	bulletincontroller "simplegoactor/server/insight/modules/bulletin/controller"
	cfgcontroller "simplegoactor/server/insight/modules/cfgcenter/controller"
	etcdcontroller "simplegoactor/server/insight/modules/etcdadmin/controller"
	"simplegoactor/server/insight/modules/gateway/httputil"
	mailcontroller "simplegoactor/server/insight/modules/mail/controller"
	nodecontroller "simplegoactor/server/insight/modules/nodestatus/controller"
	opscontroller "simplegoactor/server/insight/modules/ops/controller"
	playercontroller "simplegoactor/server/insight/modules/player/controller"
	sectorcontroller "simplegoactor/server/insight/modules/sector/controller"
	whitelistcontroller "simplegoactor/server/insight/modules/whitelist/controller"
)

/*
Insight 运维后台 HTTP 网关服务（统一注册 /api/admin/* 全部控制器并直挂 SPA 静态前端），实现 Lifecycle 接口
*/
type GatewayService struct {
	appConfig             *config.AppConfig                       `inject:""` //读取 HTTP 监听端口与静态产物目录配置
	authController        *authcontroller.AuthController          `inject:""` //注册认证、GM 用户管理与审计日志路由
	cfgCenterController   *cfgcontroller.CfgCenterController      `inject:""` //注册配置中心命名空间、发布、历史、监听与导入导出路由
	etcdAdminController   *etcdcontroller.EtcdAdminController     `inject:""` //注册 etcd 可视化浏览与读写路由
	nodeStatusController  *nodecontroller.NodeStatusController    `inject:""` //注册全集群节点健康与 Actor 监控路由
	opsController         *opscontroller.OpsController            `inject:""` //注册逻辑时钟、KvK 赛程与联盟热备路由接口
	playerAdminController *playercontroller.PlayerAdminController   `inject:""` //注册跨服玩家查询与 GM 发奖路由
	sectorAdminController *sectorcontroller.SectorAdminController   `inject:""` //注册区服列表与状态开关管理路由
	mailTaskController    *mailcontroller.MailTaskController        `inject:""` //注册系统邮件调度任务 CRUD 与投递路由
	bulletinController    *bulletincontroller.BulletinController    `inject:""` //注册登录/滚屏公告管理与播报路由
	blockController       *blockcontroller.BlockController          `inject:""` //注册封号、禁言与历史封禁日志路由
	whitelistController   *whitelistcontroller.WhitelistController  `inject:""` //注册维护期放行白名单管理与反查路由

	httpServer *http.Server //Go 标准库 HTTP 服务器实例
}

/*
功能: Name 返回生命周期服务名称
*/
func (gatewayService *GatewayService) Name() string {
	return "InsightGatewayService"
}

/*
功能: Order 返回网关层启动优先级（最后启动、最先停止）
*/
func (gatewayService *GatewayService) Order() int {
	return di.OrderGateway
}

/*
功能: Init 装配全部 /api/admin/* 控制器路由、健康探针与 SPA 静态前端托管
*/
func (gatewayService *GatewayService) Init() error {
	serveMux := http.NewServeMux()
	serveMux.HandleFunc("/health", gatewayService.handleHealth)

	gatewayService.authController.RegisterRoutes(serveMux)
	gatewayService.cfgCenterController.RegisterRoutes(serveMux)
	gatewayService.etcdAdminController.RegisterRoutes(serveMux)
	gatewayService.nodeStatusController.RegisterRoutes(serveMux)
	gatewayService.opsController.RegisterRoutes(serveMux)
	gatewayService.playerAdminController.RegisterRoutes(serveMux)
	gatewayService.sectorAdminController.RegisterRoutes(serveMux)
	gatewayService.mailTaskController.RegisterRoutes(serveMux)
	gatewayService.bulletinController.RegisterRoutes(serveMux)
	gatewayService.blockController.RegisterRoutes(serveMux)
	gatewayService.whitelistController.RegisterRoutes(serveMux)

	staticHandler := NewAdminStaticHandler(gatewayService.appConfig.Insight.AdminDistDir)
	serveMux.Handle("/", staticHandler)

	gatewayService.httpServer = &http.Server{
		Addr:              fmt.Sprintf("0.0.0.0:%d", gatewayService.appConfig.Node.ListenHTTPPort()),
		Handler:           httputil.WithGlobalCORS(serveMux),
		ReadHeaderTimeout: 10 * time.Second,
	}
	return nil
}

/*
功能: Start 启动 Insight HTTP 监听
*/
func (gatewayService *GatewayService) Start() error {
	slog.Info("insight http server listening", "addr", gatewayService.httpServer.Addr)
	go func() {
		if err := gatewayService.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("insight http server exited unexpectedly", "error", err)
		}
	}()
	return nil
}

/*
功能: Stop 优雅关闭 Insight HTTP 服务
*/
func (gatewayService *GatewayService) Stop() error {
	if gatewayService.httpServer == nil {
		return nil
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return gatewayService.httpServer.Shutdown(shutdownCtx)
}

/*
功能: handleHealth 提供容器健康探针接口 /health
*/
func (gatewayService *GatewayService) handleHealth(responseWriter http.ResponseWriter, httpRequest *http.Request) {
	if httputil.ApplyCORS(responseWriter, httpRequest) {
		return
	}
	httputil.WriteSuccess(responseWriter, map[string]any{
		"status": "ok",
		"node":   "insight",
		"timeMs": time.Now().UnixMilli(),
	})
}
