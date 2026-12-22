package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/bag"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
背包道具使用处理器
*/
type MsgItemUseHandler struct {
	bagService *bag.BagService `inject:""` //执行背包资源宝箱、体力药水与和平护盾道具使用
}

/*
功能: Handle 使用背包道具并下发背包与内城增量推送
*/
func (msgItemUseHandler *MsgItemUseHandler) Handle(playerActor *playeractor.PlayerActor, itemUseReq *clientpb.ItemUseReq) {
	msgItemUseHandler.bagService.HandleItemUse(playerActor, itemUseReq)
}
