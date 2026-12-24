package etcd

import "simplegoactor/server/common/di"

/*
etcd 节点健康租约注册服务（Order=80：业务模块全部就绪后再注册对外健康租约，优雅停服时优先摘流）
*/
type EtcdRegisterService struct {
	etcdService *EtcdService `inject:""` //复用已连接的 etcd 客户端执行租约申请、续约与停服摘流
}

/*
功能: Name 返回服务名称
*/
func (etcdRegisterService *EtcdRegisterService) Name() string {
	return "EtcdRegisterService"
}

/*
功能: Order 返回服务注册优先级（Order=80，在业务模块之后注册、网关之前就绪）
*/
func (etcdRegisterService *EtcdRegisterService) Order() int {
	return di.OrderEtcdRegister
}

/*
功能: Init 刷新合并完配置中心 net.yml 后的节点对外端口元数据
*/
func (etcdRegisterService *EtcdRegisterService) Init() error {
	return etcdRegisterService.etcdService.RefreshSelfInfo()
}

/*
功能: Start 申请 TTL 租约并将本节点正式注册至 etcd 服务发现目录
*/
func (etcdRegisterService *EtcdRegisterService) Start() error {
	return etcdRegisterService.etcdService.RegisterSelf()
}

/*
功能: Stop 优雅停服阶段优先撤销本节点健康租约完成流量摘除
*/
func (etcdRegisterService *EtcdRegisterService) Stop() error {
	return etcdRegisterService.etcdService.UnregisterSelf()
}
