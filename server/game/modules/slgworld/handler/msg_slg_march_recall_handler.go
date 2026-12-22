package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
部队撤军回城处理器
*/
type MsgSlgMarchRecallHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 召回野外行军、采集或交战中脱战撤回主城
*/
func (msgSlgMarchRecallHandler *MsgSlgMarchRecallHandler) Handle(playerActor *playeractor.PlayerActor, slgMarchRecallReq *clientpb.SlgMarchRecallReq) {
	msgSlgMarchRecallHandler.slgWorldService.HandleMarchRecall(playerActor, slgMarchRecallReq)
}
