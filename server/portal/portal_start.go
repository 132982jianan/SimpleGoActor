package portal

import (
	"simplegoactor/server/common/di"
	"simplegoactor/server/portal/modules/account"
	accountcontroller "simplegoactor/server/portal/modules/account/controller"
	accountmanager "simplegoactor/server/portal/modules/account/manager"
	"simplegoactor/server/portal/modules/bulletin"
	bulletincontroller "simplegoactor/server/portal/modules/bulletin/controller"
	bulletinmanager "simplegoactor/server/portal/modules/bulletin/manager"
	"simplegoactor/server/portal/modules/gateway"
	"simplegoactor/server/portal/modules/gm"
	gmcontroller "simplegoactor/server/portal/modules/gm/controller"
	gmmanager "simplegoactor/server/portal/modules/gm/manager"
	"simplegoactor/server/portal/modules/health"
	healthcontroller "simplegoactor/server/portal/modules/health/controller"
	healthmanager "simplegoactor/server/portal/modules/health/manager"
	"simplegoactor/server/portal/modules/sector"
	sectorcontroller "simplegoactor/server/portal/modules/sector/controller"
	sectormanager "simplegoactor/server/portal/modules/sector/manager"
)

/*
功能: Init 统一注册 Portal 入口服全部单例到 DI 容器
*/
func Init(container *di.Container) {
	container.Provide(
		////////// 健康探针领域（3）//////////
		&healthmanager.HealthManager{},       //聚合集群核心节点在线状态与权威逻辑时间
		&health.HealthService{},              //Portal 健康检查领域对外唯一服务入口
		&healthcontroller.HealthController{}, //提供 /health 健康探针声明式 HTTP 路由

		////////// 账号领域（3）//////////
		&accountmanager.AccountManager{},       //执行独立账号校验建档与中心服逻辑时钟同步
		&account.AccountService{},              //Portal 账号领域对外唯一服务入口
		&accountcontroller.AccountController{}, //提供 /api/account/login 声明式 HTTP 路由

		////////// 选服直连路由领域（3）//////////
		&sectormanager.SectorManager{},       //初始化默认 1~5 区服元数据并组装角色摘要与直连 WS 地址
		&sector.SectorService{},              //Portal 选服路由领域对外唯一服务入口
		&sectorcontroller.SectorController{}, //提供 /api/sectors 选服列表声明式 HTTP 路由

		////////// 公开公告查询领域（3）//////////
		&bulletinmanager.BulletinManager{},       //读取全局当前生效中的登录与滚屏公告列表
		&bulletin.BulletinService{},              //Portal 公告查询领域对外唯一服务入口
		&bulletincontroller.BulletinController{}, //提供 /api/bulletins 声明式 HTTP 路由

		////////// GM 调试与运维领域（3）//////////
		&gmmanager.GmManager{},       //执行时钟快进、KvK 阶段推进、GM 发奖与集群节点负载采集
		&gm.GmService{},              //Portal GM 调试领域对外唯一服务入口
		&gmcontroller.GmController{}, //提供 /api/gm/* 全部调试与运维声明式 HTTP 路由

		////////// Portal 入口服 HTTP 网关（1）//////////
		&gateway.GatewayService{}, //托管 Portal HTTP 服务监听、路由挂载与优雅停服
	)
}
