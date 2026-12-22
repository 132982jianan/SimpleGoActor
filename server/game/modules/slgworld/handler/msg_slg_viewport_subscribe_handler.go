package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
大地图视口订阅处理器
*/
type MsgSlgViewportSubscribeHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 更新玩家 AOI 视野范围与缩放 LOD 并推送首帧快照
*/
func (msgSlgViewportSubscribeHandler *MsgSlgViewportSubscribeHandler) Handle(playerActor *playeractor.PlayerActor, slgViewportSubscribeReq *clientpb.SlgViewportSubscribeReq) {
	msgSlgViewportSubscribeHandler.slgWorldService.HandleViewportSubscribe(playerActor, slgViewportSubscribeReq)
}
