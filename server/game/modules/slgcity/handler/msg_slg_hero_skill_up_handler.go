package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgcity"
)

/*
英雄技能升级处理器
*/
type MsgSlgHeroSkillUpHandler struct {
	slgCityService *slgcity.SlgCityService `inject:""` //执行内城建筑、队列、科技、训兵、医院与英雄养成逻辑
}

/*
功能: Handle 升级英雄主动大招或被动技能等级
*/
func (msgSlgHeroSkillUpHandler *MsgSlgHeroSkillUpHandler) Handle(playerActor *playeractor.PlayerActor, slgHeroSkillUpReq *clientpb.SlgHeroSkillUpReq) {
	msgSlgHeroSkillUpHandler.slgCityService.HandleHeroSkillUp(playerActor, slgHeroSkillUpReq)
}
