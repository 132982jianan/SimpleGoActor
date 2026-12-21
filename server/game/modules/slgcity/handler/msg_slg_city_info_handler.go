package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgcity"
)

/*
内城快照查询处理器
*/
type MsgSlgCityInfoHandler struct {
	slgCityService *slgcity.SlgCityService `inject:""` //执行内城建筑、队列、科技、训兵、医院与英雄养成逻辑
}

/*
功能: Handle 结算到期队列并下发完整内城快照
*/
func (msgSlgCityInfoHandler *MsgSlgCityInfoHandler) Handle(playerActor *playeractor.PlayerActor, _ *clientpb.SlgCityInfoReq) {
	msgSlgCityInfoHandler.slgCityService.HandleCityInfo(playerActor)
}
