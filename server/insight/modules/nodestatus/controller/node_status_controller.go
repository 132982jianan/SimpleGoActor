package controller

import (
	"net/http"

	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/nodestatus"
)

/*
集群节点监控与 Actor 统计 HTTP 控制器，仅负责声明式路由注册
*/
type NodeStatusController struct {
	authService       *auth.AuthService             `inject:""` //校验运维后台 JWT 与数据库会话
	nodeStatusService *nodestatus.NodeStatusService `inject:""` //调度节点健康总览与单节点 Actor 指标采集
}

/*
功能: RegisterRoutes 注册 /api/admin/nodes 与 /api/admin/nodes/{kind}/{routingId}/actors 路由
*/
func (nodeStatusController *NodeStatusController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Admin -> Insight.NodeStatusService）获取全集群 5 类在线节点健康与资源统计。
	serveMux.HandleFunc("GET /api/admin/nodes", httputil.HandleAuthGet(nodeStatusController.authService, nodeStatusController.nodeStatusService.HandleListNodes))

	//功能：（Admin -> Insight.NodeStatusService）查询指定节点的 ActorGroup 邮箱与耗时明细。
	serveMux.HandleFunc("GET /api/admin/nodes/{kind}/{routingId}/actors", httputil.HandleAuthGet(nodeStatusController.authService, nodeStatusController.nodeStatusService.HandleGetNodeActors))
}
