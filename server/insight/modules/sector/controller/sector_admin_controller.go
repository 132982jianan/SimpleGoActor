package controller

import (
	"net/http"

	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/sector"
)

/*
Insight 区服状态管理 HTTP 控制器，仅负责声明式路由注册
*/
type SectorAdminController struct {
	authService        *auth.AuthService          `inject:""` //校验运维后台 JWT 与角色写权限
	sectorAdminService *sector.SectorAdminService `inject:""` //调度区服列表查询与状态开关修改
}

/*
功能: RegisterRoutes 注册 /api/admin/sectors 与 /api/admin/sectors/{serverId}/status 路由
*/
func (sectorAdminController *SectorAdminController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Admin -> Insight.SectorAdminService）查询全部区服元数据与节点健康状态。
	serveMux.HandleFunc("GET /api/admin/sectors", httputil.HandleAuthGet(sectorAdminController.authService, sectorAdminController.sectorAdminService.HandleListSectors))

	//功能：（Operator -> Insight.SectorAdminService）修改指定区服状态、名称或迁入开关。
	serveMux.HandleFunc("PUT /api/admin/sectors/{serverId}/status", httputil.HandleWriteJSON(sectorAdminController.authService, sectorAdminController.sectorAdminService.HandleUpdateSectorStatus))
}
