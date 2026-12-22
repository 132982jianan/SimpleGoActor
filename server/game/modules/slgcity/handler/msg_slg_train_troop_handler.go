package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgcity"
)

/*
兵营训兵处理器
*/
type MsgSlgTrainTroopHandler struct {
	slgCityService *slgcity.SlgCityService `inject:""` //执行内城建筑、队列、科技、训兵、医院与英雄养成逻辑
}

/*
功能: Handle 校验兵种解锁与资源后开启士兵训练队列
*/
func (msgSlgTrainTroopHandler *MsgSlgTrainTroopHandler) Handle(playerActor *playeractor.PlayerActor, slgTrainTroopReq *clientpb.SlgTrainTroopReq) {
	msgSlgTrainTroopHandler.slgCityService.HandleTrainTroop(playerActor, slgTrainTroopReq)
}
