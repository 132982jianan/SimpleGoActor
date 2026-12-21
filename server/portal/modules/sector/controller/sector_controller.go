package controller

import (
	"net/http"

	"simplegoactor/server/portal/modules/gateway/httputil"
	"simplegoactor/server/portal/modules/sector"
)

/*
Portal 选服列表 HTTP 控制器，仅负责路由注册与请求参数提取
*/
type SectorController struct {
	sectorService *sector.SectorService `inject:""` //查询常规区服列表、账号角色状态与直连网关地址
}

/*
功能: RegisterRoutes 注册选服列表 HTTP 路由
*/
func (sectorController *SectorController) RegisterRoutes(serveMux *http.ServeMux) {
	serveMux.HandleFunc("/api/sectors", httputil.WithCORS(sectorController.handleGetSectors))
}

/*
功能: handleGetSectors 处理 GET /api/sectors?account=xxx 选服列表查询请求
*/
func (sectorController *SectorController) handleGetSectors(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		httputil.WriteError(writer, http.StatusMethodNotAllowed, "仅支持 GET 请求")
		return
	}
	accountName := request.URL.Query().Get("account")
	httputil.WriteJSON(writer, http.StatusOK, sectorController.sectorService.HandleGetSectors(accountName))
}
