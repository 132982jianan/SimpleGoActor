package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgcity"
)

/*
内城资源收取处理器
*/
type MsgSlgResourceCollectHandler struct {
	slgCityService *slgcity.SlgCityService `inject:""` //执行内城建筑、队列、科技、训兵、医院与英雄养成逻辑
}

/*
功能: Handle 收取农田、伐木场、采石场或金矿累计产出
*/
func (msgSlgResourceCollectHandler *MsgSlgResourceCollectHandler) Handle(playerActor *playeractor.PlayerActor, slgResourceCollectReq *clientpb.SlgResourceCollectReq) {
	msgSlgResourceCollectHandler.slgCityService.HandleResourceCollect(playerActor, slgResourceCollectReq)
}
