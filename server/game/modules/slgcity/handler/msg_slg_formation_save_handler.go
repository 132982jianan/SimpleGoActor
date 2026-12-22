package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgcity"
)

/*
英雄编队预设保存处理器
*/
type MsgSlgFormationSaveHandler struct {
	slgCityService *slgcity.SlgCityService `inject:""` //执行内城建筑、队列、科技、训兵、医院与英雄养成逻辑
}

/*
功能: Handle 保存玩家主副将与带兵比例编队预设
*/
func (msgSlgFormationSaveHandler *MsgSlgFormationSaveHandler) Handle(playerActor *playeractor.PlayerActor, slgFormationSaveReq *clientpb.SlgFormationSaveReq) {
	msgSlgFormationSaveHandler.slgCityService.HandleFormationSave(playerActor, slgFormationSaveReq)
}
