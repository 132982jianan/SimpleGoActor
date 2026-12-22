package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgcity"
)

/*
内城队列加速处理器
*/
type MsgSlgQueueSpeedupHandler struct {
	slgCityService *slgcity.SlgCityService `inject:""` //执行内城建筑、队列、科技、训兵、医院与英雄养成逻辑
}

/*
功能: Handle 消耗加速道具缩短建筑、科研、造兵或治疗队列耗时
*/
func (msgSlgQueueSpeedupHandler *MsgSlgQueueSpeedupHandler) Handle(playerActor *playeractor.PlayerActor, slgQueueSpeedupReq *clientpb.SlgQueueSpeedupReq) {
	msgSlgQueueSpeedupHandler.slgCityService.HandleQueueSpeedup(playerActor, slgQueueSpeedupReq)
}
