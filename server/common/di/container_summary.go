package di

/*
DI 容器装配统计摘要，供节点启动看板与运维监控展示扫描/装配规模
*/
type ContainerSummary struct {
	Beans           int //已注册到 DI 容器的全部单例 Bean 总数
	Services        int //实现 lifecycle.IService 的受管生命周期服务数
	ActorHandlers   int //实现 ActorHandler 的 Actor 消息注册器数量
	GRPCServices    int //实现 GRPCRegistrar 的 gRPC 服务数量
	HTTPControllers int //实现 HTTPRouteRegistrar 的 HTTP 控制器数量
}
