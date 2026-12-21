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

	//功能：（Game.PlayerActor -> Alliance.AllianceMgrActor）按关键字检索单区服联盟列表。
	actor.ProtoRequestSpawn[*rpcpb.AllianceMgrListAsk, *rpcpb.AllianceMgrListAnswer](allianceMgrBuilder, allianceMgrActorHandler.allianceMgrService.HandleListSectorAlliances)

	//功能：（Game.PlayerActor -> Alliance.AllianceMgrActor）校验建盟重名与简称合法性并预分配新联盟ID。
	actor.ProtoRequestSpawn[*rpcpb.AllianceMgrCreateAsk, *rpcpb.AllianceMgrCreateAnswer](allianceMgrBuilder, allianceMgrActorHandler.allianceMgrService.HandleReserveCreateAlliance)

	/***************非玩家请求***************/

	//功能：（Alliance.AllianceService -> Alliance.AllianceMgrActor）根据玩家ID反查其所属联盟ID。
	actor.ProtoRequestSpawn[*rpcpb.AllianceMgrLookupPlayerAsk, *rpcpb.AllianceMgrLookupPlayerAnswer](allianceMgrBuilder, allianceMgrActorHandler.allianceMgrService.HandleLookupPlayerAlliance)

	//功能：（Alliance.AllianceManager -> Alliance.AllianceMgrActor）绑定玩家与联盟的区服归属索引。
	actor.ProtoRequestSpawn[*rpcpb.AllianceMgrBindPlayerAsk, *rpcpb.AllianceMgrBindPlayerAnswer](allianceMgrBuilder, allianceMgrActorHandler.allianceMgrService.HandleBindPlayerAlliance)

	//功能：（Alliance.AllianceManager -> Alliance.AllianceMgrActor）解除玩家与联盟的区服归属索引。
	actor.ProtoRequestSpawn[*rpcpb.AllianceMgrUnbindPlayerAsk, *rpcpb.AllianceMgrUnbindPlayerAnswer](allianceMgrBuilder, allianceMgrActorHandler.allianceMgrService.HandleUnbindPlayerAlliance)

	//功能：（Alliance.AllianceManager -> Alliance.AllianceMgrActor）同步更新联盟摘要缓存（成员数、总战力、盟主与公告）。
	actor.ProtoRequestSpawn[*rpcpb.AllianceMgrUpdateSummaryAsk, *rpcpb.AllianceMgrUpdateSummaryAnswer](allianceMgrBuilder, allianceMgrActorHandler.allianceMgrService.HandleUpdateAllianceSummary)

	//功能：（Alliance.AllianceManager -> Alliance.AllianceMgrActor）解散联盟后释放联盟名、简称占用与摘要索引。
	actor.ProtoRequestSpawn[*rpcpb.AllianceMgrDeleteAllianceAsk, *rpcpb.AllianceMgrDeleteAllianceAnswer](allianceMgrBuilder, allianceMgrActorHandler.allianceMgrService.HandleDeleteAllianceIndex)

	//功能：（Alliance.AllianceMgrService.Stop -> Alliance.AllianceMgrActor）停服优雅关闭单区服联盟管理 AllianceMgrActor。
	actor.ProtoRequest[*rpcpb.AllianceMgrShutdownAsk, *rpcpb.AllianceMgrShutdownAnswer](allianceMgrBuilder, allianceMgrActorHandler.allianceMgrService.HandleShutdownAllianceMgr)
}
