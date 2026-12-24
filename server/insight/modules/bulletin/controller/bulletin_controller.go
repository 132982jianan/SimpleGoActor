package controller

import (
	"net/http"

	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/bulletin"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

/*
Insight 公告管理 HTTP 控制器，仅负责声明式路由注册
*/
type BulletinController struct {
	authService     *auth.AuthService         `inject:""` //校验运维后台 JWT 与操作员写权限
	bulletinService *bulletin.BulletinService `inject:""` //调度登录公告与滚屏公告 CRUD 及播报
}

/*
功能: RegisterRoutes 注册 /api/admin/bulletins/* 路由
*/
func (bulletinController *BulletinController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Admin -> Insight.BulletinService）分页查询登录公告与滚屏公告列表。
	serveMux.HandleFunc("GET /api/admin/bulletins", httputil.HandleAuthGet(bulletinController.authService, bulletinController.bulletinService.HandleListBulletins))

	//功能：（Operator -> Insight.BulletinService）发布新的登录公告或滚屏公告。
	serveMux.HandleFunc("POST /api/admin/bulletins", httputil.HandleWriteJSON(bulletinController.authService, bulletinController.bulletinService.HandleCreateBulletin))

	//功能：（Operator -> Insight.BulletinService）编辑已有公告的内容、生效时间或目标区服。
	serveMux.HandleFunc("PUT /api/admin/bulletins/{id}", httputil.HandleWriteJSON(bulletinController.authService, bulletinController.bulletinService.HandleUpdateBulletin))

	//功能：（Operator -> Insight.BulletinService）手动将指定公告立即下线。
	serveMux.HandleFunc("POST /api/admin/bulletins/{id}/offline", httputil.HandleWriteAction(bulletinController.authService, bulletinController.bulletinService.HandleOfflineBulletin))

	//功能：（Operator -> Insight.BulletinService）手动立即推送指定滚屏公告至目标服在线玩家。
	serveMux.HandleFunc("POST /api/admin/bulletins/{id}/broadcast", httputil.HandleWriteAction(bulletinController.authService, bulletinController.bulletinService.HandleBroadcastBulletin))

	//功能：（Operator -> Insight.BulletinService）删除指定公告记录。
	serveMux.HandleFunc("DELETE /api/admin/bulletins/{id}", httputil.HandleWriteAction(bulletinController.authService, bulletinController.bulletinService.HandleDeleteBulletin))
}
