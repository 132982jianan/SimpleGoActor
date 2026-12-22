package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgcity"
)

/*
内城建筑升级处理器
*/
type MsgSlgBuildUpgradeHandler struct {
	slgCityService *slgcity.SlgCityService `inject:""` //执行内城建筑、队列、科技、训兵、医院与英雄养成逻辑
}

/*
功能: Handle 校验前置等级与资源后开启建筑升级队列
*/
func (msgSlgBuildUpgradeHandler *MsgSlgBuildUpgradeHandler) Handle(playerActor *playeractor.PlayerActor, slgBuildUpgradeReq *clientpb.SlgBuildUpgradeReq) {
	msgSlgBuildUpgradeHandler.slgCityService.HandleBuildUpgrade(playerActor, slgBuildUpgradeReq)
}
