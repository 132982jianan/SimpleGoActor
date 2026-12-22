package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgcity"
)

/*
英雄经验升级处理器
*/
type MsgSlgHeroUpgradeHandler struct {
	slgCityService *slgcity.SlgCityService `inject:""` //执行内城建筑、队列、科技、训兵、医院与英雄养成逻辑
}

/*
功能: Handle 消耗经验书提升英雄等级与带兵上限
*/
func (msgSlgHeroUpgradeHandler *MsgSlgHeroUpgradeHandler) Handle(playerActor *playeractor.PlayerActor, slgHeroUpgradeReq *clientpb.SlgHeroUpgradeReq) {
	msgSlgHeroUpgradeHandler.slgCityService.HandleHeroUpgrade(playerActor, slgHeroUpgradeReq)
}
