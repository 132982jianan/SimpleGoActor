package manager

import (
	"sort"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/xls"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
背包与道具领域管理器，负责背包道具查询与资源箱、体力药水、和平护盾等道具消耗结算
*/
type BagManager struct {
	appConfig     *config.AppConfig     `inject:""` //读取当前节点配置与运行模式（normal/kvk）
	playerService *player.PlayerService `inject:""` //向客户端下发协议响应与状态推送，并同步主城元数据
}

/*
功能: HandleBagInfo 查询玩家全量背包道具与资源余额
*/
func (bagManager *BagManager) HandleBagInfo(playerActor *playeractor.PlayerActor) {
	// 1. 收集当前持有数量大于 0 的道具并按道具 ID 升序排列
	playerModel := playerActor.State.Player
	items := make([]*clientpb.ItemStack, 0, len(playerModel.Doc.Items))
	for itemID, count := range playerModel.Doc.Items {
		if count > 0 {
			items = append(items, &clientpb.ItemStack{ItemId: itemID, Count: count})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ItemId < items[j].ItemId })
	// 2. 向客户端回发完整背包道具列表
	bagManager.playerService.SendToActor(playerActor, clientpb.MsgId_BAG_INFO_RESP, &clientpb.BagInfoResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Items: items,
	})
}

/*
功能: HandleItemUse 使用背包道具（支持资源宝箱、体力药水、和平护盾等）
*/
func (bagManager *BagManager) HandleItemUse(playerActor *playeractor.PlayerActor, itemUseReq *clientpb.ItemUseReq) {
	// 1. 解析使用数量并校验道具配置、可使用性及背包库存
	playerModel := playerActor.State.Player
	itemID := itemUseReq.GetItemId()
	count := int64(itemUseReq.GetCount())
	if count <= 0 {
		count = 1
	}

	itemConfig := config.Tables().TbItemConfig.Get(itemID)
	if itemConfig == nil {
		bagManager.playerService.SendToActor(playerActor, clientpb.MsgId_ITEM_USE_RESP, &clientpb.ItemUseResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_FOUND,
		})
		return
	}
	if !itemConfig.Usable {
		bagManager.playerService.SendToActor(playerActor, clientpb.MsgId_ITEM_USE_RESP, &clientpb.ItemUseResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_USABLE,
		})
		return
	}
	if playerModel.ItemCount(itemID) < count {
		bagManager.playerService.SendToActor(playerActor, clientpb.MsgId_ITEM_USE_RESP, &clientpb.ItemUseResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}

	// 2. 按道具类型扣除库存并结算资源箱、体力恢复或和平护盾效果
	nowMillis := clock.NowMillis()
	changedItems := make([]*clientpb.ItemStack, 0, 2)

	switch itemConfig.ItemType {
	case xls.EItemType_slg_resource_box:
		playerModel.ConsumeItem(itemID, count)
		resourceItemID := int32(itemConfig.EffectParam1)
		resourceGain := itemConfig.EffectParam2 * count
		nextResourceCount := playerModel.AddItem(resourceItemID, resourceGain)
		changedItems = append(changedItems,
			&clientpb.ItemStack{ItemId: itemID, Count: playerModel.ItemCount(itemID)},
			&clientpb.ItemStack{ItemId: resourceItemID, Count: nextResourceCount},
		)
	case xls.EItemType_slg_stamina:
		playerModel.ConsumeItem(itemID, count)
		playerModel.RefreshStamina(nowMillis)
		playerModel.Doc.SlgData.Stamina += int32(itemConfig.EffectParam1 * count)
		maxStamina := config.Global().SlgStaminaMax
		if playerModel.Doc.SlgData.Stamina > maxStamina*2 {
			playerModel.Doc.SlgData.Stamina = maxStamina * 2
		}
		changedItems = append(changedItems, &clientpb.ItemStack{ItemId: itemID, Count: playerModel.ItemCount(itemID)})
	case xls.EItemType_slg_shield:
		playerModel.ConsumeItem(itemID, count)
		durationMillis := itemConfig.EffectParam1 * 1000 * count
		baseMillis := nowMillis
		if playerModel.Doc.SlgData.ShieldEndMs > baseMillis {
			baseMillis = playerModel.Doc.SlgData.ShieldEndMs
		}
		playerModel.Doc.SlgData.ShieldEndMs = baseMillis + durationMillis
		changedItems = append(changedItems, &clientpb.ItemStack{ItemId: itemID, Count: playerModel.ItemCount(itemID)})
		bagManager.playerService.SyncPowerAndCityMeta(playerActor)
	default:
		bagManager.playerService.SendToActor(playerActor, clientpb.MsgId_ITEM_USE_RESP, &clientpb.ItemUseResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_USABLE,
		})
		return
	}

	// 3. 标记脏数据并回发道具使用响应、背包增量与内城快照推送
	playerActor.State.Dirty = true
	bagManager.playerService.SendToActor(playerActor, clientpb.MsgId_ITEM_USE_RESP, &clientpb.ItemUseResp{
		Code:         clientpb.ErrorCode_ERROR_CODE_OK,
		ChangedItems: changedItems,
		Stamina:      playerModel.Doc.SlgData.Stamina,
		ShieldEndMs:  playerModel.Doc.SlgData.ShieldEndMs,
	})
	bagManager.playerService.SendToActor(playerActor, clientpb.MsgId_BAG_UPDATE_PUSH, &clientpb.BagUpdatePush{
		ChangedItems: changedItems,
	})
	bagManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
		City: playerModel.ToCitySnapshotProto(bagManager.appConfig.Node.IsKvkMode()),
	})
}
