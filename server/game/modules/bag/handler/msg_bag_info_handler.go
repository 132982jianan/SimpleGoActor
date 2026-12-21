package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/bag"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
背包道具查询处理器
*/
type MsgBagInfoHandler struct {
	bagService *bag.BagService `inject:""` //查询玩家背包全量道具与四资源余额
}

/*
功能: Handle 查询玩家全量背包道具与资源余额
*/
func (msgBagInfoHandler *MsgBagInfoHandler) Handle(playerActor *playeractor.PlayerActor, _ *clientpb.BagInfoReq) {
	msgBagInfoHandler.bagService.HandleBagInfo(playerActor)
}
