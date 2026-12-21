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

	//功能：（Game.PlayerActor -> Alliance.AllianceActor）初始化新建联盟内存状态与盟主记录。
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorInitNewAsk, *rpcpb.AllianceActorInitNewAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleInitNewAlliance)

	//功能：（Game.PlayerActor -> Alliance.AllianceActor）查询单联盟完整详情快照。
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorGetDetailAsk, *rpcpb.AllianceActorGetDetailAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleQueryAllianceDetail)

	//功能：（Game.PlayerActor -> Alliance.AllianceActor）提交入盟申请并提醒在线审批官。
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorApplyAsk, *rpcpb.AllianceActorApplyAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleSubmitAllianceApply)

	//功能：（Game.PlayerActor -> Alliance.AllianceActor）审批玩家入盟申请并推送科技加成。
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorApproveAsk, *rpcpb.AllianceActorApproveAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleReviewAllianceApply)

	//功能：（Game.PlayerActor -> Alliance.AllianceActor）处理主动退盟或踢出成员及空盟解散。
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorLeaveOrKickAsk, *rpcpb.AllianceActorLeaveOrKickAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleLeaveOrKickMember)

	//功能：（Game.PlayerActor -> Alliance.AllianceActor）调整成员职级与官职（含 R5 禅让）。
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorSetRankAsk, *rpcpb.AllianceActorSetRankAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleChangeMemberRank)

	//功能：（Game.PlayerActor -> Alliance.AllianceActor）查询可协助的盟友待帮助队列列表。
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorListHelpAsk, *rpcpb.AllianceActorListHelpAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleQueryAllianceHelpList)

	//功能：（Game.PlayerActor -> Alliance.AllianceActor）发起己方内城队列联盟求助。
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorRequestHelpAsk, *rpcpb.AllianceActorRequestHelpAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleSubmitAllianceHelp)

	//功能：（Game.PlayerActor -> Alliance.AllianceActor）一键帮助全部盟友并向其所在服推送减时。
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorClickHelpAllAsk, *rpcpb.AllianceActorClickHelpAllAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleHelpAllAllianceMembers)

	//功能：（Game.PlayerActor -> Alliance.AllianceActor）捐献联盟科技并在升级时广播全盟在线成员。
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorDonateTechAsk, *rpcpb.AllianceActorDonateTechAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleDonateAllianceTech)

	//功能：（Game.PlayerActor -> Alliance.AllianceActor）校验并增减联盟领地旗帜或要塞配额。
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorReserveTerritoryAsk, *rpcpb.AllianceActorReserveTerritoryAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleReserveAllianceTerritory)

	/***************非玩家请求***************/

	//功能：（Game.PlayerActor 上下线/跨服同步 -> Alliance.AllianceActor）同步成员当前所在游戏服、在线状态与战力。
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorUpdateMemberAsk, *rpcpb.AllianceActorUpdateMemberAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleSyncAllianceMemberState)

	//功能：（Game.PlayerActor / Game.ChatService -> Alliance.AllianceActor）查询玩家所属联盟简要信息、科技等级与成员分布。
	actor.ProtoRequestSpawn[*rpcpb.AllianceActorGetPlayerInfoAsk, *rpcpb.AllianceActorGetPlayerInfoAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleQueryPlayerAllianceInfo)

	//功能：（Alliance.AllianceService.Stop -> Alliance.AllianceActor）停服落盘并优雅关闭单联盟 AllianceActor。
	actor.ProtoRequest[*rpcpb.AllianceActorShutdownAsk, *rpcpb.AllianceActorShutdownAnswer](allianceBuilder, allianceActorHandler.allianceService.HandleShutdownAlliance)
}
