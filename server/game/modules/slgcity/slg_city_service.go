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
func (slgCityService *SlgCityService) HandleCityInfo(a *playeractor.PlayerActor) {
	slgCityService.slgCityManager.HandleCityInfo(a)
}

/*
功能: HandleResourceCollect 一键收取内城农田、伐木场、采石场与金矿离线资源产出
*/
func (slgCityService *SlgCityService) HandleResourceCollect(a *playeractor.PlayerActor, req *clientpb.SlgResourceCollectReq) {
	slgCityService.slgCityManager.HandleResourceCollect(a, req)
}

/*
功能: HandleBuildUpgrade 处理内城建筑升级请求，校验前置条件、扣资源并启动建筑队列
*/
func (slgCityService *SlgCityService) HandleBuildUpgrade(a *playeractor.PlayerActor, req *clientpb.SlgBuildUpgradeReq) {
	slgCityService.slgCityManager.HandleBuildUpgrade(a, req)
}

/*
功能: HandleQueueSpeedup 消耗加速道具或联盟帮助缩减内城队列剩余耗时
*/
func (slgCityService *SlgCityService) HandleQueueSpeedup(a *playeractor.PlayerActor, req *clientpb.SlgQueueSpeedupReq) {
	slgCityService.slgCityManager.HandleQueueSpeedup(a, req)
}

/*
功能: HandleTechResearch 校验科技前置与资源消耗并启动学院内政或军事科技研发队列
*/
func (slgCityService *SlgCityService) HandleTechResearch(a *playeractor.PlayerActor, req *clientpb.SlgTechResearchReq) {
	slgCityService.slgCityManager.HandleTechResearch(a, req)
}

/*
功能: HandleTrainTroop 校验兵营等级与资源消耗并启动指定兵种训练队列
*/
func (slgCityService *SlgCityService) HandleTrainTroop(a *playeractor.PlayerActor, req *clientpb.SlgTrainTroopReq) {
	slgCityService.slgCityManager.HandleTrainTroop(a, req)
}

/*
功能: HandleHealWounded 消耗资源将医院重伤兵送入治疗队列恢复兵力
*/
func (slgCityService *SlgCityService) HandleHealWounded(a *playeractor.PlayerActor, req *clientpb.SlgHealWoundedReq) {
	slgCityService.slgCityManager.HandleHealWounded(a, req)
}

/*
功能: HandleHeroRecruit 处理统帅酒馆招募请求并按概率发放新统帅或碎片
*/
func (slgCityService *SlgCityService) HandleHeroRecruit(a *playeractor.PlayerActor, req *clientpb.SlgHeroRecruitReq) {
	slgCityService.slgCityManager.HandleHeroRecruit(a, req)
}

/*
功能: HandleHeroUpgrade 消耗经验道具提升统帅等级并刷新全局属性表
*/
func (slgCityService *SlgCityService) HandleHeroUpgrade(a *playeractor.PlayerActor, req *clientpb.SlgHeroUpgradeReq) {
	slgCityService.slgCityManager.HandleHeroUpgrade(a, req)
}

/*
功能: HandleHeroStarUp 消耗同名统帅碎片提升统帅星级并重算带兵上限与属性
*/
func (slgCityService *SlgCityService) HandleHeroStarUp(a *playeractor.PlayerActor, req *clientpb.SlgHeroStarUpReq) {
	slgCityService.slgCityManager.HandleHeroStarUp(a, req)
}

/*
功能: HandleHeroSkillUp 消耗技能书或碎片提升指定统帅主动或被动技能等级
*/
func (slgCityService *SlgCityService) HandleHeroSkillUp(a *playeractor.PlayerActor, req *clientpb.SlgHeroSkillUpReq) {
	slgCityService.slgCityManager.HandleHeroSkillUp(a, req)
}

/*
功能: HandleFormationSave 保存玩家预设出征编队（统帅与兵种配比）
*/
func (slgCityService *SlgCityService) HandleFormationSave(a *playeractor.PlayerActor, req *clientpb.SlgFormationSaveReq) {
	slgCityService.slgCityManager.HandleFormationSave(a, req)
}
