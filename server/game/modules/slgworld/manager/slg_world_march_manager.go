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
	"simplegoactor/server/common/db/world"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
	playermodel "simplegoactor/server/game/modules/player/model"
	mapactor "simplegoactor/server/game/modules/slgworld/actor"
	worldmodel "simplegoactor/server/game/modules/slgworld/model"
	maputil "simplegoactor/server/game/modules/slgworld/util"
)

/*
大地图出征、行军控制、斥候侦查与野怪攻城领域管理器（在 PlayerActor 邮箱内串行执行预扣与落队）
*/
type SlgWorldMarchManager struct {
	appConfig     *config.AppConfig     `inject:""` //读取当前游戏服 ID 与运行模式（normal/kvk）
	idService     *id.IDService         `inject:""` //生成全局唯一的大地图行军部队雪花 ID
	playerService *player.PlayerService `inject:""` //向客户端下发协议响应、主城快照与敌袭红光告警
}

/*
功能: mapActorID 构造本服唯一权威大地图 SlgMapActorID
*/
func (slgWorldMarchManager *SlgWorldMarchManager) mapActorID() mapactor.SlgMapActorID {
	return mapactor.SlgMapActorID{ServerID: slgWorldMarchManager.appConfig.Node.EffectiveServerID()}
}

/*
功能: callSlgMapActorQueryObjDetail 同步调用 SlgMapActor 权威反查目标静态实体的真实坐标与占地信息
*/
func (slgWorldMarchManager *SlgWorldMarchManager) callSlgMapActorQueryObjDetail(objID int64) (*clientpb.SlgMapObjBrief, bool) {
	// 1. 校验目标实体 ID 并同步调用 SlgMapActor 获取实体详情
	if objID <= 0 {
		return nil, false
	}
	slgMapObjDetailAnswer, err := actor.CallProto[*rpcpb.SlgMapObjDetailAnswer](
		slgWorldMarchManager.mapActorID(),
		&rpcpb.SlgMapObjDetailAsk{ObjId: objID},
	)
	if err != nil || slgMapObjDetailAnswer == nil || !slgMapObjDetailAnswer.GetOk() {
		return nil, false
	}
	// 2. 反序列化详情载荷并提取权威简报与坐标信息
	var mapObjDetail clientpb.SlgMapObjDetail
	if proto.Unmarshal(slgMapObjDetailAnswer.GetPayloadRaw(), &mapObjDetail) != nil || mapObjDetail.GetBrief() == nil {
		return nil, false
	}
	return mapObjDetail.GetBrief(), true
}

/*
功能: HandleMarchCreate 14 种行军出征统一入口（PlayerActor 邮箱内无锁校验队列上限/英雄空闲/体力/兵力并预扣，失败原地回滚）
*/
func (slgWorldMarchManager *SlgWorldMarchManager) HandleMarchCreate(playerActor *playeractor.PlayerActor, slgMarchCreateReq *clientpb.SlgMarchCreateReq) {
	playerEntity := playerActor.State.Player
	isKvk := slgWorldMarchManager.appConfig.Node.IsKvkMode()
	nowMillis := clock.NowMillis()
	playerEntity.RefreshStamina(nowMillis)

	marchLimit := int32(playerEntity.AttrTable.Sum(15))
	if marchLimit < 2 {
		marchLimit = 2
	}
	if playerActor.State.ActiveMarchCount >= marchLimit {
		slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
			Code: clientpb.ErrorCode_SLG_MARCH_LIMIT_REACHED,
		})
		return
	}

	// 1. 权威解析与校验目标坐标（携带 TargetObjId 时以大地图实际实体坐标为准，杜绝客户端未传坐标导致行军至 (0,0)）
	targetX := slgMarchCreateReq.GetTargetX()
	targetY := slgMarchCreateReq.GetTargetY()
	targetFootprint := int32(1)
	if slgMarchCreateReq.GetTargetObjId() > 0 {
		targetBrief, ok := slgWorldMarchManager.callSlgMapActorQueryObjDetail(slgMarchCreateReq.GetTargetObjId())
		if !ok {
			slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
				Code: clientpb.ErrorCode_SLG_TARGET_INVALID,
			})
			return
		}
		targetX = targetBrief.GetX()
		targetY = targetBrief.GetY()
		if targetBrief.GetFootprint() > 0 {
			targetFootprint = targetBrief.GetFootprint()
		}
	}
	if targetX < 0 || targetX >= worldmodel.DefaultMapSize || targetY < 0 || targetY >= worldmodel.DefaultMapSize {
		slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
			Code: clientpb.ErrorCode_SLG_TARGET_INVALID,
		})
		return
	}

	// 校验兵力与带兵上限
	units := make(map[int32]int32)
	var totalUnits int32
	for unitID, count := range slgMarchCreateReq.GetUnitId_2CountMap() {
		if count <= 0 {
			continue
		}
		if playerEntity.Doc.SlgData.IdleTroops[unitID] < count {
			slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
				Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
			})
			return
		}
		units[unitID] = count
		totalUnits += count
	}
	if totalUnits <= 0 && slgMarchCreateReq.GetMarchType() != clientpb.SlgMarchType_SLG_MARCH_SCOUT && slgMarchCreateReq.GetMarchType() != clientpb.SlgMarchType_SLG_MARCH_ALLIANCE_TRADE {
		slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
		})
		return
	}

	// 校验英雄归属与是否空闲
	heroIDs := make([]int32, 0, len(slgMarchCreateReq.GetHeroIds()))
	leadCap := int32(playerEntity.AttrTable.Sum(16)) + 3000
	for _, heroID := range slgMarchCreateReq.GetHeroIds() {
		heroDoc := playerEntity.Doc.SlgData.Heroes[heroID]
		if heroDoc == nil {
			slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
				Code: clientpb.ErrorCode_SLG_HERO_NOT_OWNED,
			})
			return
		}
		if heroDoc.DeployedTroopID != 0 {
			slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
				Code: clientpb.ErrorCode_SLG_HERO_DEPLOYED,
			})
			return
		}
		heroIDs = append(heroIDs, heroID)
		leadCap += playermodel.HeroLeadCapacity(heroDoc)
	}
	if totalUnits > leadCap && len(heroIDs) > 0 {
		slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
		})
		return
	}

	// 打怪扣体力（10点）
	staminaCost := int32(0)
	if slgMarchCreateReq.GetMarchType() == clientpb.SlgMarchType_SLG_MARCH_ATTACK_MONSTER {
		staminaCost = 10
		if playerEntity.Doc.SlgData.Stamina < staminaCost {
			slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
				Code: clientpb.ErrorCode_SLG_STAMINA_NOT_ENOUGH,
			})
			return
		}
	}

	// 商队预扣运输资源
	tradeRes := make(map[int32]int64)
	if slgMarchCreateReq.GetMarchType() == clientpb.SlgMarchType_SLG_MARCH_ALLIANCE_TRADE {
		for itemID, amount := range slgMarchCreateReq.GetTradeResMap() {
			if amount > 0 {
				if playerEntity.ItemCount(itemID) < amount {
					slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
						Code: clientpb.ErrorCode_SLG_RES_NOT_ENOUGH,
					})
					return
				}
				tradeRes[itemID] = amount
			}
		}
	}

	troopID, err := slgWorldMarchManager.idService.NextTroopID()
	if err != nil {
		slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
			Code: clientpb.ErrorCode_ERROR_CODE_UNKNOWN,
		})
		return
	}

	// 预扣兵力、英雄、体力、商队资源
	for unitID, count := range units {
		playerEntity.Doc.SlgData.IdleTroops[unitID] -= count
		if playerEntity.Doc.SlgData.IdleTroops[unitID] <= 0 {
			delete(playerEntity.Doc.SlgData.IdleTroops, unitID)
		}
	}
	for _, heroID := range heroIDs {
		playerEntity.Doc.SlgData.Heroes[heroID].DeployedTroopID = troopID
	}
	playerEntity.Doc.SlgData.Stamina -= staminaCost
	for itemID, amount := range tradeRes {
		playerEntity.ConsumeItem(itemID, amount)
	}
	// 主动发起 PvP 攻城或野外攻击自动破除自身和平护盾（保留旧值以便落队失败时原子回滚）
	prevShieldEndMs := playerEntity.Doc.SlgData.ShieldEndMs
	if slgMarchCreateReq.GetMarchType() == clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY ||
		slgMarchCreateReq.GetMarchType() == clientpb.SlgMarchType_SLG_MARCH_ATTACK_TROOP {
		if playerEntity.Doc.SlgData.ShieldEndMs > nowMillis {
			playerEntity.Doc.SlgData.ShieldEndMs = 0
		}
	}

	_, cityX, cityY := playerEntity.ActiveCityCoords(isKvk)
	terrainMap := worldmodel.SharedTerrainMap()
	ignoreTerrain := slgMarchCreateReq.GetMarchType() == clientpb.SlgMarchType_SLG_MARCH_SCOUT
	waypoints := worldmodel.FindPath(terrainMap, cityX, cityY, targetX, targetY, ignoreTerrain)
	primaryClass, rangeX100, baseSpeed, baseLoad := maputil.LookupUnitStats(units)
	if ignoreTerrain {
		baseSpeed = 8.0
	}
	attrSnapshot := playerEntity.AttrTable.ToBattleSnapshot()
	speed := baseSpeed * (1.0 + float64(attrSnapshot.MarchSpeedBps)/10000.0)
	loadCap := int64(math.Round(float64(baseLoad) * (1.0 + float64(attrSnapshot.LoadCapBps)/10000.0)))
	pathDist := worldmodel.PathLengthTiles(waypoints)
	stopDistTiles := maputil.ResolveMarchStopDistX100(int32(slgMarchCreateReq.GetMarchType()), rangeX100, targetFootprint, false) / 100.0
	effectiveDist := math.Max(0.3, pathDist-stopDistTiles)

	troopDoc := &db.DbSlgTroop{
		TroopID:              troopID,
		OwnerPlayerID:        playerEntity.Doc.PlayerID,
		OwnerName:            playerEntity.Doc.Nickname,
		AllianceID:           playerEntity.Doc.AllianceID,
		AllianceTag:          playerEntity.Doc.AllianceTag,
		HomeSectorID:         playerEntity.Doc.HomeSectorID,
		HomeCityX:            cityX,
		HomeCityY:            cityY,
		MarchType:            int32(slgMarchCreateReq.GetMarchType()),
		State:                int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
		PrimaryUnitClass:     primaryClass,
		HeroIDs:              heroIDs,
		Units:                units,
		InitialUnits:         units,
		CurX100:              cityX * 100,
		CurY100:              cityY * 100,
		TargetX:              targetX,
		TargetY:              targetY,
		TargetObjID:          slgMarchCreateReq.GetTargetObjId(),
		TargetTroopID:        slgMarchCreateReq.GetTargetTroopId(),
		RallyID:              slgMarchCreateReq.GetRallyId(),
		AttackRangeX100:      rangeX100,
		MoveSpeedTilesPerSec: speed,
		Waypoints:            waypoints,
		DepartTimeMs:         nowMillis,
		ArriveTimeMs:         nowMillis + int64(math.Max(400, effectiveDist/speed*1000)),
		LastTickMs:           nowMillis,
		LoadCap:              loadCap,
		TradeResMap:          tradeRes,
		AttrSnapshot:         attrSnapshot,
	}

	troopBytes, _ := json.Marshal(troopDoc)
	slgMapSpawnTroopAnswer, err := actor.CallProto[*rpcpb.SlgMapSpawnTroopAnswer](
		slgWorldMarchManager.mapActorID(),
		&rpcpb.SlgMapSpawnTroopAsk{
			PlayerId:  playerEntity.Doc.PlayerID,
			TroopJson: troopBytes,
		},
	)
	if err != nil || slgMapSpawnTroopAnswer == nil || !slgMapSpawnTroopAnswer.GetOk() {
		// 地图落队失败：原地原子回滚兵力、英雄、体力、护盾与商队资源，并透传真实错误码
		for unitID, count := range units {
			playerEntity.Doc.SlgData.IdleTroops[unitID] += count
		}
		for _, heroID := range heroIDs {
			playerEntity.Doc.SlgData.Heroes[heroID].DeployedTroopID = 0
		}
		playerEntity.Doc.SlgData.Stamina += staminaCost
		playerEntity.Doc.SlgData.ShieldEndMs = prevShieldEndMs
		for itemID, amount := range tradeRes {
			playerEntity.AddItem(itemID, amount)
		}
		errorCode := clientpb.ErrorCode_ERROR_CODE_UNKNOWN
		if slgMapSpawnTroopAnswer != nil && slgMapSpawnTroopAnswer.GetErrorCode() > 0 {
			errorCode = clientpb.ErrorCode(slgMapSpawnTroopAnswer.GetErrorCode())
		}
		slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
			Code: errorCode,
		})
		return
	}

	playerActor.State.ActiveMarchCount++
	playerActor.State.Dirty = true
	slgWorldMarchManager.playerService.SyncPowerAndCityMeta(playerActor)

	var troopBrief clientpb.SlgTroopBrief
	_ = proto.Unmarshal(slgMapSpawnTroopAnswer.GetPayloadRaw(), &troopBrief)
	slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Troop: &troopBrief,
	})
	slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
		City: playerEntity.ToCitySnapshotProto(isKvk),
	})
}

/*
功能: HandleMarchRedirect 处理大地图自由行军改道或战中拉扯换目标指令
*/
func (slgWorldMarchManager *SlgWorldMarchManager) HandleMarchRedirect(playerActor *playeractor.PlayerActor, slgMarchRedirectReq *clientpb.SlgMarchRedirectReq) {
	// 1. 同步调用 SlgMapActor 重算部队自由行军路径或下发战中换目标走位指令
	slgMapRedirectTroopAnswer, err := actor.CallProto[*rpcpb.SlgMapRedirectTroopAnswer](
		slgWorldMarchManager.mapActorID(),
		&rpcpb.SlgMapRedirectTroopAsk{
			PlayerId:      playerActor.ID.PlayerID,
			TroopId:       slgMarchRedirectReq.GetTroopId(),
			TargetX:       slgMarchRedirectReq.GetTargetX(),
			TargetY:       slgMarchRedirectReq.GetTargetY(),
			TargetObjId:   slgMarchRedirectReq.GetTargetObjId(),
			TargetTroopId: slgMarchRedirectReq.GetTargetTroopId(),
		},
	)
	if err != nil || slgMapRedirectTroopAnswer == nil || !slgMapRedirectTroopAnswer.GetOk() {
		errorCode := clientpb.ErrorCode_SLG_TROOP_NOT_FOUND
		if slgMapRedirectTroopAnswer != nil && slgMapRedirectTroopAnswer.GetErrorCode() > 0 {
			errorCode = clientpb.ErrorCode(slgMapRedirectTroopAnswer.GetErrorCode())
		}
		slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_REDIRECT_RESP, &clientpb.SlgMarchRedirectResp{
			Code: errorCode,
		})
		return
	}
	// 2. 反序列化最新部队简报并回发客户端
	var troopBrief clientpb.SlgTroopBrief
	_ = proto.Unmarshal(slgMapRedirectTroopAnswer.GetPayloadRaw(), &troopBrief)
	slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_REDIRECT_RESP, &clientpb.SlgMarchRedirectResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Troop: &troopBrief,
	})
}

/*
功能: HandleMarchSpeedup 消耗行军加速道具缩短指定部队的剩余行军耗时
*/
func (slgWorldMarchManager *SlgWorldMarchManager) HandleMarchSpeedup(playerActor *playeractor.PlayerActor, slgMarchSpeedupReq *clientpb.SlgMarchSpeedupReq) {
	// 1. 规范并预扣行军加速道具
	playerEntity := playerActor.State.Player
	itemID := slgMarchSpeedupReq.GetItemId()
	if itemID <= 0 {
		itemID = 50011
	}
	if !playerEntity.ConsumeItem(itemID, 1) {
		slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_SPEEDUP_RESP, &clientpb.SlgMarchSpeedupResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}
	// 2. 同步调用 SlgMapActor 缩短目标部队剩余行军耗时，失败时自动退还道具
	slgMapSpeedupTroopAnswer, err := actor.CallProto[*rpcpb.SlgMapSpeedupTroopAnswer](
		slgWorldMarchManager.mapActorID(),
		&rpcpb.SlgMapSpeedupTroopAsk{
			PlayerId: playerActor.ID.PlayerID,
			TroopId:  slgMarchSpeedupReq.GetTroopId(),
			RatioPct: 25,
		},
	)
	if err != nil || slgMapSpeedupTroopAnswer == nil || !slgMapSpeedupTroopAnswer.GetOk() {
		playerEntity.AddItem(itemID, 1)
		slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_SPEEDUP_RESP, &clientpb.SlgMarchSpeedupResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_FOUND,
		})
		return
	}
	// 3. 标记脏数据并回发加速后的部队简报
	playerActor.State.Dirty = true
	var troopBrief clientpb.SlgTroopBrief
	_ = proto.Unmarshal(slgMapSpeedupTroopAnswer.GetPayloadRaw(), &troopBrief)
	slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_SPEEDUP_RESP, &clientpb.SlgMarchSpeedupResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Troop: &troopBrief,
	})
}

/*
功能: HandleMarchRecall 处理行军或采集部队中途召回返城指令
*/
func (slgWorldMarchManager *SlgWorldMarchManager) HandleMarchRecall(playerActor *playeractor.PlayerActor, slgMarchRecallReq *clientpb.SlgMarchRecallReq) {
	// 1. 同步调用 SlgMapActor 召回指定在外部队掉头返城
	slgMapRecallTroopAnswer, err := actor.CallProto[*rpcpb.SlgMapRecallTroopAnswer](
		slgWorldMarchManager.mapActorID(),
		&rpcpb.SlgMapRecallTroopAsk{
			PlayerId: playerActor.ID.PlayerID,
			TroopId:  slgMarchRecallReq.GetTroopId(),
		},
	)
	if err != nil || slgMapRecallTroopAnswer == nil || !slgMapRecallTroopAnswer.GetOk() {
		slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_RECALL_RESP, &clientpb.SlgMarchRecallResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_FOUND,
		})
		return
	}
	// 2. 反序列化返程部队简报并回发客户端
	var troopBrief clientpb.SlgTroopBrief
	_ = proto.Unmarshal(slgMapRecallTroopAnswer.GetPayloadRaw(), &troopBrief)
	slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_RECALL_RESP, &clientpb.SlgMarchRecallResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Troop: &troopBrief,
	})
}

/*
功能: HandleScout 派遣高速斥候侦查目标城池或据点并投递侦查战报邮件
*/
func (slgWorldMarchManager *SlgWorldMarchManager) HandleScout(playerActor *playeractor.PlayerActor, slgScoutReq *clientpb.SlgScoutReq) {
	// 1. 权威反查目标实体坐标并校验目标合法性（避免未传坐标时斥候飞向 (0,0)）
	playerEntity := playerActor.State.Player
	targetX := slgScoutReq.GetTargetX()
	targetY := slgScoutReq.GetTargetY()
	targetFootprint := int32(1)
	if slgScoutReq.GetTargetObjId() > 0 {
		targetBrief, ok := slgWorldMarchManager.callSlgMapActorQueryObjDetail(slgScoutReq.GetTargetObjId())
		if !ok {
			slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_SCOUT_RESP, &clientpb.SlgScoutResp{
				Code: clientpb.ErrorCode_SLG_TARGET_INVALID,
			})
			return
		}
		targetX = targetBrief.GetX()
		targetY = targetBrief.GetY()
		if targetBrief.GetFootprint() > 0 {
			targetFootprint = targetBrief.GetFootprint()
		}
	}
	if targetX < 0 || targetX >= worldmodel.DefaultMapSize || targetY < 0 || targetY >= worldmodel.DefaultMapSize {
		slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_SCOUT_RESP, &clientpb.SlgScoutResp{
			Code: clientpb.ErrorCode_SLG_TARGET_INVALID,
		})
		return
	}

	// 2. 构造高速斥候部队文档并计算直线行军路径与抵达时间
	isKvk := slgWorldMarchManager.appConfig.Node.IsKvkMode()
	_, cityX, cityY := playerEntity.ActiveCityCoords(isKvk)
	troopID, _ := slgWorldMarchManager.idService.NextTroopID()
	nowMillis := clock.NowMillis()
	waypoints := []world.SlgTilePos{{X: cityX, Y: cityY}, {X: targetX, Y: targetY}}
	pathDist := worldmodel.PathLengthTiles(waypoints)
	stopDistTiles := maputil.ResolveMarchStopDistX100(int32(clientpb.SlgMarchType_SLG_MARCH_SCOUT), 0, targetFootprint, false) / 100.0
	effectiveDist := math.Max(0.3, pathDist-stopDistTiles)
	troopDoc := &db.DbSlgTroop{
		TroopID:              troopID,
		OwnerPlayerID:        playerEntity.Doc.PlayerID,
		OwnerName:            playerEntity.Doc.Nickname + "(斥候)",
		AllianceID:           playerEntity.Doc.AllianceID,
		HomeSectorID:         playerEntity.Doc.HomeSectorID,
		HomeCityX:            cityX,
		HomeCityY:            cityY,
		MarchType:            int32(clientpb.SlgMarchType_SLG_MARCH_SCOUT),
		State:                int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
		PrimaryUnitClass:     2,
		CurX100:              cityX * 100,
		CurY100:              cityY * 100,
		TargetX:              targetX,
		TargetY:              targetY,
		TargetObjID:          slgScoutReq.GetTargetObjId(),
		MoveSpeedTilesPerSec: 12.0,
		Waypoints:            waypoints,
		DepartTimeMs:         nowMillis,
		ArriveTimeMs:         nowMillis + int64(math.Max(400, effectiveDist/12.0*1000)),
		LastTickMs:           nowMillis,
	}

	// 3. 在大地图对应起点 Region 落位斥候并向客户端返回行军摘要
	troopBytes, _ := json.Marshal(troopDoc)
	slgMapSpawnTroopAnswer, err := actor.CallProto[*rpcpb.SlgMapSpawnTroopAnswer](
		slgWorldMarchManager.mapActorID(),
		&rpcpb.SlgMapSpawnTroopAsk{
			PlayerId:  playerEntity.Doc.PlayerID,
			TroopJson: troopBytes,
		},
	)
	if err != nil || slgMapSpawnTroopAnswer == nil || !slgMapSpawnTroopAnswer.GetOk() {
		errorCode := clientpb.ErrorCode_ERROR_CODE_UNKNOWN
		if slgMapSpawnTroopAnswer != nil && slgMapSpawnTroopAnswer.GetErrorCode() > 0 {
			errorCode = clientpb.ErrorCode(slgMapSpawnTroopAnswer.GetErrorCode())
		}
		slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_SCOUT_RESP, &clientpb.SlgScoutResp{
			Code: errorCode,
		})
		return
	}
	var troopBrief clientpb.SlgTroopBrief
	_ = proto.Unmarshal(slgMapSpawnTroopAnswer.GetPayloadRaw(), &troopBrief)
	slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_SCOUT_RESP, &clientpb.SlgScoutResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Troop: &troopBrief,
	})
}

/*
功能: HandleMonsterSiegeStart 处理怪物攻城 PvE 防守演练触发请求并派兵攻打主城
*/
func (slgWorldMarchManager *SlgWorldMarchManager) HandleMonsterSiegeStart(playerActor *playeractor.PlayerActor, slgMonsterSiegeStartReq *clientpb.SlgMonsterSiegeStartReq) {
	// 1. 确定攻城波次并在玩家主城附近安全边界选取兽潮刷新点与寻路路径
	playerEntity := playerActor.State.Player
	cityObjID, cityX, cityY := playerEntity.ActiveCityCoords(slgWorldMarchManager.appConfig.Node.IsKvkMode())
	waveLevel := slgMonsterSiegeStartReq.GetWaveLevel()
	if waveLevel < 1 || waveLevel > 5 {
		waveLevel = 1
	}
	spawnX := cityX + 18
	spawnY := cityY + 14
	if spawnX >= 590 {
		spawnX = cityX - 18
	}
	if spawnY >= 590 {
		spawnY = cityY - 14
	}
	terrainMap := worldmodel.SharedTerrainMap()
	waypoints := worldmodel.FindPath(terrainMap, spawnX, spawnY, cityX, cityY, false)
	// 2. 构造攻城兽潮部队文档并同步落位至 SlgMapActor
	nowMillis := clock.NowMillis()
	troopID, _ := slgWorldMarchManager.idService.NextTroopID()
	pathDist := worldmodel.PathLengthTiles(waypoints)
	speed := 1.8
	siegeTroops := int32(400 * waveLevel)
	troopDoc := &db.DbSlgTroop{
		TroopID:              troopID,
		OwnerPlayerID:        0,
		OwnerName:            fmt.Sprintf("暗影兽潮·第%d波", waveLevel),
		MarchType:            int32(clientpb.SlgMarchType_SLG_MARCH_MONSTER_SIEGE),
		State:                int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
		PrimaryUnitClass:     1,
		Units:                map[int32]int32{11: siegeTroops},
		InitialUnits:         map[int32]int32{11: siegeTroops},
		CurX100:              spawnX * 100,
		CurY100:              spawnY * 100,
		TargetX:              cityX,
		TargetY:              cityY,
		TargetObjID:          cityObjID,
		AttackRangeX100:      150,
		MoveSpeedTilesPerSec: speed,
		Waypoints:            waypoints,
		DepartTimeMs:         nowMillis,
		ArriveTimeMs:         nowMillis + int64(math.Max(2000, pathDist/speed*1000)),
		LastTickMs:           nowMillis,
		AttrSnapshot:         world.SlgBattleAttrSnapshot{Atk: int64(100 + waveLevel*20), Def: int64(90 + waveLevel*15), HP: 120},
	}
	troopBytes, _ := json.Marshal(troopDoc)
	slgMapSpawnTroopAnswer, err := actor.CallProto[*rpcpb.SlgMapSpawnTroopAnswer](
		slgWorldMarchManager.mapActorID(),
		&rpcpb.SlgMapSpawnTroopAsk{
			PlayerId:  playerEntity.Doc.PlayerID,
			TroopJson: troopBytes,
		},
	)
	if err != nil || slgMapSpawnTroopAnswer == nil || !slgMapSpawnTroopAnswer.GetOk() {
		slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MONSTER_SIEGE_START_RESP, &clientpb.SlgMonsterSiegeStartResp{
			Code: clientpb.ErrorCode_ERROR_CODE_UNKNOWN,
		})
		return
	}
	// 3. 回发怪物攻城部队简报并触发客户端敌袭红光告警推送
	var troopBrief clientpb.SlgTroopBrief
	_ = proto.Unmarshal(slgMapSpawnTroopAnswer.GetPayloadRaw(), &troopBrief)
	slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MONSTER_SIEGE_START_RESP, &clientpb.SlgMonsterSiegeStartResp{
		Code:       clientpb.ErrorCode_ERROR_CODE_OK,
		SiegeTroop: &troopBrief,
	})
	slgWorldMarchManager.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_ATTACK_WARN_PUSH, &clientpb.SlgAttackWarnPush{
		ServerId:        slgWorldMarchManager.appConfig.Node.EffectiveServerID(),
		AttackerTroopId: troopDoc.TroopID,
		AttackerName:    troopDoc.OwnerName,
		MarchType:       troopDoc.MarchType,
		TargetX:         cityX,
		TargetY:         cityY,
		ArriveTimeMs:    troopDoc.ArriveTimeMs,
		Active:          true,
	})
}
