package controller

import (
	"net/http"

	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/player"
)

/*
Insight 跨服玩家查询与发奖 HTTP 控制器，仅负责声明式路由注册
*/
type PlayerAdminController struct {
	authService        *auth.AuthService          `inject:""` //校验运维后台 JWT 与角色权限
	playerAdminService *player.PlayerAdminService `inject:""` //调度跨服玩家检索与 GM 发奖
}

/*
功能: RegisterRoutes 注册 /api/admin/players 与 /api/admin/players/grant 路由
*/
func (playerAdminController *PlayerAdminController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Admin -> Insight.PlayerAdminService）按账号/玩家ID/区服号跨服查询玩家实时摘要。
	serveMux.HandleFunc("GET /api/admin/players", httputil.HandleAuthGet(playerAdminController.authService, playerAdminController.playerAdminService.HandleSearchPlayers))

	//功能：（Operator -> Insight.PlayerAdminService）向指定玩家发放资源、道具、兵力与体力。
	serveMux.HandleFunc("POST /api/admin/players/grant", httputil.HandleWriteJSON(playerAdminController.authService, playerAdminController.playerAdminService.HandleGrantPlayer))
}
