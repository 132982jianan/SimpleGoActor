package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
坐标书签操作处理器
*/
type MsgSlgBookmarkOpHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 查询、新增或删除大地图坐标书签
*/
func (msgSlgBookmarkOpHandler *MsgSlgBookmarkOpHandler) Handle(playerActor *playeractor.PlayerActor, slgBookmarkOpReq *clientpb.SlgBookmarkOpReq) {
	msgSlgBookmarkOpHandler.slgWorldService.HandleBookmarkOp(playerActor, slgBookmarkOpReq)
}
