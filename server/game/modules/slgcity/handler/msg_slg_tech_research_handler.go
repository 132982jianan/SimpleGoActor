package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgcity"
)

/*
学院科技研发处理器
*/
type MsgSlgTechResearchHandler struct {
	slgCityService *slgcity.SlgCityService `inject:""` //执行内城建筑、队列、科技、训兵、医院与英雄养成逻辑
}

/*
功能: Handle 校验学院等级与前置科技后开启科研队列
*/
func (msgSlgTechResearchHandler *MsgSlgTechResearchHandler) Handle(playerActor *playeractor.PlayerActor, slgTechResearchReq *clientpb.SlgTechResearchReq) {
	msgSlgTechResearchHandler.slgCityService.HandleTechResearch(playerActor, slgTechResearchReq)
}
