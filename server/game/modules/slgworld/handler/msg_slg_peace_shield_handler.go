package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
主城和平护盾处理器
*/
type MsgSlgPeaceShieldHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 消耗护盾道具激活或延长主城免战保护时间
*/
func (msgSlgPeaceShieldHandler *MsgSlgPeaceShieldHandler) Handle(playerActor *playeractor.PlayerActor, slgPeaceShieldReq *clientpb.SlgPeaceShieldReq) {
	msgSlgPeaceShieldHandler.slgWorldService.HandlePeaceShield(playerActor, slgPeaceShieldReq)
}
