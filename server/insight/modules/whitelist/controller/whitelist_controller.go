package controller

import (
	"net/http"

	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/whitelist"
)

/*
Insight 白名单管理 HTTP 控制器，仅负责声明式路由注册
*/
type WhitelistController struct {
	authService      *auth.AuthService           `inject:""` //校验运维后台 JWT 与操作员写权限
	whitelistService *whitelist.WhitelistService `inject:""` //调度维护期放行白名单 CRUD 与账号反查
}

/*
功能: RegisterRoutes 注册 /api/admin/whitelist/* 路由
*/
func (whitelistController *WhitelistController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Admin -> Insight.WhitelistService）分页查询账号与 IP 维护期白名单列表。
	serveMux.HandleFunc("GET /api/admin/whitelist", httputil.HandleAuthGet(whitelistController.authService, whitelistController.whitelistService.HandleListWhitelist))

	//功能：（Admin -> Insight.WhitelistService）按账号名或角色 ID 反查真实账号及其角色列表。
	serveMux.HandleFunc("GET /api/admin/whitelist/resolve", httputil.HandleAuthGet(whitelistController.authService, whitelistController.whitelistService.HandleResolveAccount))

	//功能：（Operator -> Insight.WhitelistService）新增账号或 IP 白名单记录。
	serveMux.HandleFunc("POST /api/admin/whitelist", httputil.HandleWriteJSON(whitelistController.authService, whitelistController.whitelistService.HandleCreateWhitelist))

	//功能：（Operator -> Insight.WhitelistService）编辑指定白名单的备注、启用状态与有效期。
	serveMux.HandleFunc("PUT /api/admin/whitelist/{id}", httputil.HandleWriteJSON(whitelistController.authService, whitelistController.whitelistService.HandleUpdateWhitelist))

	//功能：（Operator -> Insight.WhitelistService）删除指定白名单记录。
	serveMux.HandleFunc("DELETE /api/admin/whitelist/{id}", httputil.HandleWriteAction(whitelistController.authService, whitelistController.whitelistService.HandleDeleteWhitelist))
}
