package actorhandler

import (
	"simplegoactor/server/alliance/modules/alliance"
	allianceactor "simplegoactor/server/alliance/modules/alliance/actor"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
单联盟 AllianceActor 消息注册器（实现 di.ActorHandler）
*/
type AllianceActorHandler struct {
	actorManager    *actor.ActorManager       `inject:""` //向 Actor 系统注册单联盟 AllianceActor 邮箱处理器
	allianceService *alliance.AllianceService `inject:""` //提供单联盟串行业务与停服回调方法
}

/*
功能: RegisterActorHandlers 注册单联盟 AllianceActor 全部邮箱消息处理器
*/
func (allianceActorHandler *AllianceActorHandler) RegisterActorHandlers() {
	allianceBuilder := actor.ServeWith[allianceactor.AllianceActorID, *allianceactor.AllianceActorState](allianceActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.PlayerActor -> Alliance.AllianceActor）串行处理单联盟创建、详情、申请审批、职级调整、帮助、科技捐献与领地预占。
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorOpAsk, *rpcpb.AllianceActorOpAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleAllianceOp)

	/***************非玩家请求***************/

	//功能：（Alliance.AllianceService.Stop -> Alliance.AllianceActor）停服落盘并优雅关闭单联盟 AllianceActor。
	actor.ProtoRequest[*rpcpb.AllianceActorShutdownAsk, *rpcpb.AllianceActorShutdownAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleAllianceShutdown)
}
