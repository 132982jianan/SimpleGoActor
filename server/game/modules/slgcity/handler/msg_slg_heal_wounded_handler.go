package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgcity"
)

/*
医院治疗重伤兵处理器
*/
type MsgSlgHealWoundedHandler struct {
	slgCityService *slgcity.SlgCityService `inject:""` //执行内城建筑、队列、科技、训兵、医院与英雄养成逻辑
}

/*
功能: Handle 消耗资源开启医院重伤士兵治疗队列
*/
func (msgSlgHealWoundedHandler *MsgSlgHealWoundedHandler) Handle(playerActor *playeractor.PlayerActor, slgHealWoundedReq *clientpb.SlgHealWoundedReq) {
	msgSlgHealWoundedHandler.slgCityService.HandleHealWounded(playerActor, slgHealWoundedReq)
}
