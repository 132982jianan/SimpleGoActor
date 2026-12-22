package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
派兵出征处理器
*/
type MsgSlgMarchCreateHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 统一受理 14 种 SLG 行军出征指令并扣除空闲兵力与体力
*/
func (msgSlgMarchCreateHandler *MsgSlgMarchCreateHandler) Handle(playerActor *playeractor.PlayerActor, slgMarchCreateReq *clientpb.SlgMarchCreateReq) {
	msgSlgMarchCreateHandler.slgWorldService.HandleMarchCreate(playerActor, slgMarchCreateReq)
}
