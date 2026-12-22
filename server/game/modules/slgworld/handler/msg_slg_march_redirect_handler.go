package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
自由行军改道处理器
*/
type MsgSlgMarchRedirectHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 支持行军中途改道或 1Hz 战斗中拉扯走位与切换集火目标
*/
func (msgSlgMarchRedirectHandler *MsgSlgMarchRedirectHandler) Handle(playerActor *playeractor.PlayerActor, slgMarchRedirectReq *clientpb.SlgMarchRedirectReq) {
	msgSlgMarchRedirectHandler.slgWorldService.HandleMarchRedirect(playerActor, slgMarchRedirectReq)
}
