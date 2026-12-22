package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
加入联盟集结处理器
*/
type MsgSlgRallyJoinHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 派兵汇合指定联盟集结共同出击
*/
func (msgSlgRallyJoinHandler *MsgSlgRallyJoinHandler) Handle(playerActor *playeractor.PlayerActor, slgRallyJoinReq *clientpb.SlgRallyJoinReq) {
	msgSlgRallyJoinHandler.slgWorldService.HandleRallyJoin(playerActor, slgRallyJoinReq)
}
