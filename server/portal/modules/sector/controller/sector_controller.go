package controller

import (
	"net/http"

	"simplegoactor/server/portal/modules/gateway/httputil"
	"simplegoactor/server/portal/modules/sector"
)

/*
Portal 选服列表 HTTP 控制器，仅负责声明式路由注册
*/
type SectorController struct {
	sectorService *sector.SectorService `inject:""` //查询常规区服列表、账号角色状态与直连网关地址
}

/*
功能: RegisterRoutes 注册选服列表 HTTP 路由
*/
func (sectorController *SectorController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Client -> Portal.SectorService）查询指定账号在各常规服的角色摘要与直连 WS 地址。
	serveMux.HandleFunc("/api/sectors", httputil.HandleGetQuery("account", sectorController.sectorService.HandleGetSectors))
}
