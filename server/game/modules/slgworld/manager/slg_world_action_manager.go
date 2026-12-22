package manager

import (
	"encoding/json"
	"fmt"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	dbplayer "simplegoactor/server/common/db/player"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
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
func (slgWorldActionManager *SlgWorldActionManager) HandleViewportSubscribe(playerActor *playeractor.PlayerActor, req *clientpb.SlgViewportSubscribeReq) {
	// 1. 同步调用 SlgMapActor 刷新玩家视口 AOI 桶订阅并触发可见快照推送
	_, _ = actor.CallProto[*rpcpb.SlgMapViewportSubscribeAnswer](
		slgWorldActionManager.mapActorID(),
		&rpcpb.SlgMapViewportSubscribeAsk{
			PlayerId: playerActor.ID.PlayerID,
			MinX:     req.GetMinX(),
			MinY:     req.GetMinY(),
			MaxX:     req.GetMaxX(),
			MaxY:     req.GetMaxY(),
			ZoomLod:  req.GetZoomLod(),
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
func (slgWorldActionManager *SlgWorldActionManager) HandleObjDetail(playerActor *playeractor.PlayerActor, req *clientpb.SlgObjDetailReq) {
	// 1. 同步调用 SlgMapActor 查询目标静态实体实时详情
	ans, err := actor.CallProto[*rpcpb.SlgMapObjDetailAnswer](
		slgWorldActionManager.mapActorID(),
		&rpcpb.SlgMapObjDetailAsk{
			PlayerId: playerActor.ID.PlayerID,
			ObjId:    req.GetObjId(),
		},
	)
	if err != nil || ans == nil || !ans.GetOk() {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_OBJ_DETAIL_RESP, &clientpb.SlgObjDetailResp{
			Code: clientpb.ErrorCode_SLG_TARGET_INVALID,
		})
		return
	}
	// 2. 反序列化实体详情视图并回发客户端
	var detail clientpb.SlgMapObjDetail
	_ = proto.Unmarshal(ans.GetPayloadRaw(), &detail)
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_OBJ_DETAIL_RESP, &clientpb.SlgObjDetailResp{
		Code:   clientpb.ErrorCode_ERROR_CODE_OK,
		Detail: &detail,
	})
}

/*
功能: HandleMapSearch 按实体类型与等级在大地图范围内搜索最近目标坐标
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleMapSearch(playerActor *playeractor.PlayerActor, req *clientpb.SlgMapSearchReq) {
	// 1. 以玩家当前主城坐标为原点，调用 SlgMapActor 全图检索最近野外目标
	_, cityX, cityY := playerActor.State.Player.ActiveCityCoords(slgWorldActionManager.appConfig.Node.IsKvkMode())
	ans, err := actor.CallProto[*rpcpb.SlgMapSearchNearestAnswer](
		slgWorldActionManager.mapActorID(),
		&rpcpb.SlgMapSearchNearestAsk{
			PlayerId: playerActor.ID.PlayerID,
			ObjType:  int32(req.GetObjType()),
			Level:    req.GetLevel(),
			OriginX:  cityX,
			OriginY:  cityY,
		},
	)
	if err != nil || ans == nil || !ans.GetOk() {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MAP_SEARCH_RESP, &clientpb.SlgMapSearchResp{
			Code:  clientpb.ErrorCode_ERROR_CODE_OK,
			Found: false,
		})
		return
	}
	// 2. 反序列化最近目标简报并回发客户端
	var brief clientpb.SlgMapObjBrief
	_ = proto.Unmarshal(ans.GetPayloadRaw(), &brief)
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MAP_SEARCH_RESP, &clientpb.SlgMapSearchResp{
		Code:   clientpb.ErrorCode_ERROR_CODE_OK,
		Found:  true,
		Target: &brief,
	})
}

/*
功能: HandleCityRelocate 处理玩家定点迁城或随机迁城请求并同步大地图主城坐标
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleCityRelocate(playerActor *playeractor.PlayerActor, req *clientpb.SlgCityRelocateReq) {
	// 1. 按迁城模式映射消耗道具 ID 并预扣背包迁城令
	player := playerActor.State.Player
	itemID := int32(50201)
	if req.GetRelocateMode() == 2 {
		itemID = 50202
	} else if req.GetRelocateMode() == 3 {
		itemID = 50203
	}
	if !player.ConsumeItem(itemID, 1) {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_RELOCATE_RESP, &clientpb.SlgCityRelocateResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}
	// 2. 同步调用 SlgMapActor 校验落点并迁移主城，失败时自动退还迁城令
	ans, err := actor.CallProto[*rpcpb.SlgMapRelocateCityAnswer](slgWorldActionManager.mapActorID(), &rpcpb.SlgMapRelocateCityAsk{
		PlayerId:     player.Doc.PlayerID,
		RelocateMode: req.GetRelocateMode(),
		TargetX:      req.GetTargetX(),
		TargetY:      req.GetTargetY(),
	})
	if err != nil || ans == nil || !ans.GetOk() {
		player.AddItem(itemID, 1)
		code := clientpb.ErrorCode_SLG_RELOCATE_BLOCKED
		if ans != nil && ans.GetErrorCode() > 0 {
			code = clientpb.ErrorCode(ans.GetErrorCode())
		}
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_RELOCATE_RESP, &clientpb.SlgCityRelocateResp{Code: code})
		return
	}
	// 3. 回写新主城坐标、立即持久化并回发迁城结果与内城快照
	if slgWorldActionManager.appConfig.Node.IsKvkMode() {
		player.Doc.CrossCityX = ans.GetNewX()
		player.Doc.CrossCityY = ans.GetNewY()
	} else {
		player.Doc.SlgCityX = ans.GetNewX()
		player.Doc.SlgCityY = ans.GetNewY()
	}
	playerActor.State.Dirty = true
	slgWorldActionManager.playerService.SyncPowerAndCityMeta(playerActor)
	slgWorldActionManager.playerService.PersistActor(playerActor)

	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_RELOCATE_RESP, &clientpb.SlgCityRelocateResp{
		Code: clientpb.ErrorCode_ERROR_CODE_OK,
		NewX: ans.GetNewX(),
		NewY: ans.GetNewY(),
	})
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
		City: player.ToCitySnapshotProto(slgWorldActionManager.appConfig.Node.IsKvkMode()),
	})
}

/*
功能: HandlePeaceShield 消耗和平护盾道具为主城开启免战保护并同步大地图状态
*/
func (slgWorldActionManager *SlgWorldActionManager) HandlePeaceShield(playerActor *playeractor.PlayerActor, req *clientpb.SlgPeaceShieldReq) {
	// 1. 校验护盾道具配置与背包数量并扣除道具
	player := playerActor.State.Player
	itemID := req.GetItemId()
	if itemID <= 0 {
		itemID = 50101
	}
	itemCfg := config.Tables().TbItemConfig.Get(itemID)
	if itemCfg == nil || itemCfg.ItemType != 8 {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_PEACE_SHIELD_RESP, &clientpb.SlgPeaceShieldResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_FOUND,
		})
		return
	}
	if !player.ConsumeItem(itemID, 1) {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_PEACE_SHIELD_RESP, &clientpb.SlgPeaceShieldResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}
	// 2. 叠加延长主城护盾截止时间、同步大地图元数据并回发响应
	nowMs := clock.NowMillis()
	baseMs := nowMs
	if player.Doc.SlgData.ShieldEndMs > baseMs {
		baseMs = player.Doc.SlgData.ShieldEndMs
	}
	player.Doc.SlgData.ShieldEndMs = baseMs + itemCfg.EffectParam1*1000
	playerActor.State.Dirty = true
	slgWorldActionManager.playerService.SyncPowerAndCityMeta(playerActor)
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_PEACE_SHIELD_RESP, &clientpb.SlgPeaceShieldResp{
		Code:        clientpb.ErrorCode_ERROR_CODE_OK,
		ShieldEndMs: player.Doc.SlgData.ShieldEndMs,
	})
}

/*
功能: HandleBookmarkOp 处理大地图坐标收藏夹的查询、新增与删除请求
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleBookmarkOp(playerActor *playeractor.PlayerActor, req *clientpb.SlgBookmarkOpReq) {
	// 1. 按操作类型执行坐标书签新增或按 ID 删除并标记脏数据
	player := playerActor.State.Player
	switch req.GetOp() {
	case maputil.BookmarkOpAdd:
		bookmark := dbplayer.SlgBookmark{
			ID:       fmt.Sprintf("bm-%d", clock.NowMillis()),
			Label:    req.GetLabel(),
			ServerID: slgWorldActionManager.appConfig.Node.EffectiveServerID(),
			X:        req.GetX(),
			Y:        req.GetY(),
			Tag:      req.GetTag(),
		}
		player.Doc.SlgData.Bookmarks = append(player.Doc.SlgData.Bookmarks, bookmark)
		playerActor.State.Dirty = true
	case maputil.BookmarkOpDelete:
		kept := player.Doc.SlgData.Bookmarks[:0]
		for _, bookmark := range player.Doc.SlgData.Bookmarks {
			if bookmark.ID != req.GetId() {
				kept = append(kept, bookmark)
			}
		}
		player.Doc.SlgData.Bookmarks = kept
		playerActor.State.Dirty = true
	}
	// 2. 组装全量坐标书签列表视图并回发客户端
	out := make([]*clientpb.SlgBookmark, 0, len(player.Doc.SlgData.Bookmarks))
	for _, bookmark := range player.Doc.SlgData.Bookmarks {
		out = append(out, &clientpb.SlgBookmark{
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
		Bookmarks: out,
	})
}

/*
功能: HandleRallyList 查询本联盟当前进行中的全部集结列表详情
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleRallyList(playerActor *playeractor.PlayerActor) {
	// 1. 未加入联盟时直接返回空列表
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_LIST_RESP, &clientpb.SlgRallyListResp{
			Code: clientpb.ErrorCode_ERROR_CODE_OK,
		})
		return
	}
	// 2. 查询本联盟当前活跃集结详情列表并回发客户端
	rallies := slgWorldActionManager.slgRallyService.ListAllianceRallies(player.Doc.AllianceID)
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_LIST_RESP, &clientpb.SlgRallyListResp{
		Code:    clientpb.ErrorCode_ERROR_CODE_OK,
		Rallies: rallies,
	})
}

/*
功能: HandleRallyCreate 扣除发起者兵力并在 SlgRallyActor 内创建联盟集结房间
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleRallyCreate(playerActor *playeractor.PlayerActor, req *clientpb.SlgRallyCreateReq) {
	// 1. 校验玩家已入盟并权威解析目标实体坐标与名称
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	targetX := req.GetTargetX()
	targetY := req.GetTargetY()
	targetName := fmt.Sprintf("目标(%d,%d)", targetX, targetY)
	if req.GetTargetObjId() > 0 {
		detailAns, detailErr := actor.CallProto[*rpcpb.SlgMapObjDetailAnswer](
			slgWorldActionManager.mapActorID(),
			&rpcpb.SlgMapObjDetailAsk{ObjId: req.GetTargetObjId()},
		)
		var detail clientpb.SlgMapObjDetail
		if detailErr != nil || detailAns == nil || !detailAns.GetOk() || proto.Unmarshal(detailAns.GetPayloadRaw(), &detail) != nil || detail.GetBrief() == nil {
			slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
				Code: clientpb.ErrorCode_SLG_TARGET_INVALID,
			})
			return
		}
		brief := detail.GetBrief()
		if (brief.GetOwnerPlayerId() > 0 && brief.GetOwnerPlayerId() == player.Doc.PlayerID) ||
			(brief.GetAllianceId() > 0 && brief.GetAllianceId() == player.Doc.AllianceID) {
			slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
				Code: clientpb.ErrorCode_SLG_TARGET_IS_ALLY,
			})
			return
		}
		targetX = brief.GetX()
		targetY = brief.GetY()
		if detail.GetBrief().GetName() != "" {
			targetName = detail.GetBrief().GetName()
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

	// 2. 校验并预扣发起者城内空闲兵力
	units := make(map[int32]int32)
	var total int32
	for unitID, count := range req.GetUnitId_2CountMap() {
		if count > 0 {
			if player.Doc.SlgData.IdleTroops[unitID] < count {
				slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
					Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
				})
				return
			}
			units[unitID] = count
			total += count
		}
	}
	if total <= 0 {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
		})
		return
	}
	for unitID, count := range units {
		player.Doc.SlgData.IdleTroops[unitID] -= count
	}

	// 3. 在联盟集结 Actor 内建房，失败时原地退回预扣兵力
	_, cityX, cityY := player.ActiveCityCoords(slgWorldActionManager.appConfig.Node.IsKvkMode())
	warHallLv := player.Doc.SlgData.Buildings[14]
	maxTroops := int32(20000 + warHallLv*5000)

	attrRaw, _ := json.Marshal(player.AttrTable.ToBattleSnapshot())
	info, code := slgWorldActionManager.slgRallyService.CreateRally(player.Doc.AllianceID, &rpcpb.SlgRallyCreateAsk{
		ServerId:        slgWorldActionManager.appConfig.Node.EffectiveServerID(),
		AllianceId:      player.Doc.AllianceID,
		AllianceTag:     player.Doc.AllianceTag,
		HomeSectorId:    player.Doc.HomeSectorID,
		LeaderPlayerId:  player.Doc.PlayerID,
		LeaderName:      player.Doc.Nickname,
		LeaderCityX:     cityX,
		LeaderCityY:     cityY,
		TargetObjId:     req.GetTargetObjId(),
		TargetTroopId:   req.GetTargetTroopId(),
		TargetName:      targetName,
		TargetX:         targetX,
		TargetY:         targetY,
		PrepareSec:      req.GetPrepareSec(),
		MaxTroops:       maxTroops,
		HeroIds:         req.GetHeroIds(),
		Units:           units,
		AttrSnapshotRaw: attrRaw,
	})
	if code != clientpb.ErrorCode_ERROR_CODE_OK {
		for unitID, count := range units {
			player.Doc.SlgData.IdleTroops[unitID] += count
		}
	} else {
		playerActor.State.Dirty = true
	}
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
		Code:  code,
		Rally: info,
	})
}

/*
功能: HandleRallyJoin 扣除参与者兵力并派遣援军加入指定联盟集结
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleRallyJoin(playerActor *playeractor.PlayerActor, req *clientpb.SlgRallyJoinReq) {
	// 1. 校验玩家已加入联盟并核验城内空闲兵力后预扣出征兵力
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	units := make(map[int32]int32)
	var total int32
	for unitID, count := range req.GetUnitId_2CountMap() {
		if count > 0 {
			if player.Doc.SlgData.IdleTroops[unitID] < count {
				slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
					Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
				})
				return
			}
			units[unitID] = count
			total += count
		}
	}
	if total <= 0 {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
		})
		return
	}
	for unitID, count := range units {
		player.Doc.SlgData.IdleTroops[unitID] -= count
	}
	// 2. 调用 SlgRallyActor 加入目标集结，失败时原地退还预扣兵力并回发结果
	_, cityX, cityY := player.ActiveCityCoords(slgWorldActionManager.appConfig.Node.IsKvkMode())
	attrRaw, _ := json.Marshal(player.AttrTable.ToBattleSnapshot())
	info, code := slgWorldActionManager.slgRallyService.JoinRally(req.GetRallyId(), &rpcpb.SlgRallyJoinAsk{
		PlayerId:        player.Doc.PlayerID,
		Nickname:        player.Doc.Nickname,
		AllianceId:      player.Doc.AllianceID,
		HeroIds:         req.GetHeroIds(),
		Units:           units,
		HomeCityX:       cityX,
		HomeCityY:       cityY,
		AttrSnapshotRaw: attrRaw,
	})
	if code != clientpb.ErrorCode_ERROR_CODE_OK {
		for unitID, count := range units {
			player.Doc.SlgData.IdleTroops[unitID] += count
		}
	} else {
		playerActor.State.Dirty = true
	}
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
		Code:  code,
		Rally: info,
	})
}

/*
功能: HandleRallyKickOrCancel 处理集结队长踢人或解散集结并安全退还全部成员兵力
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleRallyKickOrCancel(playerActor *playeractor.PlayerActor, req *clientpb.SlgRallyKickOrCancelReq) {
	info, code := slgWorldActionManager.slgRallyService.KickOrCancel(req.GetRallyId(), playerActor.ID.PlayerID, req.GetCancelAll(), req.GetTargetPlayerId())
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_KICK_CANCEL_RESP, &clientpb.SlgRallyKickOrCancelResp{
		Code:  code,
		Rally: info,
	})
}

/*
功能: HandleWonderInfo 查询大地图中央王座、关隘与圣坛等战略建筑占领归属信息
*/
func (slgWorldActionManager *SlgWorldActionManager) HandleWonderInfo(playerActor *playeractor.PlayerActor) {
	// 1. 同步调用 SlgMapActor 查询全服王座、关隘与圣坛实时占领归属
	ans, err := actor.CallProto[*rpcpb.SlgMapWonderInfoAnswer](
		slgWorldActionManager.mapActorID(),
		&rpcpb.SlgMapWonderInfoAsk{PlayerId: playerActor.ID.PlayerID},
	)
	if err != nil || ans == nil || !ans.GetOk() {
		slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_WONDER_INFO_RESP, &clientpb.SlgWonderInfoResp{
			Code: clientpb.ErrorCode_ERROR_CODE_UNKNOWN,
		})
		return
	}
	// 2. 反序列化奇观信息响应并回发客户端
	var resp clientpb.SlgWonderInfoResp
	_ = proto.Unmarshal(ans.GetPayloadRaw(), &resp)
	slgWorldActionManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_WONDER_INFO_RESP, &resp)
}
