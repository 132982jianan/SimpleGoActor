package actorhandler

import (
	"simplegoactor/server/alliance/modules/alliancemgr"
	mgractor "simplegoactor/server/alliance/modules/alliancemgr/actor"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
分服联盟管理 AllianceMgrActor 协议注册器（实现 di.ActorHandler）
*/
type AllianceMgrActorHandler struct {
	actorManager       *actor.ActorManager             `inject:""` //向 Actor 系统注册 AllianceMgrActor 邮箱处理器
	allianceMgrService *alliancemgr.AllianceMgrService `inject:""` //提供分服联盟索引与停服回调方法
}

/*
功能: RegisterActorHandlers 注册 AllianceMgrActor 全部邮箱消息处理器
*/
func (allianceMgrActorHandler *AllianceMgrActorHandler) RegisterActorHandlers() {
	mgrBuilder := actor.ServeWith[mgractor.AllianceMgrActorID, *mgractor.AllianceMgrActorState](allianceMgrActorHandler.actorManager)

	//处理单区服联盟列表、建盟占名校验与成员归属索引维护
	actor.ProtoRequestSpawn[*rpcpb.AllianceMgrOpAsk, *rpcpb.AllianceMgrOpAnswer](
		mgrBuilder,
		allianceMgrActorHandler.allianceMgrService.HandleMgrOp,
	)

	//停服优雅关闭单区服联盟管理 Actor
	actor.ProtoRequest[*rpcpb.AllianceMgrShutdownAsk, *rpcpb.AllianceMgrShutdownAnswer](
		mgrBuilder,
		func(mgrActor *mgractor.AllianceMgrActor, _ *rpcpb.AllianceMgrShutdownAsk) (*rpcpb.AllianceMgrShutdownAnswer, error) {
			return allianceMgrActorHandler.allianceMgrService.HandleMgrShutdown(mgrActor)
		},
	)
}
