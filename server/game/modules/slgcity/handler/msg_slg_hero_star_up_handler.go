package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgcity"
)

/*
英雄升星突破处理器
*/
type MsgSlgHeroStarUpHandler struct {
	slgCityService *slgcity.SlgCityService `inject:""` //执行内城建筑、队列、科技、训兵、医院与英雄养成逻辑
}

/*
功能: Handle 消耗英雄信物提升星级并重算属性战力
*/
func (msgSlgHeroStarUpHandler *MsgSlgHeroStarUpHandler) Handle(playerActor *playeractor.PlayerActor, slgHeroStarUpReq *clientpb.SlgHeroStarUpReq) {
	msgSlgHeroStarUpHandler.slgCityService.HandleHeroStarUp(playerActor, slgHeroStarUpReq)
}
