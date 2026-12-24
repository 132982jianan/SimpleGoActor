package insight

import (
	"simplegoactor/server/common/di"
	"simplegoactor/server/insight/modules/auth"
	authcontroller "simplegoactor/server/insight/modules/auth/controller"
	authmanager "simplegoactor/server/insight/modules/auth/manager"
	"simplegoactor/server/insight/modules/block"
	blockcontroller "simplegoactor/server/insight/modules/block/controller"
	blockmanager "simplegoactor/server/insight/modules/block/manager"
	"simplegoactor/server/insight/modules/bulletin"
	bulletincontroller "simplegoactor/server/insight/modules/bulletin/controller"
	bulletinmanager "simplegoactor/server/insight/modules/bulletin/manager"
	"simplegoactor/server/insight/modules/cfgcenter"
	cfgcontroller "simplegoactor/server/insight/modules/cfgcenter/controller"
	cfgmanager "simplegoactor/server/insight/modules/cfgcenter/manager"
	"simplegoactor/server/insight/modules/etcdadmin"
	etcdcontroller "simplegoactor/server/insight/modules/etcdadmin/controller"
	etcdmanager "simplegoactor/server/insight/modules/etcdadmin/manager"
	"simplegoactor/server/insight/modules/gateway"
	"simplegoactor/server/insight/modules/mail"
	mailcontroller "simplegoactor/server/insight/modules/mail/controller"
	mailmanager "simplegoactor/server/insight/modules/mail/manager"
	"simplegoactor/server/insight/modules/nodestatus"
	nodecontroller "simplegoactor/server/insight/modules/nodestatus/controller"
	nodemanager "simplegoactor/server/insight/modules/nodestatus/manager"
	"simplegoactor/server/insight/modules/ops"
	opscontroller "simplegoactor/server/insight/modules/ops/controller"
	opsmanager "simplegoactor/server/insight/modules/ops/manager"
	"simplegoactor/server/insight/modules/player"
	playercontroller "simplegoactor/server/insight/modules/player/controller"
	playermanager "simplegoactor/server/insight/modules/player/manager"
	"simplegoactor/server/insight/modules/sector"
	sectorcontroller "simplegoactor/server/insight/modules/sector/controller"
	sectormanager "simplegoactor/server/insight/modules/sector/manager"
	"simplegoactor/server/insight/modules/whitelist"
	whitelistcontroller "simplegoactor/server/insight/modules/whitelist/controller"
	whitelistmanager "simplegoactor/server/insight/modules/whitelist/manager"
)

/*
功能: Init 统一注册 Insight 运维后台服全部单例到 DI 容器（零 init() 隐式注册）
*/
func Init(container *di.Container) {
	container.Provide(
		////////// GM 认证、账号与审计领域（4）//////////
		&authmanager.GmAuditManager{},    //持久化与分页检索 GM 后台关键操作审计日志
		&authmanager.GmAuthManager{},     //默认超管引导、BCrypt+HS256 JWT+Session 双重鉴权与账号管理
		&auth.AuthService{},              //Insight 认证与审计领域对外唯一服务入口
		&authcontroller.AuthController{}, //提供 /api/admin/auth/*、/users/*、/audit/logs 路由

		////////// 配置中心管控领域（7）//////////
		&cfgmanager.CfgNamespaceManager{},    //管理多命名空间引导、CRUD 与实时配置数统计
		&cfgmanager.CfgItemManager{},         //执行读时融合查询、Schema 强校验、CAS 发布、模板启用与删除
		&cfgmanager.CfgHistoryManager{},      //管理永久历史版本快照查询与一键回滚/误删恢复
		&cfgmanager.CfgListenerManager{},     //按需并发 gRPC 采集全集群在线节点配置监听与一致率
		&cfgmanager.CfgTransferManager{},     //提供 ZIP 导出、ZIP/YAML 批量导入与跨命名空间克隆
		&cfgcenter.CfgCenterService{},        //配置中心领域对外唯一服务入口与内置 public 命名空间引导
		&cfgcontroller.CfgCenterController{}, //提供 /api/admin/config/* 全套配置中心 HTTP 路由

		////////// etcd 可视化管理领域（3）//////////
		&etcdmanager.EtcdAdminManager{},      //复用内置 EtcdService 与按需外部拨号，组装目录树并带审计读写
		&etcdadmin.EtcdAdminService{},        //etcd 可视化管理领域对外唯一服务入口
		&etcdcontroller.EtcdAdminController{}, //提供 /api/admin/etcd/* 全部可视化管理路由

		////////// 节点监控与 Actor 统计领域（3）//////////
		&nodemanager.NodeStatusManager{},      //并发采集全 5 类节点内存、Goroutine、Actor 与大地图指标
		&nodestatus.NodeStatusService{},       //集群节点监控领域对外唯一服务入口
		&nodecontroller.NodeStatusController{}, //提供 /api/admin/nodes 与 /actors 路由

		////////// 逻辑时钟、KvK 与联盟热备路由领域（3）//////////
		&opsmanager.OpsManager{},      //调度全集群逻辑时钟、KvK 阶段流转与联盟 replace_server 覆写
		&ops.OpsService{},             //运维控制领域对外唯一服务入口
		&opscontroller.OpsController{}, //提供 /api/admin/clock/*、/kvk/*、/alliance/* 路由

		////////// 跨服玩家查询与发奖领域（3）//////////
		&playermanager.PlayerAdminManager{},      //通过 global.db_account 路由与 rpc.CallGame 实时查档与发奖
		&player.PlayerAdminService{},             //玩家管理领域对外唯一服务入口
		&playercontroller.PlayerAdminController{}, //提供 /api/admin/players 与 /grant 路由

		////////// 区服状态管理领域（3）//////////
		&sectormanager.SectorAdminManager{},      //查询区服列表与实时在线数并更新区服状态与迁入开关
		&sector.SectorAdminService{},             //区服管理领域对外唯一服务入口
		&sectorcontroller.SectorAdminController{}, //提供 /api/admin/sectors 与 /status 路由

		////////// 系统邮件调度领域（3）//////////
		&mailmanager.MailTaskManager{},     //管理邮件调度任务 CRUD、到期扫描与经 Center 批量投递
		&mail.MailTaskService{},            //邮件调度领域对外唯一服务入口与定时调度生命周期托管
		&mailcontroller.MailTaskController{}, //提供 /api/admin/mail/* 路由

		////////// 登录与滚屏公告管理领域（3）//////////
		&bulletinmanager.BulletinManager{},     //管理登录/滚屏公告 CRUD、下线与定时游戏内滚屏播报
		&bulletin.BulletinService{},            //公告管理领域对外唯一服务入口与滚屏播报生命周期托管
		&bulletincontroller.BulletinController{}, //提供 /api/admin/bulletins/* 路由

		////////// 封禁与禁言管理领域（3）//////////
		&blockmanager.BlockManager{},     //执行账号/角色/IP 封号与禁言、旧记录覆盖与在线踢下线
		&block.BlockService{},            //封禁管理领域对外唯一服务入口
		&blockcontroller.BlockController{}, //提供 /api/admin/blocks/* 路由

		////////// 维护期白名单管理领域（3）//////////
		&whitelistmanager.WhitelistManager{},     //管理账号/IP 维护期放行白名单与角色反查账号
		&whitelist.WhitelistService{},            //白名单管理领域对外唯一服务入口
		&whitelistcontroller.WhitelistController{}, //提供 /api/admin/whitelist/* 路由

		////////// Insight HTTP 网关与 SPA 静态托管（1）//////////
		&gateway.GatewayService{}, //统一托管 /api/admin/* 控制器与前端 dist 静态产物
	)
}
