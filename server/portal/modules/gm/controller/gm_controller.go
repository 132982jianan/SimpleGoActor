package controller

import (
	"net/http"

	"simplegoactor/server/portal/modules/gateway/httputil"
	"simplegoactor/server/portal/modules/gm"
)

/*
Portal GM 调试接口 HTTP 控制器，仅负责声明式路由注册
*/
type GmController struct {
	gmService *gm.GmService `inject:""` //调度逻辑时钟快进、KvK 阶段推进、玩家发奖与集群状态查询业务
}

/*
功能: RegisterRoutes 注册全部 Portal GM 调试 HTTP 路由
*/
func (gmController *GmController) RegisterRoutes(serveMux *http.ServeMux) {
	//功能：（GM -> Portal.GmService）推进或重置全集群分布式逻辑时钟。
	serveMux.HandleFunc("/api/gm/clock/advance", httputil.HandlePost(gmController.gmService.HandleClockAdvance))

	//功能：（GM -> Portal.GmService）推进或切换当前 KvK 赛程阶段。
	serveMux.HandleFunc("/api/gm/kvk/advance", httputil.HandlePostOptional(gmController.gmService.HandleKvkAdvance))

	//功能：（GM -> Portal.GmService）给指定账号或玩家发放资源、道具、兵力与体力。
	serveMux.HandleFunc("/api/gm/player/grant", httputil.HandlePost(gmController.gmService.HandlePlayerGrant))

	//功能：（GM -> Portal.GmService）查询全集群各节点健康状态、大地图负载与 KvK 赛季摘要。
	serveMux.HandleFunc("/api/gm/cluster/status", httputil.HandleGet(gmController.gmService.HandleClusterStatus))

	//功能：（GM -> Portal.GmService）更新或清空联盟服热备路由覆写表（对齐 LF replace_server）。
	serveMux.HandleFunc("/api/gm/alliance/replace", httputil.HandlePostOptional(gmController.gmService.HandleAllianceReplace))
}
