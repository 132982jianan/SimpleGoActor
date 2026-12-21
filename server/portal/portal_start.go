package portal

import (
	"simplegoactor/server/common/di"
	"simplegoactor/server/portal/modules/gateway"
	"simplegoactor/server/portal/modules/gateway/controller"
)

/*
功能: Init 统一注册 Portal 入口服全部单例到 DI 容器
*/
func Init(container *di.Container) {
	container.Provide(
		////////// Portal 入口服网关与路由（2）//////////
		&controller.GameController{}, //处理选服直连路由 /api/sectors 与 GM 调试 HTTP 接口
		&gateway.GatewayService{},    //启动并托管 Portal HTTP 服务、CORS 与优雅停服
	)
}
