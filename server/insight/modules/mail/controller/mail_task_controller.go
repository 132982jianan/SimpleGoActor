package controller

import (
	"net/http"

	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/mail"
)

/*
Insight 系统邮件调度 HTTP 控制器，仅负责声明式路由注册
*/
type MailTaskController struct {
	authService     *auth.AuthService     `inject:""` //校验运维后台 JWT 与操作员写权限
	mailTaskService *mail.MailTaskService `inject:""` //调度系统邮件任务 CRUD、立即发送与道具表查询
}

/*
功能: RegisterRoutes 注册 /api/admin/mail/* 路由
*/
func (mailTaskController *MailTaskController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Admin -> Insight.MailTaskService）获取 Luban 道具清单供前端邮件附件选择。
	serveMux.HandleFunc("GET /api/admin/mail/items", httputil.HandleAuthGet(mailTaskController.authService, mailTaskController.mailTaskService.HandleListItemOptions))

	//功能：（Admin -> Insight.MailTaskService）分页查询系统邮件调度任务列表。
	serveMux.HandleFunc("GET /api/admin/mail/tasks", httputil.HandleAuthGet(mailTaskController.authService, mailTaskController.mailTaskService.HandleListTasks))

	//功能：（Operator -> Insight.MailTaskService）创建系统邮件调度任务（支持定时或立即发送）。
	serveMux.HandleFunc("POST /api/admin/mail/tasks", httputil.HandleWriteJSON(mailTaskController.authService, mailTaskController.mailTaskService.HandleCreateTask))

	//功能：（Operator -> Insight.MailTaskService）编辑待发送状态的系统邮件任务。
	serveMux.HandleFunc("PUT /api/admin/mail/tasks/{id}", httputil.HandleWriteJSON(mailTaskController.authService, mailTaskController.mailTaskService.HandleUpdateTask))

	//功能：（Operator -> Insight.MailTaskService）手动立即执行指定待发送邮件任务。
	serveMux.HandleFunc("POST /api/admin/mail/tasks/{id}/dispatch", httputil.HandleWriteAction(mailTaskController.authService, mailTaskController.mailTaskService.HandleDispatchTaskNow))

	//功能：（Operator -> Insight.MailTaskService）软删除待发送状态的邮件任务。
	serveMux.HandleFunc("DELETE /api/admin/mail/tasks/{id}", httputil.HandleWriteAction(mailTaskController.authService, mailTaskController.mailTaskService.HandleDeleteTask))
}
