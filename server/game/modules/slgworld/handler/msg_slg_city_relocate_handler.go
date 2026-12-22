package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
本服主城迁城处理器
*/
type MsgSlgCityRelocateHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 消耗迁城道具执行本服随机、定点或新手主城搬迁
*/
func (msgSlgCityRelocateHandler *MsgSlgCityRelocateHandler) Handle(playerActor *playeractor.PlayerActor, slgCityRelocateReq *clientpb.SlgCityRelocateReq) {
	msgSlgCityRelocateHandler.slgWorldService.HandleCityRelocate(playerActor, slgCityRelocateReq)
}
