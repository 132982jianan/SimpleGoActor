package controller

import (
	"net/http"

	"simplegoactor/server/portal/modules/account"
	"simplegoactor/server/portal/modules/gateway/httputil"
)

/*
Portal 账号 HTTP 控制器，仅负责声明式路由注册
*/
type AccountController struct {
	accountService *account.AccountService `inject:""` //处理独立账号登录校验与全局账号初始化业务
}

/*
功能: RegisterRoutes 注册账号领域 HTTP 路由
*/
func (accountController *AccountController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Client -> Portal.AccountService）处理独立账号登录校验、新账号建档与逻辑时钟同步。
	serveMux.HandleFunc("/api/account/login", httputil.HandlePost(accountController.accountService.HandleAccountLogin))
}
