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
功能: RegisterAlliance 统一注册独立联盟服全部单例、两个独立 ActorHandler 与 gRPC 服务到 DI 容器
*/
func RegisterAlliance(container *di.Container) {
	container.Provide(
		//分服联盟管理 Actor 领域
		&alliancemgrmgr.AllianceMgrManager{},
		&alliancemgr.AllianceMgrService{},
		//单联盟仲裁 Actor 领域
		&alliancemgrimpl.AllianceProtoManager{},
		&alliancemgrimpl.AllianceManager{},
		&alliancedomain.AllianceService{},
		//ActorHandler 注册器
		&actorhandler.AllianceMgrActorHandler{},
		&actorhandler.AllianceActorHandler{},
		//对外 gRPC 服务
		&alliancerpc.AllianceRpcImpl{},
	)
}
