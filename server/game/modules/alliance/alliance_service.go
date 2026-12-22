package alliance

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/alliance/manager"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
Game 节点内独立联盟服薄代理服务（按玩家归属区服 ID 一致性路由至独立联盟服集群）
*/
type AllianceService struct {
	allianceMemberManager  *manager.AllianceMemberManager  `inject:""` //执行联盟列表、详情、创建、申请审批、退盟踢人与职级管理逻辑
	allianceFeatureManager *manager.AllianceFeatureManager `inject:""` //执行联盟互助、科技捐献与大地图领地旗帜建造逻辑
}

/*
功能: HandleList 查询本服联盟列表
*/
func (allianceService *AllianceService) HandleList(playerActor *playeractor.PlayerActor, allianceListReq *clientpb.AllianceListReq) {
	allianceService.allianceMemberManager.HandleList(playerActor, allianceListReq)
}

/*
功能: HandleInfo 查询我的联盟完整详情
*/
func (allianceService *AllianceService) HandleInfo(playerActor *playeractor.PlayerActor) {
	allianceService.allianceMemberManager.HandleInfo(playerActor)
}

/*
功能: HandleCreate 创建本服新联盟并更新玩家联盟归属与属性
*/
func (allianceService *AllianceService) HandleCreate(playerActor *playeractor.PlayerActor, allianceCreateReq *clientpb.AllianceCreateReq) {
	allianceService.allianceMemberManager.HandleCreate(playerActor, allianceCreateReq)
}

/*
功能: HandleApply 申请加入目标联盟
*/
func (allianceService *AllianceService) HandleApply(playerActor *playeractor.PlayerActor, allianceApplyReq *clientpb.AllianceApplyReq) {
	allianceService.allianceMemberManager.HandleApply(playerActor, allianceApplyReq)
}

/*
功能: HandleApprove 审批入盟申请
*/
func (allianceService *AllianceService) HandleApprove(playerActor *playeractor.PlayerActor, allianceApproveReq *clientpb.AllianceApproveReq) {
	allianceService.allianceMemberManager.HandleApprove(playerActor, allianceApproveReq)
}

/*
功能: HandleLeaveOrKick 主动退出联盟或踢出指定成员
*/
func (allianceService *AllianceService) HandleLeaveOrKick(playerActor *playeractor.PlayerActor, allianceLeaveOrKickReq *clientpb.AllianceLeaveOrKickReq) {
	allianceService.allianceMemberManager.HandleLeaveOrKick(playerActor, allianceLeaveOrKickReq)
}

/*
功能: HandleSetRank 设置联盟成员职级或官职
*/
func (allianceService *AllianceService) HandleSetRank(playerActor *playeractor.PlayerActor, allianceSetRankReq *clientpb.AllianceSetRankReq) {
	allianceService.allianceMemberManager.HandleSetRank(playerActor, allianceSetRankReq)
}

/*
功能: HandleHelpList 查询盟友待帮助队列列表
*/
func (allianceService *AllianceService) HandleHelpList(playerActor *playeractor.PlayerActor) {
	allianceService.allianceFeatureManager.HandleHelpList(playerActor)
}

/*
功能: HandleHelpRequest 发起己方进行中队列的联盟求助
*/
func (allianceService *AllianceService) HandleHelpRequest(playerActor *playeractor.PlayerActor, allianceHelpRequestReq *clientpb.AllianceHelpRequestReq) {
	allianceService.allianceFeatureManager.HandleHelpRequest(playerActor, allianceHelpRequestReq)
}

/*
功能: HandleHelpClick 一键帮助全部盟友待助队列
*/
func (allianceService *AllianceService) HandleHelpClick(playerActor *playeractor.PlayerActor) {
	allianceService.allianceFeatureManager.HandleHelpClick(playerActor)
}

/*
功能: HandleTechDonate 消耗资源捐献联盟科技并在升级时即时重算属性
*/
func (allianceService *AllianceService) HandleTechDonate(playerActor *playeractor.PlayerActor, allianceTechDonateReq *clientpb.AllianceTechDonateReq) {
	allianceService.allianceFeatureManager.HandleTechDonate(playerActor, allianceTechDonateReq)
}

/*
功能: HandleFlagBuild 预占配额后在大地图放置联盟领地旗帜或要塞
*/
func (allianceService *AllianceService) HandleFlagBuild(playerActor *playeractor.PlayerActor, allianceFlagBuildReq *clientpb.AllianceFlagBuildReq) {
	allianceService.allianceFeatureManager.HandleFlagBuild(playerActor, allianceFlagBuildReq)
}
