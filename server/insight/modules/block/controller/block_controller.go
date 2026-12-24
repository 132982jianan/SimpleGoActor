package controller

import (
	"net/http"

	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/block"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

/*
Insight 封禁与禁言管理 HTTP 控制器，仅负责声明式路由注册
*/
type BlockController struct {
	authService  *auth.AuthService   `inject:""` //校验运维后台 JWT 与操作员写权限
	blockService *block.BlockService `inject:""` //调度封号、禁言、解封与历史日志查询
}

/*
功能: RegisterRoutes 注册 /api/admin/blocks/* 路由
*/
func (blockController *BlockController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（Admin -> Insight.BlockService）分页查询当前生效中的封号与禁言列表。
	serveMux.HandleFunc("GET /api/admin/blocks", httputil.HandleAuthGet(blockController.authService, blockController.blockService.HandleListActiveBlocks))

	//功能：（Admin -> Insight.BlockService）分页查询全量历史封禁与解封操作记录。
	serveMux.HandleFunc("GET /api/admin/blocks/logs", httputil.HandleAuthGet(blockController.authService, blockController.blockService.HandleListBlockLogs))

	//功能：（Operator -> Insight.BlockService）新增封号或禁言记录，命中在线玩家时立即踢下线。
	serveMux.HandleFunc("POST /api/admin/blocks", httputil.HandleWriteJSON(blockController.authService, blockController.blockService.HandleCreateBlock))

	//功能：（Operator -> Insight.BlockService）解除指定封号或禁言记录。
	serveMux.HandleFunc("POST /api/admin/blocks/{id}/remove", httputil.HandleWriteOptionalJSON(blockController.authService, blockController.blockService.HandleRemoveBlock))
}
