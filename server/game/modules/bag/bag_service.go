package bag

import (
	"sort"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
背包与道具领域对外唯一服务入口（内嵌于 PlayerActor 邮箱内串行执行）
*/
type BagService struct {
	appConfig     *config.AppConfig     `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	playerService *player.PlayerService `inject:""` //调度 PlayerActor 回发客户端消息、更新数据与持久化主档
}

/*
功能: HandleBagInfo 查询玩家全量背包道具与资源余额
*/
func (bagService *BagService) HandleBagInfo(playerActor *playeractor.PlayerActor) {
	player := playerActor.State.Player
	items := make([]*clientpb.ItemStack, 0, len(player.Doc.Items))
	for itemID, count := range player.Doc.Items {
		if count > 0 {
			items = append(items, &clientpb.ItemStack{ItemId: itemID, Count: count})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ItemId < items[j].ItemId })
	bagService.playerService.SendToActor(playerActor, clientpb.MsgId_BAG_INFO_RESP, &clientpb.BagInfoResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Items: items,
	})
}

/*
功能: HandleItemUse 使用背包道具（支持资源宝箱、体力药水、和平护盾等）
*/
func (bagService *BagService) HandleItemUse(playerActor *playeractor.PlayerActor, req *clientpb.ItemUseReq) {
	player := playerActor.State.Player
	itemID := req.GetItemId()
	count := int64(req.GetCount())
	if count <= 0 {
		count = 1
	}

	itemCfg := config.Tables().TbItemConfig.Get(itemID)
	if itemCfg == nil {
		bagService.playerService.SendToActor(playerActor, clientpb.MsgId_ITEM_USE_RESP, &clientpb.ItemUseResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_FOUND,
		})
		return
	}
	if !itemCfg.Usable {
		bagService.playerService.SendToActor(playerActor, clientpb.MsgId_ITEM_USE_RESP, &clientpb.ItemUseResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_USABLE,
		})
		return
	}
	if player.ItemCount(itemID) < count {
		bagService.playerService.SendToActor(playerActor, clientpb.MsgId_ITEM_USE_RESP, &clientpb.ItemUseResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}

	nowMs := clock.NowMillis()
	changed := make([]*clientpb.ItemStack, 0, 2)

	switch itemCfg.ItemType {
	case 14: // SLG 资源宝箱
		player.ConsumeItem(itemID, count)
		resItemID := int32(itemCfg.EffectParam1)
		resGain := itemCfg.EffectParam2 * count
		nextRes := player.AddItem(resItemID, resGain)
		changed = append(changed,
			&clientpb.ItemStack{ItemId: itemID, Count: player.ItemCount(itemID)},
			&clientpb.ItemStack{ItemId: resItemID, Count: nextRes},
		)
	case 10: // 体力药水
		player.ConsumeItem(itemID, count)
		player.RefreshStamina(nowMs)
		player.Doc.SlgData.Stamina += int32(itemCfg.EffectParam1 * count)
		maxStamina := config.Global().SlgStaminaMax
		if player.Doc.SlgData.Stamina > maxStamina*2 {
			player.Doc.SlgData.Stamina = maxStamina * 2
		}
		changed = append(changed, &clientpb.ItemStack{ItemId: itemID, Count: player.ItemCount(itemID)})
	case 8: // 和平护盾
		player.ConsumeItem(itemID, count)
		durMs := itemCfg.EffectParam1 * 1000 * count
		baseMs := nowMs
		if player.Doc.SlgData.ShieldEndMs > baseMs {
			baseMs = player.Doc.SlgData.ShieldEndMs
		}
		player.Doc.SlgData.ShieldEndMs = baseMs + durMs
		changed = append(changed, &clientpb.ItemStack{ItemId: itemID, Count: player.ItemCount(itemID)})
		bagService.playerService.SyncPowerAndCityMeta(playerActor)
	default:
		bagService.playerService.SendToActor(playerActor, clientpb.MsgId_ITEM_USE_RESP, &clientpb.ItemUseResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_USABLE,
		})
		return
	}

	playerActor.State.Dirty = true
	bagService.playerService.SendToActor(playerActor, clientpb.MsgId_ITEM_USE_RESP, &clientpb.ItemUseResp{
		Code:         clientpb.ErrorCode_ERROR_CODE_OK,
		ChangedItems: changed,
		Stamina:      player.Doc.SlgData.Stamina,
		ShieldEndMs:  player.Doc.SlgData.ShieldEndMs,
	})
	bagService.playerService.SendToActor(playerActor, clientpb.MsgId_BAG_UPDATE_PUSH, &clientpb.BagUpdatePush{
		ChangedItems: changed,
	})
	bagService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
		City: player.ToCitySnapshotProto(bagService.appConfig.Node.IsKvkMode()),
	})
}
