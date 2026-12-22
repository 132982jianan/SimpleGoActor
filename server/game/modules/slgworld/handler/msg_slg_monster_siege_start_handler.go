package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
兽潮攻城触发处理器
*/
type MsgSlgMonsterSiegeStartHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 生成反向行军暗影兽潮波次进攻主城并触发红光敌袭告警
*/
func (msgSlgMonsterSiegeStartHandler *MsgSlgMonsterSiegeStartHandler) Handle(playerActor *playeractor.PlayerActor, slgMonsterSiegeStartReq *clientpb.SlgMonsterSiegeStartReq) {
	msgSlgMonsterSiegeStartHandler.slgWorldService.HandleMonsterSiegeStart(playerActor, slgMonsterSiegeStartReq)
}
