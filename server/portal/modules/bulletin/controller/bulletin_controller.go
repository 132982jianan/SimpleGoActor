package controller

import (
	"net/http"
	"strconv"
	"strings"

	"simplegoactor/server/portal/modules/bulletin"
	"simplegoactor/server/portal/modules/gateway/httputil"
)

/*
Portal 公开公告 HTTP 控制器，供客户端登录页拉取生效中的登录/滚屏公告
*/
type BulletinController struct {
	bulletinService *bulletin.BulletinService `inject:""` //拉取当前生效中的登录或滚屏公告列表
}

/*
功能: RegisterRoutes 注册 /api/bulletins 公开公告查询路由
*/
func (bulletinController *BulletinController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Client -> Portal.BulletinService）查询当前生效中的登录公告或滚屏公告列表。
	serveMux.HandleFunc("/api/bulletins", httputil.WithCORS(bulletinController.handleGetBulletins))
}

/*
功能: handleGetBulletins 解析可选 type 与 sectorId 查询参数并返回生效中公告
*/
func (bulletinController *BulletinController) handleGetBulletins(responseWriter http.ResponseWriter, httpRequest *http.Request) {
	if httpRequest.Method != http.MethodGet {
		httputil.WriteError(responseWriter, http.StatusMethodNotAllowed, "仅支持 GET 请求")
		return
	}
	bulletinType := parseOptionalInt32(httpRequest.URL.Query().Get("type"))
	sectorID := parseOptionalInt32(httpRequest.URL.Query().Get("sectorId"))
	httputil.WriteJSON(responseWriter, http.StatusOK, bulletinController.bulletinService.HandleGetActiveBulletins(bulletinType, sectorID))
}

/*
功能: parseOptionalInt32 安全解析可选的 int32 查询参数
*/
func parseOptionalInt32(rawValue string) int32 {
	trimmed := strings.TrimSpace(rawValue)
	if trimmed == "" {
		return 0
	}
	parsed, err := strconv.ParseInt(trimmed, 10, 32)
	if err != nil {
		return 0
	}
	return int32(parsed)
}
