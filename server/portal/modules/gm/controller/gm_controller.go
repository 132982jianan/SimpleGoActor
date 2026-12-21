package controller

import (
	"encoding/json"
	"net/http"

	"simplegoactor/server/portal/modules/gateway/httputil"
	"simplegoactor/server/portal/modules/gm"
	"simplegoactor/server/portal/modules/gm/model"
)

/*
Portal GM 调试接口 HTTP 控制器，仅负责路由注册与参数编解码
*/
type GmController struct {
	gmService *gm.GmService `inject:""` //调度逻辑时钟快进、KvK 阶段推进、玩家发奖与集群状态查询业务
}

/*
功能: RegisterRoutes 注册全部 Portal GM 调试 HTTP 路由
*/
func (gmController *GmController) RegisterRoutes(serveMux *http.ServeMux) {
	serveMux.HandleFunc("/api/gm/clock/advance", httputil.WithCORS(gmController.handleClockAdvance))
	serveMux.HandleFunc("/api/gm/kvk/advance", httputil.WithCORS(gmController.handleKvkAdvance))
	serveMux.HandleFunc("/api/gm/player/grant", httputil.WithCORS(gmController.handlePlayerGrant))
	serveMux.HandleFunc("/api/gm/cluster/status", httputil.WithCORS(gmController.handleClusterStatus))
}

/*
功能: handleClockAdvance 处理 POST /api/gm/clock/advance 全集群逻辑时钟快进或重置请求
*/
func (gmController *GmController) handleClockAdvance(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		httputil.WriteError(writer, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var clockRequest model.GmClockAdvanceRequest
	if err := json.NewDecoder(request.Body).Decode(&clockRequest); err != nil {
		httputil.WriteError(writer, http.StatusBadRequest, "JSON 参数解析失败")
		return
	}
	clockResponse, err := gmController.gmService.HandleClockAdvance(&clockRequest)
	if err != nil {
		httputil.WriteError(writer, http.StatusServiceUnavailable, err.Error())
		return
	}
	httputil.WriteJSON(writer, http.StatusOK, clockResponse)
}

/*
功能: handleKvkAdvance 处理 POST /api/gm/kvk/advance KvK 赛程阶段推进请求
*/
func (gmController *GmController) handleKvkAdvance(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		httputil.WriteError(writer, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var kvkRequest model.GmKvkAdvanceRequest
	_ = json.NewDecoder(request.Body).Decode(&kvkRequest)
	kvkResponse, err := gmController.gmService.HandleKvkAdvance(&kvkRequest)
	if err != nil {
		httputil.WriteError(writer, http.StatusServiceUnavailable, err.Error())
		return
	}
	httputil.WriteJSON(writer, http.StatusOK, kvkResponse)
}

/*
功能: handlePlayerGrant 处理 POST /api/gm/player/grant 玩家发奖请求
*/
func (gmController *GmController) handlePlayerGrant(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		httputil.WriteError(writer, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var grantRequest model.GmPlayerGrantRequest
	if err := json.NewDecoder(request.Body).Decode(&grantRequest); err != nil {
		httputil.WriteError(writer, http.StatusBadRequest, "JSON 参数解析失败")
		return
	}
	grantResponse, err := gmController.gmService.HandlePlayerGrant(&grantRequest)
	if err != nil {
		httputil.WriteError(writer, http.StatusServiceUnavailable, err.Error())
		return
	}
	httputil.WriteJSON(writer, http.StatusOK, grantResponse)
}

/*
功能: handleClusterStatus 处理 GET /api/gm/cluster/status 集群健康状态与大地图负载查询请求
*/
func (gmController *GmController) handleClusterStatus(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		httputil.WriteError(writer, http.StatusMethodNotAllowed, "仅支持 GET 请求")
		return
	}
	httputil.WriteJSON(writer, http.StatusOK, gmController.gmService.HandleClusterStatus())
}
