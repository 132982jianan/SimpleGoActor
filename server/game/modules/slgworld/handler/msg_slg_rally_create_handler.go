package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
发起联盟集结处理器
*/
type MsgSlgRallyCreateHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 校验兵力并创建联盟集结单等待盟友汇合
*/
func (msgSlgRallyCreateHandler *MsgSlgRallyCreateHandler) Handle(playerActor *playeractor.PlayerActor, slgRallyCreateReq *clientpb.SlgRallyCreateReq) {
	msgSlgRallyCreateHandler.slgWorldService.HandleRallyCreate(playerActor, slgRallyCreateReq)
}
