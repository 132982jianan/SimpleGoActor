package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
行军加速处理器
*/
type MsgSlgMarchSpeedupHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 消耗行军加速卷轴缩短在外部队剩余行程时间
*/
func (msgSlgMarchSpeedupHandler *MsgSlgMarchSpeedupHandler) Handle(playerActor *playeractor.PlayerActor, slgMarchSpeedupReq *clientpb.SlgMarchSpeedupReq) {
	msgSlgMarchSpeedupHandler.slgWorldService.HandleMarchSpeedup(playerActor, slgMarchSpeedupReq)
}
