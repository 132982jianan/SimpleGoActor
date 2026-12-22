package bag

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/bag/manager"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
背包与道具领域对外唯一服务入口（内嵌于 PlayerActor 邮箱内串行执行）
*/
type BagService struct {
	bagManager *manager.BagManager `inject:""` //执行背包查询与道具消耗结算领域逻辑
}

/*
功能: HandleBagInfo 查询玩家全量背包道具与资源余额
*/
func (bagService *BagService) HandleBagInfo(playerActor *playeractor.PlayerActor) {
	bagService.bagManager.HandleBagInfo(playerActor)
}

/*
功能: HandleItemUse 使用背包道具（支持资源宝箱、体力药水、和平护盾等）
*/
func (bagService *BagService) HandleItemUse(playerActor *playeractor.PlayerActor, itemUseReq *clientpb.ItemUseReq) {
	bagService.bagManager.HandleItemUse(playerActor, itemUseReq)
}
