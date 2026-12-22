package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
集结踢人与解散处理器
*/
type MsgSlgRallyKickCancelHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 由队长踢出指定集结成员或解散整个集结
*/
func (msgSlgRallyKickCancelHandler *MsgSlgRallyKickCancelHandler) Handle(playerActor *playeractor.PlayerActor, slgRallyKickOrCancelReq *clientpb.SlgRallyKickOrCancelReq) {
	msgSlgRallyKickCancelHandler.slgWorldService.HandleRallyKickOrCancel(playerActor, slgRallyKickOrCancelReq)
}
