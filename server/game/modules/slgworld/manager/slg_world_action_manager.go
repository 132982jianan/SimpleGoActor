package manager

import (
	"encoding/json"
	"fmt"
	"math"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	dbplayer "simplegoactor/server/common/db/player"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
	playermodel "simplegoactor/server/game/modules/player/model"
	"simplegoactor/server/game/modules/slgrally"
	mapactor "simplegoactor/server/game/modules/slgworld/actor"
	worldmodel "simplegoactor/server/game/modules/slgworld/model"
	maputil "simplegoactor/server/game/modules/slgworld/util"
)

/*
大地图视口订阅、搜索、迁城、护盾、书签、奇观与集结前端交互领域管理器
*/
type SlgWorldActionManager struct {
	appConfig       *config.AppConfig         `inject:""` //读取当前游戏服 ID 与运行模式（normal/kvk）
	idService       *id.IDService             `inject:""` //为联盟集结队长与驰援盟友分配全局唯一大地图部队雪花 ID
	playerService   *player.PlayerService     `inject:""` //向客户端下发协议响应、主城快照并同步属性元数据
	slgRallyService *slgrally.SlgRallyService `inject:""` //调度联盟集结房间查询、创建、加入与解散退兵
}

/*
功能: mapActorID 构造本服唯一权威大地图 SlgMapActorID
*/
func (slgWorldActionManager *SlgWorldActionManager) mapActorID() mapactor.SlgMapActorID {
	return mapactor.SlgMapActorID{ServerID: slgWorldActionManager.appConfig.Node.EffectiveServerID()}
}

/*
功能: HandleViewportSubscribe 更新玩家大地图视口范围订阅并返回可见 AOI 桶内对象与部队快照
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleViewportSubscribe(playerActor *playeractor.PlayerActor, slgViewportSubscribeReq *clientpb.SlgViewportSubscribeReq) {
	// 1. 同步调用 SlgMapActor 刷新玩家视口 AOI 桶订阅并触发可见快照推送
	_, _ = actor.CallProto[*rpcpb.SlgMapViewportSubscribeAnswer](
		slgWorldActionManager.mapActorID(),
		&rpcpb.SlgMapViewportSubscribeAsk{
			PlayerId: playerActor.ID.PlayerID,
			MinX:     slgViewportSubscribeReq.GetMinX(),
			MinY:     slgViewportSubscribeReq.GetMinY(),
			MaxX:     slgViewportSubscribeReq.GetMaxX(),
			MaxY:     slgViewportSubscribeReq.GetMaxY(),
			ZoomLod:  slgViewportSubscribeReq.GetZoomLod(),
		},
	)
	// 2. 向客户端回发视口订阅确认响应与当前游戏服 ID
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_VIEWPORT_SUBSCRIBE_RESP, &clientpb.SlgViewportSubscribeResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		ServerId: slgWorldActionManager.appConfig.Node.EffectiveServerID(),
	})
}

/*
功能: HandleObjDetail 查询大地图单个静态实体（城池/矿点/野怪/圣坛）的详细信息
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleObjDetail(playerActor *playeractor.PlayerActor, slgObjDetailReq *clientpb.SlgObjDetailReq) {
	// 1. 同步调用 SlgMapActor 查询目标静态实体实时详情
	slgMapObjDetailAnswer, err := actor.CallProto[*rpcpb.SlgMapObjDetailAnswer](
		slgWorldActionManager.mapActorID(),
		&rpcpb.SlgMapObjDetailAsk{
			PlayerId: playerActor.ID.PlayerID,
			ObjId:    slgObjDetailReq.GetObjId(),
		},
	)
	if err != nil || slgMapObjDetailAnswer == nil || !slgMapObjDetailAnswer.GetOk() {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_OBJ_DETAIL_RESP, &clientpb.SlgObjDetailResp{
			Code: clientpb.ErrorCode_SLG_TARGET_INVALID,
		})
		return
	}
	// 2. 反序列化实体详情视图并回发客户端
	var mapObjDetail clientpb.SlgMapObjDetail
	_ = proto.Unmarshal(slgMapObjDetailAnswer.GetPayloadRaw(), &mapObjDetail)
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_OBJ_DETAIL_RESP, &clientpb.SlgObjDetailResp{
		Code:   clientpb.ErrorCode_ERROR_CODE_OK,
		Detail: &mapObjDetail,
	})
}

/*
功能: HandleMapSearch 按实体类型与等级在大地图范围内搜索最近目标坐标
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleMapSearch(playerActor *playeractor.PlayerActor, slgMapSearchReq *clientpb.SlgMapSearchReq) {
	// 1. 以玩家当前主城坐标为原点，调用 SlgMapActor 全图检索最近野外目标
	_, cityX, cityY := playerActor.State.Player.ActiveCityCoords(slgWorldActionManager.appConfig.Node.IsKvkMode())
	slgMapSearchNearestAnswer, err := actor.CallProto[*rpcpb.SlgMapSearchNearestAnswer](
		slgWorldActionManager.mapActorID(),
		&rpcpb.SlgMapSearchNearestAsk{
			PlayerId: playerActor.ID.PlayerID,
			ObjType:  int32(slgMapSearchReq.GetObjType()),
			Level:    slgMapSearchReq.GetLevel(),
			OriginX:  cityX,
			OriginY:  cityY,
		},
	)
	if err != nil || slgMapSearchNearestAnswer == nil || !slgMapSearchNearestAnswer.GetOk() {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MAP_SEARCH_RESP, &clientpb.SlgMapSearchResp{
			Code:  clientpb.ErrorCode_ERROR_CODE_OK,
			Found: false,
		})
		return
	}
	// 2. 反序列化最近目标简报并回发客户端
	var mapObjBrief clientpb.SlgMapObjBrief
	_ = proto.Unmarshal(slgMapSearchNearestAnswer.GetPayloadRaw(), &mapObjBrief)
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MAP_SEARCH_RESP, &clientpb.SlgMapSearchResp{
		Code:   clientpb.ErrorCode_ERROR_CODE_OK,
		Found:  true,
		Target: &mapObjBrief,
	})
}

/*
功能: HandleCityRelocate 处理玩家定点迁城或随机迁城请求并同步大地图主城坐标
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleCityRelocate(playerActor *playeractor.PlayerActor, slgCityRelocateReq *clientpb.SlgCityRelocateReq) {
	// 1. 按迁城模式映射消耗道具 ID 并预扣背包迁城令
	playerEntity := playerActor.State.Player
	itemID := int32(50201)
	if slgCityRelocateReq.GetRelocateMode() == 2 {
		itemID = 50202
	} else if slgCityRelocateReq.GetRelocateMode() == 3 {
		itemID = 50203
	}
	if !playerEntity.ConsumeItem(itemID, 1) {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_RELOCATE_RESP, &clientpb.SlgCityRelocateResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}
	// 2. 同步调用 SlgMapActor 校验落点并迁移主城，失败时自动退还迁城令
	slgMapRelocateCityAnswer, err := actor.CallProto[*rpcpb.SlgMapRelocateCityAnswer](slgWorldActionManager.mapActorID(), &rpcpb.SlgMapRelocateCityAsk{
		PlayerId:     playerEntity.Doc.PlayerID,
		RelocateMode: slgCityRelocateReq.GetRelocateMode(),
		TargetX:      slgCityRelocateReq.GetTargetX(),
		TargetY:      slgCityRelocateReq.GetTargetY(),
	})
	if err != nil || slgMapRelocateCityAnswer == nil || !slgMapRelocateCityAnswer.GetOk() {
		playerEntity.AddItem(itemID, 1)
		errorCode := clientpb.ErrorCode_SLG_RELOCATE_BLOCKED
		if slgMapRelocateCityAnswer != nil && slgMapRelocateCityAnswer.GetErrorCode() > 0 {
			errorCode = clientpb.ErrorCode(slgMapRelocateCityAnswer.GetErrorCode())
		}
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_RELOCATE_RESP, &clientpb.SlgCityRelocateResp{Code: errorCode})
		return
	}
	// 3. 回写新主城坐标、立即持久化并回发迁城结果与内城快照
	if slgWorldActionManager.appConfig.Node.IsKvkMode() {
		playerEntity.Doc.CrossCityX = slgMapRelocateCityAnswer.GetNewX()
		playerEntity.Doc.CrossCityY = slgMapRelocateCityAnswer.GetNewY()
	} else {
		playerEntity.Doc.SlgCityX = slgMapRelocateCityAnswer.GetNewX()
		playerEntity.Doc.SlgCityY = slgMapRelocateCityAnswer.GetNewY()
	}
	playerActor.State.Dirty = true
	slgWorldActionManager.playerService.SyncPowerAndCityMeta(playerActor)
	slgWorldActionManager.playerService.PersistActor(playerActor)

	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_RELOCATE_RESP, &clientpb.SlgCityRelocateResp{
		Code: clientpb.ErrorCode_ERROR_CODE_OK,
		NewX: slgMapRelocateCityAnswer.GetNewX(),
		NewY: slgMapRelocateCityAnswer.GetNewY(),
	})
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
		City: playerEntity.ToCitySnapshotProto(slgWorldActionManager.appConfig.Node.IsKvkMode()),
	})
}

/*
功能: HandlePeaceShield 消耗和平护盾道具为主城开启免战保护并同步大地图状态
*/
func (slgWorldActionManager *SlgWorldActionManager) HandlePeaceShield(playerActor *playeractor.PlayerActor, slgPeaceShieldReq *clientpb.SlgPeaceShieldReq) {
	// 1. 校验护盾道具配置与背包数量并扣除道具
	playerEntity := playerActor.State.Player
	itemID := slgPeaceShieldReq.GetItemId()
	if itemID <= 0 {
		itemID = 50101
	}
	itemConfig := config.Tables().TbItemConfig.Get(itemID)
	if itemConfig == nil || itemConfig.ItemType != 8 {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_PEACE_SHIELD_RESP, &clientpb.SlgPeaceShieldResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_FOUND,
		})
		return
	}
	if !playerEntity.ConsumeItem(itemID, 1) {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_PEACE_SHIELD_RESP, &clientpb.SlgPeaceShieldResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}
	// 2. 叠加延长主城护盾截止时间、同步大地图元数据并回发响应
	nowMillis := clock.NowMillis()
	baseMillis := nowMillis
	if playerEntity.Doc.SlgData.ShieldEndMs > baseMillis {
		baseMillis = playerEntity.Doc.SlgData.ShieldEndMs
	}
	playerEntity.Doc.SlgData.ShieldEndMs = baseMillis + itemConfig.EffectParam1*1000
	playerActor.State.Dirty = true
	slgWorldActionManager.playerService.SyncPowerAndCityMeta(playerActor)
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_PEACE_SHIELD_RESP, &clientpb.SlgPeaceShieldResp{
		Code:        clientpb.ErrorCode_ERROR_CODE_OK,
		ShieldEndMs: playerEntity.Doc.SlgData.ShieldEndMs,
	})
}

/*
功能: HandleBookmarkOp 处理大地图坐标收藏夹的查询、新增与删除请求
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleBookmarkOp(playerActor *playeractor.PlayerActor, slgBookmarkOpReq *clientpb.SlgBookmarkOpReq) {
	// 1. 按操作类型执行坐标书签新增或按 ID 删除并标记脏数据
	playerEntity := playerActor.State.Player
	switch slgBookmarkOpReq.GetOp() {
	case maputil.BookmarkOpAdd:
		bookmark := dbplayer.SlgBookmark{
			ID:       fmt.Sprintf("bm-%d", clock.NowMillis()),
			Label:    slgBookmarkOpReq.GetLabel(),
			ServerID: slgWorldActionManager.appConfig.Node.EffectiveServerID(),
			X:        slgBookmarkOpReq.GetX(),
			Y:        slgBookmarkOpReq.GetY(),
			Tag:      slgBookmarkOpReq.GetTag(),
		}
		playerEntity.Doc.SlgData.Bookmarks = append(playerEntity.Doc.SlgData.Bookmarks, bookmark)
		playerActor.State.Dirty = true
	case maputil.BookmarkOpDelete:
		keptBookmarks := playerEntity.Doc.SlgData.Bookmarks[:0]
		for _, bookmark := range playerEntity.Doc.SlgData.Bookmarks {
			if bookmark.ID != slgBookmarkOpReq.GetId() {
				keptBookmarks = append(keptBookmarks, bookmark)
			}
		}
		playerEntity.Doc.SlgData.Bookmarks = keptBookmarks
		playerActor.State.Dirty = true
	}
	// 2. 组装全量坐标书签列表视图并回发客户端
	bookmarksProto := make([]*clientpb.SlgBookmark, 0, len(playerEntity.Doc.SlgData.Bookmarks))
	for _, bookmark := range playerEntity.Doc.SlgData.Bookmarks {
		bookmarksProto = append(bookmarksProto, &clientpb.SlgBookmark{
			Id:       bookmark.ID,
			Label:    bookmark.Label,
			ServerId: bookmark.ServerID,
			X:        bookmark.X,
			Y:        bookmark.Y,
			Tag:      bookmark.Tag,
		})
	}
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_BOOKMARK_OP_RESP, &clientpb.SlgBookmarkOpResp{
		Code:      clientpb.ErrorCode_ERROR_CODE_OK,
		Bookmarks: bookmarksProto,
	})
}

/*
功能: HandleRallyList 查询本联盟当前进行中的全部集结列表详情
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleRallyList(playerActor *playeractor.PlayerActor) {
	// 1. 未加入联盟时直接返回空列表
	playerEntity := playerActor.State.Player
	if playerEntity.Doc.AllianceID <= 0 {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_LIST_RESP, &clientpb.SlgRallyListResp{
			Code: clientpb.ErrorCode_ERROR_CODE_OK,
		})
		return
	}
	// 2. 查询本联盟当前活跃集结详情列表并回发客户端
	rallies := slgWorldActionManager.slgRallyService.CallSlgRallyActorListByAlliance(playerEntity.Doc.AllianceID)
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_LIST_RESP, &clientpb.SlgRallyListResp{
		Code:    clientpb.ErrorCode_ERROR_CODE_OK,
		Rallies: rallies,
	})
}

/*
功能: HandleRallyCreate 扣除发起者兵力并在 SlgRallyActor 内创建联盟集结房间
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleRallyCreate(playerActor *playeractor.PlayerActor, slgRallyCreateReq *clientpb.SlgRallyCreateReq) {
	// 1. 校验玩家已入盟并权威解析目标实体坐标与名称
	playerEntity := playerActor.State.Player
	if playerEntity.Doc.AllianceID <= 0 {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	targetX := slgRallyCreateReq.GetTargetX()
	targetY := slgRallyCreateReq.GetTargetY()
	targetName := fmt.Sprintf("目标(%d,%d)", targetX, targetY)
	if slgRallyCreateReq.GetTargetObjId() > 0 {
		slgMapObjDetailAnswer, detailErr := actor.CallProto[*rpcpb.SlgMapObjDetailAnswer](
			slgWorldActionManager.mapActorID(),
			&rpcpb.SlgMapObjDetailAsk{ObjId: slgRallyCreateReq.GetTargetObjId()},
		)
		var mapObjDetail clientpb.SlgMapObjDetail
		if detailErr != nil || slgMapObjDetailAnswer == nil || !slgMapObjDetailAnswer.GetOk() || proto.Unmarshal(slgMapObjDetailAnswer.GetPayloadRaw(), &mapObjDetail) != nil || mapObjDetail.GetBrief() == nil {
			slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
				Code: clientpb.ErrorCode_SLG_TARGET_INVALID,
			})
			return
		}
		mapObjBrief := mapObjDetail.GetBrief()
		if (mapObjBrief.GetOwnerPlayerId() > 0 && mapObjBrief.GetOwnerPlayerId() == playerEntity.Doc.PlayerID) ||
			(mapObjBrief.GetAllianceId() > 0 && mapObjBrief.GetAllianceId() == playerEntity.Doc.AllianceID) {
			slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
				Code: clientpb.ErrorCode_SLG_TARGET_IS_ALLY,
			})
			return
		}
		targetX = mapObjBrief.GetX()
		targetY = mapObjBrief.GetY()
		if mapObjBrief.GetName() != "" {
			targetName = mapObjBrief.GetName()
		} else {
			targetName = fmt.Sprintf("目标(%d,%d)", targetX, targetY)
		}
	}
	if targetX < 0 || targetX >= worldmodel.DefaultMapSize || targetY < 0 || targetY >= worldmodel.DefaultMapSize {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
			Code: clientpb.ErrorCode_SLG_TARGET_INVALID,
		})
		return
	}

	// 2. 校验行军队列上限、英雄归属与空闲状态、主城兵力与带兵上限后预扣兵力并锁定统帅
	marchLimit := int32(playerEntity.AttrTable.Sum(15))
	if marchLimit < 2 {
		marchLimit = 2
	}
	if playerActor.State.ActiveMarchCount >= marchLimit {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
			Code: clientpb.ErrorCode_SLG_MARCH_LIMIT_REACHED,
		})
		return
	}
	units := make(map[int32]int32)
	var totalUnits int32
	for unitID, count := range slgRallyCreateReq.GetUnitId_2CountMap() {
		if count > 0 {
			if playerEntity.Doc.SlgData.IdleTroops[unitID] < count {
				slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
					Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
				})
				return
			}
			units[unitID] = count
			totalUnits += count
		}
	}
	if totalUnits <= 0 {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
		})
		return
	}
	heroIDs := make([]int32, 0, len(slgRallyCreateReq.GetHeroIds()))
	leadCap := int32(playerEntity.AttrTable.Sum(16)) + 3000
	for _, heroID := range slgRallyCreateReq.GetHeroIds() {
		heroDoc := playerEntity.Doc.SlgData.Heroes[heroID]
		if heroDoc == nil {
			slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
				Code: clientpb.ErrorCode_SLG_HERO_NOT_OWNED,
			})
			return
		}
		if heroDoc.DeployedTroopID != 0 {
			slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
				Code: clientpb.ErrorCode_SLG_HERO_DEPLOYED,
			})
			return
		}
		heroIDs = append(heroIDs, heroID)
		leadCap += playermodel.HeroLeadCapacity(heroDoc)
	}
	if totalUnits > leadCap && len(heroIDs) > 0 {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
		})
		return
	}
	leaderTroopID, err := slgWorldActionManager.idService.NextTroopID()
	if err != nil {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
			Code: clientpb.ErrorCode_ERROR_CODE_UNKNOWN,
		})
		return
	}
	for unitID, count := range units {
		playerEntity.Doc.SlgData.IdleTroops[unitID] -= count
		if playerEntity.Doc.SlgData.IdleTroops[unitID] <= 0 {
			delete(playerEntity.Doc.SlgData.IdleTroops, unitID)
		}
	}
	for _, heroID := range heroIDs {
		playerEntity.Doc.SlgData.Heroes[heroID].DeployedTroopID = leaderTroopID
	}

	// 3. 在联盟集结 Actor 内建房，失败时原地退回预扣兵力与统帅锁定，成功则同步主城快照
	isKvk := slgWorldActionManager.appConfig.Node.IsKvkMode()
	_, cityX, cityY := playerEntity.ActiveCityCoords(isKvk)
	warHallLevel := playerEntity.Doc.SlgData.Buildings[14]
	maxTroops := int32(20000 + warHallLevel*5000)

	attrSnapshotBytes, _ := json.Marshal(playerEntity.AttrTable.ToBattleSnapshot())
	slgRallyInfo, errorCode := slgWorldActionManager.slgRallyService.CallSlgRallyActorCreate(playerEntity.Doc.AllianceID, &rpcpb.SlgRallyCreateAsk{
		ServerId:        slgWorldActionManager.appConfig.Node.EffectiveServerID(),
		AllianceId:      playerEntity.Doc.AllianceID,
		AllianceTag:     playerEntity.Doc.AllianceTag,
		HomeSectorId:    playerEntity.Doc.HomeSectorID,
		LeaderPlayerId:  playerEntity.Doc.PlayerID,
		LeaderName:      playerEntity.Doc.Nickname,
		LeaderCityX:     cityX,
		LeaderCityY:     cityY,
		TargetObjId:     slgRallyCreateReq.GetTargetObjId(),
		TargetTroopId:   slgRallyCreateReq.GetTargetTroopId(),
		TargetName:      targetName,
		TargetX:         targetX,
		TargetY:         targetY,
		PrepareSec:      slgRallyCreateReq.GetPrepareSec(),
		MaxTroops:       maxTroops,
		HeroIds:         heroIDs,
		Units:           units,
		AttrSnapshotRaw: attrSnapshotBytes,
		LeaderTroopId:   leaderTroopID,
	})
	if errorCode != clientpb.ErrorCode_ERROR_CODE_OK {
		for unitID, count := range units {
			playerEntity.Doc.SlgData.IdleTroops[unitID] += count
		}
		for _, heroID := range heroIDs {
			playerEntity.Doc.SlgData.Heroes[heroID].DeployedTroopID = 0
		}
	} else {
		playerActor.State.ActiveMarchCount++
		playerActor.State.Dirty = true
		slgWorldActionManager.playerService.SyncPowerAndCityMeta(playerActor)
	}
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
		Code:  errorCode,
		Rally: slgRallyInfo,
	})
	if errorCode == clientpb.ErrorCode_ERROR_CODE_OK {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
			City: playerEntity.ToCitySnapshotProto(isKvk),
		})
	}
}

/*
功能: HandleRallyJoin 校验并预扣参与者兵力与统帅，登记集结房间后在大地图派出真实驰援行军部队奔赴队长主城汇合
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleRallyJoin(playerActor *playeractor.PlayerActor, slgRallyJoinReq *clientpb.SlgRallyJoinReq) {
	// 1. 校验玩家联盟归属、出征队列上限、城内空闲兵力与统帅可用状态
	playerEntity := playerActor.State.Player
	if playerEntity.Doc.AllianceID <= 0 {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	marchLimit := int32(playerEntity.AttrTable.Sum(15))
	if marchLimit < 2 {
		marchLimit = 2
	}
	if playerActor.State.ActiveMarchCount >= marchLimit {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
			Code: clientpb.ErrorCode_SLG_MARCH_LIMIT_REACHED,
		})
		return
	}
	units := make(map[int32]int32)
	var totalUnits int32
	for unitID, count := range slgRallyJoinReq.GetUnitId_2CountMap() {
		if count > 0 {
			if playerEntity.Doc.SlgData.IdleTroops[unitID] < count {
				slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
					Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
				})
				return
			}
			units[unitID] = count
			totalUnits += count
		}
	}
	if totalUnits <= 0 {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
		})
		return
	}
	heroIDs := make([]int32, 0, len(slgRallyJoinReq.GetHeroIds()))
	leadCap := int32(playerEntity.AttrTable.Sum(16)) + 3000
	for _, heroID := range slgRallyJoinReq.GetHeroIds() {
		heroDoc := playerEntity.Doc.SlgData.Heroes[heroID]
		if heroDoc == nil {
			slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
				Code: clientpb.ErrorCode_SLG_HERO_NOT_OWNED,
			})
			return
		}
		if heroDoc.DeployedTroopID != 0 {
			slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
				Code: clientpb.ErrorCode_SLG_HERO_DEPLOYED,
			})
			return
		}
		heroIDs = append(heroIDs, heroID)
		leadCap += playermodel.HeroLeadCapacity(heroDoc)
	}
	if totalUnits > leadCap && len(heroIDs) > 0 {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
		})
		return
	}

	// 2. 分配大地图驰援部队 ID、预扣兵力与锁定统帅，向 SlgRallyActor 报名并获取队长主城坐标
	troopID, err := slgWorldActionManager.idService.NextTroopID()
	if err != nil {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
			Code: clientpb.ErrorCode_ERROR_CODE_UNKNOWN,
		})
		return
	}
	for unitID, count := range units {
		playerEntity.Doc.SlgData.IdleTroops[unitID] -= count
		if playerEntity.Doc.SlgData.IdleTroops[unitID] <= 0 {
			delete(playerEntity.Doc.SlgData.IdleTroops, unitID)
		}
	}
	for _, heroID := range heroIDs {
		playerEntity.Doc.SlgData.Heroes[heroID].DeployedTroopID = troopID
	}

	isKvk := slgWorldActionManager.appConfig.Node.IsKvkMode()
	_, cityX, cityY := playerEntity.ActiveCityCoords(isKvk)
	attrSnapshot := playerEntity.AttrTable.ToBattleSnapshot()
	attrSnapshotBytes, _ := json.Marshal(attrSnapshot)
	rallyJoinResult, errorCode := slgWorldActionManager.slgRallyService.CallSlgRallyActorJoin(slgRallyJoinReq.GetRallyId(), &rpcpb.SlgRallyJoinAsk{
		PlayerId:        playerEntity.Doc.PlayerID,
		Nickname:        playerEntity.Doc.Nickname,
		AllianceId:      playerEntity.Doc.AllianceID,
		HeroIds:         heroIDs,
		Units:           units,
		HomeCityX:       cityX,
		HomeCityY:       cityY,
		AttrSnapshotRaw: attrSnapshotBytes,
		TroopId:         troopID,
	})
	if errorCode != clientpb.ErrorCode_ERROR_CODE_OK || rallyJoinResult == nil {
		for unitID, count := range units {
			playerEntity.Doc.SlgData.IdleTroops[unitID] += count
		}
		for _, heroID := range heroIDs {
			playerEntity.Doc.SlgData.Heroes[heroID].DeployedTroopID = 0
		}
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
			Code: errorCode,
		})
		return
	}

	// 3. 在 SlgMapActor 真实落位驰援部队（SLG_MARCH_RALLY_JOIN 金色光轨奔赴队长主城），落队失败则同步撤销集结报名与兵力预扣
	terrainMap := worldmodel.SharedTerrainMap()
	waypoints := worldmodel.FindPath(terrainMap, cityX, cityY, rallyJoinResult.LeaderCityX, rallyJoinResult.LeaderCityY, false)
	primaryClass, rangeX100, baseSpeed, baseLoad := maputil.LookupUnitStats(units)
	speed := baseSpeed * (1.0 + float64(attrSnapshot.MarchSpeedBps)/10000.0)
	loadCap := int64(math.Round(float64(baseLoad) * (1.0 + float64(attrSnapshot.LoadCapBps)/10000.0)))
	pathDist := worldmodel.PathLengthTiles(waypoints)
	nowMillis := clock.NowMillis()
	troopDoc := &db.DbSlgTroop{
		TroopID:              troopID,
		OwnerPlayerID:        playerEntity.Doc.PlayerID,
		OwnerName:            fmt.Sprintf("%s(驰援集结)", playerEntity.Doc.Nickname),
		AllianceID:           playerEntity.Doc.AllianceID,
		AllianceTag:          playerEntity.Doc.AllianceTag,
		HomeSectorID:         playerEntity.Doc.HomeSectorID,
		HomeCityX:            cityX,
		HomeCityY:            cityY,
		MarchType:            int32(clientpb.SlgMarchType_SLG_MARCH_RALLY_JOIN),
		State:                int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
		PrimaryUnitClass:     primaryClass,
		HeroIDs:              heroIDs,
		Units:                units,
		InitialUnits:         maputil.CloneInt32Map(units),
		CurX100:              cityX * 100,
		CurY100:              cityY * 100,
		TargetX:              rallyJoinResult.LeaderCityX,
		TargetY:              rallyJoinResult.LeaderCityY,
		RallyID:              slgRallyJoinReq.GetRallyId(),
		AttackRangeX100:      rangeX100,
		MoveSpeedTilesPerSec: speed,
		Waypoints:            waypoints,
		DepartTimeMs:         nowMillis,
		ArriveTimeMs:         nowMillis + int64(math.Max(600, pathDist/speed*1000)),
		LastTickMs:           nowMillis,
		LoadCap:              loadCap,
		AttrSnapshot:         attrSnapshot,
	}
	troopBytes, _ := json.Marshal(troopDoc)
	slgMapSpawnTroopAnswer, spawnErr := actor.CallProto[*rpcpb.SlgMapSpawnTroopAnswer](
		slgWorldActionManager.mapActorID(),
		&rpcpb.SlgMapSpawnTroopAsk{
			PlayerId:  playerEntity.Doc.PlayerID,
			TroopJson: troopBytes,
		},
	)
	if spawnErr != nil || slgMapSpawnTroopAnswer == nil || !slgMapSpawnTroopAnswer.GetOk() {
		slgWorldActionManager.slgRallyService.PostSlgRallyActorLeave(slgRallyJoinReq.GetRallyId(), playerEntity.Doc.PlayerID, troopID)
		for unitID, count := range units {
			playerEntity.Doc.SlgData.IdleTroops[unitID] += count
		}
		for _, heroID := range heroIDs {
			playerEntity.Doc.SlgData.Heroes[heroID].DeployedTroopID = 0
		}
		spawnCode := clientpb.ErrorCode_ERROR_CODE_UNKNOWN
		if slgMapSpawnTroopAnswer != nil && slgMapSpawnTroopAnswer.GetErrorCode() > 0 {
			spawnCode = clientpb.ErrorCode(slgMapSpawnTroopAnswer.GetErrorCode())
		}
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
			Code: spawnCode,
		})
		return
	}

	// 4. 累加出征队列计数、回发加入集结响应并即时推送内城兵力与统帅快照
	playerActor.State.ActiveMarchCount++
	playerActor.State.Dirty = true
	slgWorldActionManager.playerService.SyncPowerAndCityMeta(playerActor)
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Rally: rallyJoinResult.RallyInfo,
	})
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
		City: playerEntity.ToCitySnapshotProto(isKvk),
	})
}

/*
功能: HandleRallyKickOrCancel 处理集结队长踢人或解散集结并安全退还全部成员兵力
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleRallyKickOrCancel(playerActor *playeractor.PlayerActor, slgRallyKickOrCancelReq *clientpb.SlgRallyKickOrCancelReq) {
	slgRallyInfo, errorCode := slgWorldActionManager.slgRallyService.CallSlgRallyActorKickOrCancel(slgRallyKickOrCancelReq.GetRallyId(), playerActor.ID.PlayerID, slgRallyKickOrCancelReq.GetCancelAll(), slgRallyKickOrCancelReq.GetTargetPlayerId())
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_KICK_CANCEL_RESP, &clientpb.SlgRallyKickOrCancelResp{
		Code:  errorCode,
		Rally: slgRallyInfo,
	})
}

/*
功能: HandleWonderInfo 查询大地图中央王座、关隘与圣坛等战略建筑占领归属信息
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleWonderInfo(playerActor *playeractor.PlayerActor) {
	// 1. 同步调用 SlgMapActor 查询全服王座、关隘与圣坛实时占领归属
	slgMapWonderInfoAnswer, err := actor.CallProto[*rpcpb.SlgMapWonderInfoAnswer](
		slgWorldActionManager.mapActorID(),
		&rpcpb.SlgMapWonderInfoAsk{PlayerId: playerActor.ID.PlayerID},
	)
	if err != nil || slgMapWonderInfoAnswer == nil || !slgMapWonderInfoAnswer.GetOk() {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_WONDER_INFO_RESP, &clientpb.SlgWonderInfoResp{
			Code: clientpb.ErrorCode_ERROR_CODE_UNKNOWN,
		})
		return
	}
	// 2. 反序列化奇观信息响应并回发客户端
	var slgWonderInfoResp clientpb.SlgWonderInfoResp
	_ = proto.Unmarshal(slgMapWonderInfoAnswer.GetPayloadRaw(), &slgWonderInfoResp)
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_WONDER_INFO_RESP, &slgWonderInfoResp)
}
