package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
斥候侦查处理器
*/
type MsgSlgScoutHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 派出高速斥候侦查目标城池、资源点或据点并发送侦查邮件
*/
func (msgSlgScoutHandler *MsgSlgScoutHandler) Handle(playerActor *playeractor.PlayerActor, slgScoutReq *clientpb.SlgScoutReq) {
	msgSlgScoutHandler.slgWorldService.HandleScout(playerActor, slgScoutReq)
}
