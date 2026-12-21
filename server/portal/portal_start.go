package portal

import (
	"simplegoactor/server/common/di"
	"simplegoactor/server/portal/modules/gateway"
	"simplegoactor/server/portal/modules/gateway/controller"
)

/*
功能: RegisterPortal 统一注册 Portal 入口服全部单例到 DI 容器
*/
func RegisterPortal(container *di.Container) {
	container.Provide(
		&controller.GameController{},
		&gateway.GatewayService{},
	)
}
