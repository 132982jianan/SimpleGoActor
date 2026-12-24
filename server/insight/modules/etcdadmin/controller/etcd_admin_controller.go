package controller

import (
	"net/http"

	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/etcdadmin"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

/*
etcd 可视化管理 HTTP 控制器，仅负责声明式路由注册
*/
type EtcdAdminController struct {
	authService      *auth.AuthService           `inject:""` //校验运维后台 JWT 与数据库会话有效性
	etcdAdminService *etcdadmin.EtcdAdminService `inject:""` //调度 etcd 状态、树形浏览、单键详情与增改删业务
}

/*
功能: RegisterRoutes 注册全部 /api/admin/etcd/* HTTP 路由
*/
func (etcdAdminController *EtcdAdminController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Admin -> Insight.EtcdAdminService）查询目标 etcd 端点版本、成员名与存储大小。
	serveMux.HandleFunc("GET /api/admin/etcd/status", httputil.HandleAuthGet(etcdAdminController.authService, etcdAdminController.etcdAdminService.HandleGetStatus))

	//功能：（Admin -> Insight.EtcdAdminService）按前缀与视图模式查询 etcd 目录树或平铺键清单。
	serveMux.HandleFunc("GET /api/admin/etcd/tree", httputil.HandleAuthGet(etcdAdminController.authService, etcdAdminController.etcdAdminService.HandleGetTree))

	//功能：（Admin -> Insight.EtcdAdminService）读取单个 etcd Key 的完整值、版本号与 TTL。
	serveMux.HandleFunc("GET /api/admin/etcd/key", httputil.HandleAuthGet(etcdAdminController.authService, etcdAdminController.etcdAdminService.HandleGetKey))

	//功能：（Operator -> Insight.EtcdAdminService）写入或更新 etcd Key（含可选租约 TTL 与危险路径确认）。
	serveMux.HandleFunc("POST /api/admin/etcd/key", httputil.HandleWriteJSON(etcdAdminController.authService, etcdAdminController.etcdAdminService.HandlePutKey))

	//功能：（Operator -> Insight.EtcdAdminService）删除单个 etcd Key 或按前缀递归删除子树。
	serveMux.HandleFunc("DELETE /api/admin/etcd/key", httputil.HandleWriteJSON(etcdAdminController.authService, etcdAdminController.etcdAdminService.HandleDeleteKey))
}
