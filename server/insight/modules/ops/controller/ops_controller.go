package controller

import (
	"net/http"

	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/ops"
)

/*
全集群逻辑时钟、KvK 赛程与联盟热备路由 HTTP 控制器，仅负责声明式路由注册
*/
type OpsController struct {
	authService *auth.AuthService `inject:""` //校验运维后台 JWT 与角色权限
	opsService  *ops.OpsService   `inject:""` //调度逻辑时钟、KvK 赛程与联盟热备路由业务
}

/*
功能: RegisterRoutes 注册逻辑时钟、KvK 赛程与联盟热备路由全部 HTTP 路由
*/
func (opsController *OpsController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Admin -> Insight.OpsService）查询当前全集群逻辑时钟状态。
	serveMux.HandleFunc("GET /api/admin/clock", httputil.HandleAuthGet(opsController.authService, opsController.opsService.HandleGetClock))

	//功能：（Operator -> Insight.OpsService）推进或重置全集群分布式逻辑时钟。
	serveMux.HandleFunc("POST /api/admin/clock/advance", httputil.HandleWriteJSON(opsController.authService, opsController.opsService.HandleAdvanceClock))

	//功能：（Admin -> Insight.OpsService）查询当前 KvK 赛季阶段与倒计时。
	serveMux.HandleFunc("GET /api/admin/kvk", httputil.HandleAuthGet(opsController.authService, opsController.opsService.HandleGetKvk))

	//功能：（Operator -> Insight.OpsService）推进或切换当前 KvK 赛程阶段。
	serveMux.HandleFunc("POST /api/admin/kvk/advance", httputil.HandleWriteOptionalJSON(opsController.authService, opsController.opsService.HandleAdvanceKvk))

	//功能：（Admin -> Insight.OpsService）查询联盟服固定槽位路由表与在线联盟节点。
	serveMux.HandleFunc("GET /api/admin/alliance/routing", httputil.HandleAuthGet(opsController.authService, opsController.opsService.HandleGetAllianceRouting))

	//功能：（Operator -> Insight.OpsService）更新或清空联盟服热备覆写表（replace_server）。
	serveMux.HandleFunc("POST /api/admin/alliance/replace", httputil.HandleWriteOptionalJSON(opsController.authService, opsController.opsService.HandleUpdateAllianceReplace))
}
