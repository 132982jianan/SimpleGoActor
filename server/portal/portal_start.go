package portal

import (
	"simplegoactor/server/common"
	"simplegoactor/server/portal/modules/gateway"
)

// PortalStart Portal 入口服唯一模块启动入口
type PortalStart struct {
	Common         *common.CommonStart
	GatewayService *gateway.GatewayService
}

// NewPortalStart 组装 Portal 节点全部依赖并接入统一 Lifecycle
func NewPortalStart(commonStart *common.CommonStart) *PortalStart {
	gatewayService := gateway.NewGatewayService(
		commonStart.Config.Node.ListenHTTPPort(),
		commonStart.Cluster,
	)
	commonStart.Lifecycle.Register(gatewayService)

	return &PortalStart{
		Common:         commonStart,
		GatewayService: gatewayService,
	}
}
