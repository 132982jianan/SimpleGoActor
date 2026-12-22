package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgcity"
)

/*
奇幻英雄招募处理器
*/
type MsgSlgHeroRecruitHandler struct {
	slgCityService *slgcity.SlgCityService `inject:""` //执行内城建筑、队列、科技、训兵、医院与英雄养成逻辑
}

/*
功能: Handle 消耗英雄信物招募指定奇幻英雄并重算战力
*/
func (msgSlgHeroRecruitHandler *MsgSlgHeroRecruitHandler) Handle(playerActor *playeractor.PlayerActor, slgHeroRecruitReq *clientpb.SlgHeroRecruitReq) {
	msgSlgHeroRecruitHandler.slgCityService.HandleHeroRecruit(playerActor, slgHeroRecruitReq)
}
