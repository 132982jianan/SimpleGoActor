package controller

import (
	"encoding/json"
	"net/http"

	"simplegoactor/server/portal/modules/account"
	"simplegoactor/server/portal/modules/account/model"
	"simplegoactor/server/portal/modules/gateway/httputil"
)

/*
Portal 账号与健康检查 HTTP 控制器，仅负责路由注册与参数编解码
*/
type AccountController struct {
	accountService *account.AccountService `inject:""` //处理健康检查与独立账号登录认证业务
}

/*
功能: RegisterRoutes 注册健康探针与账号登录 HTTP 路由
*/
func (accountController *AccountController) RegisterRoutes(serveMux *http.ServeMux) {
	serveMux.HandleFunc("/health", httputil.WithCORS(accountController.handleHealth))
	serveMux.HandleFunc("/api/account/login", httputil.WithCORS(accountController.handleAccountLogin))
}

/*
功能: handleHealth 处理 GET /health 健康探针请求
*/
func (accountController *AccountController) handleHealth(writer http.ResponseWriter, _ *http.Request) {
	httputil.WriteJSON(writer, http.StatusOK, accountController.accountService.HandleHealth())
}

/*
功能: handleAccountLogin 处理 POST /api/account/login 账号登录校验请求
*/
func (accountController *AccountController) handleAccountLogin(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		httputil.WriteError(writer, http.StatusMethodNotAllowed, "仅支持 POST 请求")
		return
	}
	var loginRequest model.AccountLoginRequest
	if err := json.NewDecoder(request.Body).Decode(&loginRequest); err != nil {
		httputil.WriteError(writer, http.StatusBadRequest, "JSON 参数解析失败")
		return
	}
	loginResponse, err := accountController.accountService.HandleAccountLogin(loginRequest.Account)
	if err != nil {
		httputil.WriteError(writer, http.StatusBadRequest, err.Error())
		return
	}
	httputil.WriteJSON(writer, http.StatusOK, loginResponse)
}
