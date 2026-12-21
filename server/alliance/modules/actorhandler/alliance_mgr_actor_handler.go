package actorhandler

import (
	"simplegoactor/server/alliance/modules/alliancemgr"
	mgractor "simplegoactor/server/alliance/modules/alliancemgr/actor"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
分服联盟管理 AllianceMgrActor 消息注册器（实现 di.ActorHandler）
*/
type AllianceMgrActorHandler struct {
	actorManager       *actor.ActorManager             `inject:""` //向 Actor 系统注册 AllianceMgrActor 邮箱处理器
	allianceMgrService *alliancemgr.AllianceMgrService `inject:""` //提供分服联盟索引与停服回调方法
}

/*
功能: RegisterActorHandlers 注册 AllianceMgrActor 全部邮箱消息处理器
*/
func (allianceMgrActorHandler *AllianceMgrActorHandler) RegisterActorHandlers() {
	allianceMgrBuilder := actor.ServeWith[mgractor.AllianceMgrActorID, *mgractor.AllianceMgrActorState](allianceMgrActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.PlayerActor -> Alliance.AllianceMgrActor）处理单区服联盟分页检索、建盟占名校验与成员归属索引查询。
	actor.ProtoRequestSpawn[*rpcpb.AllianceMgrOpAsk, *rpcpb.AllianceMgrOpAnswer](allianceMgrBuilder, allianceMgrActorHandler.allianceMgrService.HandleMgrOp)

	/***************非玩家请求***************/

	//功能：（Alliance.AllianceMgrService.Stop -> Alliance.AllianceMgrActor）停服优雅关闭单区服联盟管理 AllianceMgrActor。
	actor.ProtoRequest[*rpcpb.AllianceMgrShutdownAsk, *rpcpb.AllianceMgrShutdownAnswer](allianceMgrBuilder, allianceMgrActorHandler.allianceMgrService.HandleMgrShutdown)
}
