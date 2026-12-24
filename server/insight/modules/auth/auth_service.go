package auth

import (
	"simplegoactor/server/common/di"
	"simplegoactor/server/insight/modules/auth/manager"
	"simplegoactor/server/insight/modules/auth/model"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

/*
Insight GM 认证、账号管理与审计日志领域对外唯一服务入口
*/
type AuthService struct {
	gmAuthManager  *manager.GmAuthManager  `inject:""` //处理默认超管引导、JWT 登录鉴权、改密与 GM 用户管理
	gmAuditManager *manager.GmAuditManager `inject:""` //处理 GM 关键操作审计日志持久化与条件分页查询
}

/*
功能: Name 返回生命周期服务名称
*/
func (authService *AuthService) Name() string {
	return "InsightAuthService"
}

/*
功能: Order 返回服务启动优先级（在 MongoDB 之后、HTTP 网关之前引导默认超管账号）
*/
func (authService *AuthService) Order() int {
	return di.OrderDefault
}

/*
功能: Init 在服务启动前确保默认超级管理员 admin 已存在
*/
func (authService *AuthService) Init() error {
	return authService.gmAuthManager.BootstrapAdmin()
}

/*
功能: Start 认证服务无常驻后台协程
*/
func (authService *AuthService) Start() error {
	return nil
}

/*
功能: Stop 认证服务优雅退出
*/
func (authService *AuthService) Stop() error {
	return nil
}

/*
功能: Authenticate 校验 Bearer Token 并返回认证主体
*/
func (authService *AuthService) Authenticate(bearerToken string) (*httputil.AdminPrincipal, error) {
	return authService.gmAuthManager.Authenticate(bearerToken)
}

/*
功能: RecordAuditLog 记录一次运维操作审计日志
*/
func (authService *AuthService) RecordAuditLog(
	operator string,
	module string,
	action string,
	target string,
	requestSummary string,
	success bool,
	message string,
	remoteIP string,
) {
	authService.gmAuditManager.RecordAuditLog(operator, module, action, target, requestSummary, success, message, remoteIP)
}

/*
功能: HandleLogin 执行 GM 登录认证与令牌签发
*/
func (authService *AuthService) HandleLogin(adminContext *httputil.AdminContext, loginRequest *model.LoginRequest) (*model.LoginResponse, error) {
	return authService.gmAuthManager.HandleLogin(loginRequest, adminContext.RemoteIP)
}

/*
功能: HandleLogout 注销当前登录会话
*/
func (authService *AuthService) HandleLogout(adminContext *httputil.AdminContext) (any, error) {
	return nil, authService.gmAuthManager.HandleLogout(adminContext.Principal, adminContext.RemoteIP)
}

/*
功能: HandleGetMe 返回当前登录账号详情
*/
func (authService *AuthService) HandleGetMe(adminContext *httputil.AdminContext) (*model.GmUserView, error) {
	return authService.gmAuthManager.HandleGetMe(adminContext.Principal)
}

/*
功能: HandleChangePassword 修改当前登录账号密码并使旧会话失效
*/
func (authService *AuthService) HandleChangePassword(
	adminContext *httputil.AdminContext,
	changePasswordRequest *model.ChangePasswordRequest,
) (any, error) {
	return nil, authService.gmAuthManager.HandleChangePassword(adminContext.Principal, changePasswordRequest, adminContext.RemoteIP)
}

/*
功能: HandleListUsers 查询全部 GM 账号列表
*/
func (authService *AuthService) HandleListUsers(_ *httputil.AdminContext) ([]model.GmUserView, error) {
	return authService.gmAuthManager.HandleListUsers()
}

/*
功能: HandleCreateUser 创建新的 GM 账号
*/
func (authService *AuthService) HandleCreateUser(
	adminContext *httputil.AdminContext,
	createRequest *model.CreateGmUserRequest,
) (*model.GmUserView, error) {
	return authService.gmAuthManager.HandleCreateUser(adminContext.Principal, createRequest, adminContext.RemoteIP)
}

/*
功能: HandleResetPassword 重置指定 GM 账号密码
*/
func (authService *AuthService) HandleResetPassword(
	adminContext *httputil.AdminContext,
	resetRequest *model.ResetPasswordRequest,
) (any, error) {
	return nil, authService.gmAuthManager.HandleResetPassword(adminContext.Principal, resetRequest, adminContext.RemoteIP)
}

/*
功能: HandleDeleteUser 删除指定 GM 账号
*/
func (authService *AuthService) HandleDeleteUser(adminContext *httputil.AdminContext) (any, error) {
	return nil, authService.gmAuthManager.HandleDeleteUser(adminContext.Principal, adminContext.PathParam("username"), adminContext.RemoteIP)
}

/*
功能: HandleQueryAuditLogs 分页查询操作审计日志
*/
func (authService *AuthService) HandleQueryAuditLogs(adminContext *httputil.AdminContext) (*model.AuditLogPageResponse, error) {
	return authService.gmAuditManager.HandleQueryAuditLogs(model.AuditLogQuery{
		Operator: adminContext.Query("operator"),
		Module:   adminContext.Query("module"),
		Action:   adminContext.Query("action"),
		Keyword:  adminContext.Query("keyword"),
		Page:     adminContext.QueryInt("page", 1),
		PageSize: adminContext.QueryInt("pageSize", 20),
	})
}
