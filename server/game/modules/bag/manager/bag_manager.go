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
	player := playerActor.State.Player
	items := make([]*clientpb.ItemStack, 0, len(player.Doc.Items))
	for itemID, count := range player.Doc.Items {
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
func (bagManager *BagManager) HandleItemUse(playerActor *playeractor.PlayerActor, req *clientpb.ItemUseReq) {
	// 1. 解析使用数量并校验道具配置、可使用性及背包库存
	player := playerActor.State.Player
	itemID := req.GetItemId()
	count := int64(req.GetCount())
	if count <= 0 {
		count = 1
	}

	itemCfg := config.Tables().TbItemConfig.Get(itemID)
	if itemCfg == nil {
		bagManager.playerService.SendToActor(playerActor, clientpb.MsgId_ITEM_USE_RESP, &clientpb.ItemUseResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_FOUND,
		})
		return
	}
	if !itemCfg.Usable {
		bagManager.playerService.SendToActor(playerActor, clientpb.MsgId_ITEM_USE_RESP, &clientpb.ItemUseResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_USABLE,
		})
		return
	}
	if player.ItemCount(itemID) < count {
		bagManager.playerService.SendToActor(playerActor, clientpb.MsgId_ITEM_USE_RESP, &clientpb.ItemUseResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}

	// 2. 按道具类型扣除库存并结算资源箱、体力恢复或和平护盾效果
	nowMs := clock.NowMillis()
	changed := make([]*clientpb.ItemStack, 0, 2)

	switch itemCfg.ItemType {
	case xls.EItemType_slg_resource_box:
		player.ConsumeItem(itemID, count)
		resItemID := int32(itemCfg.EffectParam1)
		resGain := itemCfg.EffectParam2 * count
		nextRes := player.AddItem(resItemID, resGain)
		changed = append(changed,
			&clientpb.ItemStack{ItemId: itemID, Count: player.ItemCount(itemID)},
			&clientpb.ItemStack{ItemId: resItemID, Count: nextRes},
		)
	case xls.EItemType_slg_stamina:
		player.ConsumeItem(itemID, count)
		player.RefreshStamina(nowMs)
		player.Doc.SlgData.Stamina += int32(itemCfg.EffectParam1 * count)
		maxStamina := config.Global().SlgStaminaMax
		if player.Doc.SlgData.Stamina > maxStamina*2 {
			player.Doc.SlgData.Stamina = maxStamina * 2
		}
		changed = append(changed, &clientpb.ItemStack{ItemId: itemID, Count: player.ItemCount(itemID)})
	case xls.EItemType_slg_shield:
		player.ConsumeItem(itemID, count)
		durMs := itemCfg.EffectParam1 * 1000 * count
		baseMs := nowMs
		if player.Doc.SlgData.ShieldEndMs > baseMs {
			baseMs = player.Doc.SlgData.ShieldEndMs
		}
		player.Doc.SlgData.ShieldEndMs = baseMs + durMs
		changed = append(changed, &clientpb.ItemStack{ItemId: itemID, Count: player.ItemCount(itemID)})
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
		ChangedItems: changed,
		Stamina:      player.Doc.SlgData.Stamina,
		ShieldEndMs:  player.Doc.SlgData.ShieldEndMs,
	})
	bagManager.playerService.SendToActor(playerActor, clientpb.MsgId_BAG_UPDATE_PUSH, &clientpb.BagUpdatePush{
		ChangedItems: changed,
	})
	bagManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
		City: player.ToCitySnapshotProto(bagManager.appConfig.Node.IsKvkMode()),
	})
}
