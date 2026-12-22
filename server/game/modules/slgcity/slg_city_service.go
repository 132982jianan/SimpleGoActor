package slgcity

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgcity/manager"
)

/*
SLG 内城养成领域对外唯一服务入口
*/
type SlgCityService struct {
	slgCityManager *manager.SlgCityManager `inject:""` //在 PlayerActor 内执行内城六大养成闭环与队列结算逻辑
}

/*
功能: HandleCityInfo 拉取玩家完整内城建筑、资源、队列、兵力与统帅快照
*/
func (slgCityService *SlgCityService) HandleCityInfo(playerActor *playeractor.PlayerActor) {
	slgCityService.slgCityManager.HandleCityInfo(playerActor)
}

/*
功能: HandleResourceCollect 一键收取内城农田、伐木场、采石场与金矿离线资源产出
*/
func (slgCityService *SlgCityService) HandleResourceCollect(playerActor *playeractor.PlayerActor, slgResourceCollectReq *clientpb.SlgResourceCollectReq) {
	slgCityService.slgCityManager.HandleResourceCollect(playerActor, slgResourceCollectReq)
}

/*
功能: HandleBuildUpgrade 处理内城建筑升级请求，校验前置条件、扣资源并启动建筑队列
*/
func (slgCityService *SlgCityService) HandleBuildUpgrade(playerActor *playeractor.PlayerActor, slgBuildUpgradeReq *clientpb.SlgBuildUpgradeReq) {
	slgCityService.slgCityManager.HandleBuildUpgrade(playerActor, slgBuildUpgradeReq)
}

/*
功能: HandleQueueSpeedup 消耗加速道具或联盟帮助缩减内城队列剩余耗时
*/
func (slgCityService *SlgCityService) HandleQueueSpeedup(playerActor *playeractor.PlayerActor, slgQueueSpeedupReq *clientpb.SlgQueueSpeedupReq) {
	slgCityService.slgCityManager.HandleQueueSpeedup(playerActor, slgQueueSpeedupReq)
}

/*
功能: HandleTechResearch 校验科技前置与资源消耗并启动学院内政或军事科技研发队列
*/
func (slgCityService *SlgCityService) HandleTechResearch(playerActor *playeractor.PlayerActor, slgTechResearchReq *clientpb.SlgTechResearchReq) {
	slgCityService.slgCityManager.HandleTechResearch(playerActor, slgTechResearchReq)
}

/*
功能: HandleTrainTroop 校验兵营等级与资源消耗并启动指定兵种训练队列
*/
func (slgCityService *SlgCityService) HandleTrainTroop(playerActor *playeractor.PlayerActor, slgTrainTroopReq *clientpb.SlgTrainTroopReq) {
	slgCityService.slgCityManager.HandleTrainTroop(playerActor, slgTrainTroopReq)
}

/*
功能: HandleHealWounded 消耗资源将医院重伤兵送入治疗队列恢复兵力
*/
func (slgCityService *SlgCityService) HandleHealWounded(playerActor *playeractor.PlayerActor, slgHealWoundedReq *clientpb.SlgHealWoundedReq) {
	slgCityService.slgCityManager.HandleHealWounded(playerActor, slgHealWoundedReq)
}

/*
功能: HandleHeroRecruit 处理统帅酒馆招募请求并按概率发放新统帅或碎片
*/
func (slgCityService *SlgCityService) HandleHeroRecruit(playerActor *playeractor.PlayerActor, slgHeroRecruitReq *clientpb.SlgHeroRecruitReq) {
	slgCityService.slgCityManager.HandleHeroRecruit(playerActor, slgHeroRecruitReq)
}

/*
功能: HandleHeroUpgrade 消耗经验道具提升统帅等级并刷新全局属性表
*/
func (slgCityService *SlgCityService) HandleHeroUpgrade(playerActor *playeractor.PlayerActor, slgHeroUpgradeReq *clientpb.SlgHeroUpgradeReq) {
	slgCityService.slgCityManager.HandleHeroUpgrade(playerActor, slgHeroUpgradeReq)
}

/*
功能: HandleHeroStarUp 消耗同名统帅碎片提升统帅星级并重算带兵上限与属性
*/
func (slgCityService *SlgCityService) HandleHeroStarUp(playerActor *playeractor.PlayerActor, slgHeroStarUpReq *clientpb.SlgHeroStarUpReq) {
	slgCityService.slgCityManager.HandleHeroStarUp(playerActor, slgHeroStarUpReq)
}

/*
功能: HandleHeroSkillUp 消耗技能书或碎片提升指定统帅主动或被动技能等级
*/
func (slgCityService *SlgCityService) HandleHeroSkillUp(playerActor *playeractor.PlayerActor, slgHeroSkillUpReq *clientpb.SlgHeroSkillUpReq) {
	slgCityService.slgCityManager.HandleHeroSkillUp(playerActor, slgHeroSkillUpReq)
}

/*
功能: HandleFormationSave 保存玩家预设出征编队（统帅与兵种配比）
*/
func (slgCityService *SlgCityService) HandleFormationSave(playerActor *playeractor.PlayerActor, slgFormationSaveReq *clientpb.SlgFormationSaveReq) {
	slgCityService.slgCityManager.HandleFormationSave(playerActor, slgFormationSaveReq)
}
