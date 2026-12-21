package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
帝国王座与战略据点查询处理器
*/
type MsgSlgWonderInfoHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 查询当前服王座、关隘与圣坛占领归属信息
*/
func (msgSlgWonderInfoHandler *MsgSlgWonderInfoHandler) Handle(playerActor *playeractor.PlayerActor, _ *clientpb.SlgWonderInfoReq) {
	msgSlgWonderInfoHandler.slgWorldService.HandleWonderInfo(playerActor)
}
