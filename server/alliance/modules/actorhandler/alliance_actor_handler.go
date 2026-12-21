package actorhandler

import (
	"simplegoactor/server/alliance/modules/alliance"
	allianceactor "simplegoactor/server/alliance/modules/alliance/actor"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
单联盟 AllianceActor 协议注册器（实现 di.ActorHandler）
*/
type AllianceActorHandler struct {
	actorManager    *actor.ActorManager       `inject:""` //向 Actor 系统注册单联盟 AllianceActor 邮箱处理器
	allianceService *alliance.AllianceService `inject:""` //提供单联盟串行业务与停服回调方法
}

/*
功能: RegisterActorHandlers 注册单联盟 AllianceActor 全部邮箱消息处理器
*/
func (allianceActorHandler *AllianceActorHandler) RegisterActorHandlers() {
	actBuilder := actor.ServeWith[allianceactor.AllianceActorID, *allianceactor.AllianceActorState](allianceActorHandler.actorManager)

	//处理单联盟成员、审批、权限、帮助、科技与领地串行仲裁
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorOpAsk, *rpcpb.AllianceActorOpAnswer](
		actBuilder,
		allianceActorHandler.allianceService.HandleAllianceOp,
	)

	//停服落盘并优雅关闭单联盟 Actor
	actor.ProtoRequest[*rpcpb.AllianceActorShutdownAsk, *rpcpb.AllianceActorShutdownAnswer](
		actBuilder,
		func(act *allianceactor.AllianceActor, _ *rpcpb.AllianceActorShutdownAsk) (*rpcpb.AllianceActorShutdownAnswer, error) {
			return allianceActorHandler.allianceService.HandleAllianceShutdown(act)
		},
	)
}
