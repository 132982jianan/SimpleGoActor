package controller

import (
	"net/http"

	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

/*
Insight GM 认证、用户管理与审计日志 HTTP 控制器，仅负责声明式路由注册
*/
type AuthController struct {
	authService *auth.AuthService `inject:""` //调度 GM 登录、会话鉴权、账号管理与审计日志查询
}

/*
功能: RegisterRoutes 注册认证、GM 用户与审计日志全部 HTTP 路由
*/
func (authController *AuthController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Admin -> Insight.AuthService）GM 登录鉴权并签发 JWT 令牌。
	serveMux.HandleFunc("POST /api/admin/auth/login", httputil.HandlePublicPost(authController.authService.HandleLogin))

	//功能：（Admin -> Insight.AuthService）注销当前登录会话。
	serveMux.HandleFunc("POST /api/admin/auth/logout", httputil.HandleAuthPostEmpty(authController.authService, authController.authService.HandleLogout))

	//功能：（Admin -> Insight.AuthService）获取当前登录 GM 账号信息与角色。
	serveMux.HandleFunc("GET /api/admin/auth/me", httputil.HandleAuthGet(authController.authService, authController.authService.HandleGetMe))

	//功能：（Admin -> Insight.AuthService）修改当前 GM 账号密码并吊销旧会话。
	serveMux.HandleFunc("POST /api/admin/auth/change-password", httputil.HandleAuthPost(authController.authService, authController.authService.HandleChangePassword))

	//功能：（SuperAdmin -> Insight.AuthService）查询全部 GM 账号列表。
	serveMux.HandleFunc("GET /api/admin/users", httputil.HandleSuperAdminAction(authController.authService, authController.authService.HandleListUsers))

	//功能：（SuperAdmin -> Insight.AuthService）创建新的 GM 账号。
	serveMux.HandleFunc("POST /api/admin/users", httputil.HandleSuperAdminJSON(authController.authService, authController.authService.HandleCreateUser))

	//功能：（SuperAdmin -> Insight.AuthService）重置指定 GM 账号密码。
	serveMux.HandleFunc("POST /api/admin/users/reset-password", httputil.HandleSuperAdminJSON(authController.authService, authController.authService.HandleResetPassword))

	//功能：（SuperAdmin -> Insight.AuthService）按用户名删除指定 GM 账号。
	serveMux.HandleFunc("DELETE /api/admin/users/{username}", httputil.HandleSuperAdminAction(authController.authService, authController.authService.HandleDeleteUser))

	//功能：（Admin -> Insight.AuthService）分页检索 GM 后台操作审计日志。
	serveMux.HandleFunc("GET /api/admin/audit/logs", httputil.HandleAuthGet(authController.authService, authController.authService.HandleQueryAuditLogs))
}
