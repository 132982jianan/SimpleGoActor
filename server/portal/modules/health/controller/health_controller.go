package controller

import (
	"net/http"

	"simplegoactor/server/portal/modules/gateway/httputil"
	"simplegoactor/server/portal/modules/health"
)

/*
Portal 健康探针 HTTP 控制器，仅负责声明式路由注册
*/
type HealthController struct {
	healthService *health.HealthService `inject:""` //提供健康探针与集群核心节点就绪状态查询服务
}

/*
功能: RegisterRoutes 注册健康探针 HTTP 路由
*/
func (healthController *HealthController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Probe / Client -> Portal.HealthService）返回 Portal 节点存活状态、集群就绪标记与逻辑时间。
	serveMux.HandleFunc("/health", httputil.HandleGet(healthController.healthService.HandleHealth))
}
