package alliance

import (
	"simplegoactor/server/alliance/modules/actorhandler"
	alliancedomain "simplegoactor/server/alliance/modules/alliance"
	alliancemgrimpl "simplegoactor/server/alliance/modules/alliance/manager"
	"simplegoactor/server/alliance/modules/alliancemgr"
	alliancemgrmgr "simplegoactor/server/alliance/modules/alliancemgr/manager"
	alliancerpc "simplegoactor/server/alliance/modules/rpc"
	"simplegoactor/server/common/di"
)

/*
功能: Init 统一注册独立联盟服全部单例、两个独立 ActorHandler 与 gRPC 服务到 DI 容器
*/
func Init(container *di.Container) {
	container.Provide(
		////////// 分服联盟管理 Actor 领域（2）//////////
		&alliancemgrmgr.AllianceMgrManager{}, //按区服串行处理创盟、查列表与玩家归属索引路由
		&alliancemgr.AllianceMgrService{},    //分服联盟管理领域对外唯一服务入口

		////////// 单联盟仲裁 Actor 领域（3）//////////
		&alliancemgrimpl.AllianceProtoManager{}, //将联盟主档、成员、申请与帮助文档组装为客户端 Protobuf
		&alliancemgrimpl.AllianceManager{},      //在 AllianceActor 内串行仲裁审批、官职、帮助加速、捐献与日志
		&alliancedomain.AllianceService{},       //单联盟仲裁领域对外唯一服务入口

		////////// ActorHandler 与 gRPC 服务（3）//////////
		&actorhandler.AllianceMgrActorHandler{}, //向 ActorManager 绑定 AllianceMgrActor 消息处理器
		&actorhandler.AllianceActorHandler{},    //向 ActorManager 绑定 AllianceActor 消息处理器
		&alliancerpc.AllianceRpcImpl{},          //独立联盟服对外 gRPC 接口实现并自动挂载到 GRPCServer
	)
}
