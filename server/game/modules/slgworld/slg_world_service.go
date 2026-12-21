package slgworld

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/db/subdoc"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/player/model"
	"simplegoactor/server/game/modules/slgrally"
	regionutil "simplegoactor/server/game/modules/slgregion/util"
	worldactor "simplegoactor/server/game/modules/slgworld/actor"
	"simplegoactor/server/game/modules/slgworld/manager"
	worldmodel "simplegoactor/server/game/modules/slgworld/model"
)

/*
大地图全局协调与客户端地图请求对外唯一服务入口 同时实现 playermgr.WorldCityHooks 接口（由 common/di 自动注入 PlayerManager，零循环依赖）
*/
type SlgWorldService struct {
	appConfig       *config.AppConfig         `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	actorManager    *actor.ActorManager       `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	idService       *id.IDService             `inject:""` //生成全局唯一的玩家、联盟、邮件、部队、战局等雪花 ID
	playerService   *player.PlayerService     `inject:""` //调度 PlayerActor 回发客户端消息、更新数据与持久化主档
	slgRallyService *slgrally.SlgRallyService `inject:""` //调度联盟集结房间创建、加入、解散退兵与到期发车
	slgWorldManager *manager.SlgWorldManager  `inject:""` //在 SlgWorldCoordActor 内维护全服主城索引与跨区调度逻辑

	stopCh chan struct{} //通知后台常驻协程优雅退出的关闭信号通道
}

/*
功能: Name 返回当前生命周期服务名称用于日志与停服追踪
*/
func (slgWorldService *SlgWorldService) Name() string { return "SlgWorldService" }

/*
功能: Order 返回当前服务在 Lifecycle 中的启动优先级顺序
*/
func (slgWorldService *SlgWorldService) Order() int { return di.OrderSlgWorld }

/*
功能: Init 初始化当前服务的运行期内部数据结构与前置状态
*/
func (slgWorldService *SlgWorldService) Init() error {
	slgWorldService.stopCh = make(chan struct{})
	return nil
}

/*
功能: actorID 构造当前服务在单服内对应的单例 ActorID 路由键
*/
func (slgWorldService *SlgWorldService) actorID() worldactor.SlgWorldCoordActorID {
	return worldactor.SlgWorldCoordActorID{ServerID: slgWorldService.appConfig.Node.EffectiveServerID()}
}

/*
功能: Start 启动当前服务的后台协程、监听端口或定时任务
*/
func (slgWorldService *SlgWorldService) Start() error {
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-slgWorldService.stopCh:
				return
			case <-ticker.C:
				_ = slgWorldService.actorManager.PostProto(slgWorldService.actorID(), &rpcpb.SlgWorldMacroTickAsk{
					NowMs: clock.NowMillis(),
				})
			}
		}
	}()
	return nil
}

/*
功能: Stop 优雅停止当前服务并释放网络连接、定时任务与 Actor 资源
*/
func (slgWorldService *SlgWorldService) Stop() error {
	if slgWorldService.stopCh != nil {
		select {
		case <-slgWorldService.stopCh:
		default:
			close(slgWorldService.stopCh)
		}
	}
	return actor.FinalizeProtoWith[worldactor.SlgWorldCoordActorID](slgWorldService.actorManager, &rpcpb.SlgWorldShutdownAsk{})
}

// ==================== 实现 playermgr.WorldCityHooks ====================

/*
功能: EnsurePlayerCity 确保玩家在当前大地图拥有主城坐标并完成建城落位
*/
func (slgWorldService *SlgWorldService) EnsurePlayerCity(
	playerID int64, nickname string, allianceID int64, allianceTag string,
	homeSectorID int32, castleLevel int32, power int64, existingCityObjID int64,
) (int64, int32, int32, bool) {
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldEnsureCityAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldEnsureCityAsk{
		PlayerId:     playerID,
		Nickname:     nickname,
		AllianceId:   allianceID,
		AllianceTag:  allianceTag,
		HomeSectorId: homeSectorID,
		CastleLevel:  castleLevel,
		Power:        power,
		ExistingObj:  existingCityObjID,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		return 0, 0, 0, false
	}
	return ans.GetCityObjId(), ans.GetX(), ans.GetY(), true
}

/*
功能: SyncPlayerCityMeta 将玩家主城等级、战力、联盟标签与护盾状态同步刷新至大地图
*/
func (slgWorldService *SlgWorldService) SyncPlayerCityMeta(
	playerID int64, nickname string, allianceID int64, allianceTag string,
	castleLevel int32, power int64, shieldEndMs int64, wallHP int32, maxWallHP int32, burnEndMs int64,
) {
	_ = slgWorldService.actorManager.PostProto(slgWorldService.actorID(), &rpcpb.SlgWorldSyncCityMetaAsk{
		PlayerId:    playerID,
		Nickname:    nickname,
		AllianceId:  allianceID,
		AllianceTag: allianceTag,
		CastleLevel: castleLevel,
		Power:       power,
		ShieldEndMs: shieldEndMs,
		WallHp:      wallHP,
		MaxWallHp:   maxWallHP,
		BurnEndMs:   burnEndMs,
	})
}

// ==================== 供切服引擎调用的跨服主城管理 ====================

/*
功能: RemoveCityForTransfer 迁服迁出时从原服大地图彻底摘除玩家主城对象与索引
*/
func (slgWorldService *SlgWorldService) RemoveCityForTransfer(playerID int64, cityObjID int64, checkMarch bool) (bool, clientpb.ErrorCode) {
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldRemoveCityAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldRemoveCityAsk{
		PlayerId:   playerID,
		CityObjId:  cityObjID,
		CheckMarch: checkMarch,
	})
	if err != nil || ans == nil {
		return false, clientpb.ErrorCode_ERROR_CODE_UNKNOWN
	}
	return ans.GetOk(), clientpb.ErrorCode(ans.GetErrorCode())
}

/*
功能: SetCityCrossShadow 玩家进出 KvK 时在原服主城设置或解除跨服虚影保护标记
*/
func (slgWorldService *SlgWorldService) SetCityCrossShadow(playerID int64, shadow bool) bool {
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldSetShadowAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldSetShadowAsk{
		PlayerId:    playerID,
		CrossShadow: shadow,
	})
	return err == nil && ans != nil && ans.GetOk()
}

/*
功能: CountActiveTroops 统计指定玩家当前在大地图行军或驻守的在外部队总数
*/
func (slgWorldService *SlgWorldService) CountActiveTroops(playerID int64) int32 {
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldDispatchCmdAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldDispatchCmdAsk{
		PlayerId: playerID,
		CmdType:  manager.WorldCmdCountTroops,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		return 0
	}
	var out struct {
		Count int32 `json:"count"`
	}
	_ = json.Unmarshal(ans.GetPayload(), &out)
	return out.Count
}

/*
功能: ForceRecallAllTroops 强制召回指定玩家在全部 36 块大地图中的所有在外部队
*/
func (slgWorldService *SlgWorldService) ForceRecallAllTroops(playerID int64) {
	_, _ = actor.CallProtoWith[*rpcpb.SlgWorldDispatchCmdAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldDispatchCmdAsk{
		PlayerId: playerID,
		CmdType:  manager.WorldCmdRecallAllTroops,
	})
}

/*
功能: PlaceAllianceFlag 在指定大地图坐标放置联盟领地旗帜或要塞并同步至对应 Region
*/
func (slgWorldService *SlgWorldService) PlaceAllianceFlag(playerID int64, nickname string, allianceID int64, allianceTag string, homeSectorID int32, objType clientpb.SlgMapObjType, x, y int32) (int64, clientpb.ErrorCode) {
	raw, _ := json.Marshal(map[string]any{
		"objType":      int32(objType),
		"x":            x,
		"y":            y,
		"playerId":     playerID,
		"nickname":     nickname,
		"allianceId":   allianceID,
		"allianceTag":  allianceTag,
		"homeSectorId": homeSectorID,
	})
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldDispatchCmdAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldDispatchCmdAsk{
		PlayerId: playerID,
		CmdType:  manager.WorldCmdPlaceFlag,
		Payload:  raw,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		code := clientpb.ErrorCode_SLG_RELOCATE_BLOCKED
		if ans != nil && ans.GetErrorCode() > 0 {
			code = clientpb.ErrorCode(ans.GetErrorCode())
		}
		return 0, code
	}
	var out struct {
		ObjID int64 `json:"objId"`
	}
	_ = json.Unmarshal(ans.GetPayload(), &out)
	return out.ObjID, clientpb.ErrorCode_ERROR_CODE_OK
}

// ==================== 客户端地图与集结协议处理（在 PlayerActor 邮箱内串行执行） ====================

/*
功能: HandleViewportSubscribe 更新玩家大地图视口范围订阅并返回可见 AOI 桶内对象与部队快照
*/
func (slgWorldService *SlgWorldService) HandleViewportSubscribe(playerActor *playeractor.PlayerActor, req *clientpb.SlgViewportSubscribeReq) {
	raw, _ := json.Marshal(map[string]any{
		"minX":    req.GetMinX(),
		"minY":    req.GetMinY(),
		"maxX":    req.GetMaxX(),
		"maxY":    req.GetMaxY(),
		"zoomLod": req.GetZoomLod(),
	})
	_, _ = actor.CallProtoWith[*rpcpb.SlgWorldDispatchCmdAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldDispatchCmdAsk{
		PlayerId: playerActor.ID.PlayerID,
		CmdType:  manager.WorldCmdViewportSubscribe,
		Payload:  raw,
	})
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_VIEWPORT_SUBSCRIBE_RESP, &clientpb.SlgViewportSubscribeResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		ServerId: slgWorldService.appConfig.Node.EffectiveServerID(),
	})
}

/*
功能: HandleObjDetail 查询大地图单个静态实体（城池/矿点/野怪/圣坛）的详细信息
*/
func (slgWorldService *SlgWorldService) HandleObjDetail(playerActor *playeractor.PlayerActor, req *clientpb.SlgObjDetailReq) {
	raw, _ := json.Marshal(map[string]any{"objId": req.GetObjId()})
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldDispatchCmdAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldDispatchCmdAsk{
		PlayerId: playerActor.ID.PlayerID,
		CmdType:  manager.WorldCmdObjDetail,
		Payload:  raw,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_OBJ_DETAIL_RESP, &clientpb.SlgObjDetailResp{
			Code: clientpb.ErrorCode_SLG_TARGET_INVALID,
		})
		return
	}
	var detail clientpb.SlgMapObjDetail
	_ = proto.Unmarshal(ans.GetPayload(), &detail)
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_OBJ_DETAIL_RESP, &clientpb.SlgObjDetailResp{
		Code:   clientpb.ErrorCode_ERROR_CODE_OK,
		Detail: &detail,
	})
}

/*
功能: HandleMapSearch 按实体类型与等级在大地图范围内搜索最近目标坐标
*/
func (slgWorldService *SlgWorldService) HandleMapSearch(playerActor *playeractor.PlayerActor, req *clientpb.SlgMapSearchReq) {
	_, cx, cy := playerActor.State.Player.ActiveCityCoords(slgWorldService.appConfig.Node.IsKvkMode())
	raw, _ := json.Marshal(map[string]any{
		"objType": int32(req.GetObjType()),
		"level":   req.GetLevel(),
		"originX": cx,
		"originY": cy,
	})
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldDispatchCmdAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldDispatchCmdAsk{
		PlayerId: playerActor.ID.PlayerID,
		CmdType:  manager.WorldCmdMapSearch,
		Payload:  raw,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MAP_SEARCH_RESP, &clientpb.SlgMapSearchResp{
			Code:  clientpb.ErrorCode_ERROR_CODE_OK,
			Found: false,
		})
		return
	}
	var brief clientpb.SlgMapObjBrief
	_ = proto.Unmarshal(ans.GetPayload(), &brief)
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MAP_SEARCH_RESP, &clientpb.SlgMapSearchResp{
		Code:   clientpb.ErrorCode_ERROR_CODE_OK,
		Found:  true,
		Target: &brief,
	})
}

/*
功能: HandleMarchCreate 14 种行军出征统一入口（PlayerActor 邮箱内无锁校验队列上限/英雄空闲/体力/兵力并预扣，失败原地回滚！）
*/
func (slgWorldService *SlgWorldService) HandleMarchCreate(playerActor *playeractor.PlayerActor, req *clientpb.SlgMarchCreateReq) {
	player := playerActor.State.Player
	isKvk := slgWorldService.appConfig.Node.IsKvkMode()
	nowMs := clock.NowMillis()
	player.RefreshStamina(nowMs)

	marchLimit := int32(player.AttrTable.Sum(15))
	if marchLimit < 2 {
		marchLimit = 2
	}
	if playerActor.State.ActiveMarchCount >= marchLimit {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
			Code: clientpb.ErrorCode_SLG_MARCH_LIMIT_REACHED,
		})
		return
	}

	// 校验兵力与带兵上限
	units := make(map[int32]int32)
	var totalUnits int32
	for uID, cnt := range req.GetUnitId_2CountMap() {
		if cnt <= 0 {
			continue
		}
		if player.Doc.SlgData.IdleTroops[uID] < cnt {
			slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
				Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
			})
			return
		}
		units[uID] = cnt
		totalUnits += cnt
	}
	if totalUnits <= 0 && req.GetMarchType() != clientpb.SlgMarchType_SLG_MARCH_SCOUT && req.GetMarchType() != clientpb.SlgMarchType_SLG_MARCH_ALLIANCE_TRADE {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
		})
		return
	}

	// 校验英雄归属与是否空闲
	heroIDs := make([]int32, 0, len(req.GetHeroIds()))
	var leadCap int32 = int32(player.AttrTable.Sum(16)) + 3000
	for _, hid := range req.GetHeroIds() {
		h := player.Doc.SlgData.Heroes[hid]
		if h == nil {
			slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
				Code: clientpb.ErrorCode_SLG_HERO_NOT_OWNED,
			})
			return
		}
		if h.DeployedTroopID != 0 {
			slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
				Code: clientpb.ErrorCode_SLG_HERO_DEPLOYED,
			})
			return
		}
		heroIDs = append(heroIDs, hid)
		leadCap += model.HeroLeadCapacity(h)
	}
	if totalUnits > leadCap && len(heroIDs) > 0 {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
		})
		return
	}

	// 打怪扣体力（10点）
	staminaCost := int32(0)
	if req.GetMarchType() == clientpb.SlgMarchType_SLG_MARCH_ATTACK_MONSTER {
		staminaCost = 10
		if player.Doc.SlgData.Stamina < staminaCost {
			slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
				Code: clientpb.ErrorCode_SLG_STAMINA_NOT_ENOUGH,
			})
			return
		}
	}

	// 商队预扣运输资源
	tradeRes := make(map[int32]int64)
	if req.GetMarchType() == clientpb.SlgMarchType_SLG_MARCH_ALLIANCE_TRADE {
		for itemID, amt := range req.GetTradeResMap() {
			if amt > 0 {
				if player.ItemCount(itemID) < amt {
					slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
						Code: clientpb.ErrorCode_SLG_RES_NOT_ENOUGH,
					})
					return
				}
				tradeRes[itemID] = amt
			}
		}
	}

	troopID, err := slgWorldService.idService.NextTroopID()
	if err != nil {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
			Code: clientpb.ErrorCode_ERROR_CODE_UNKNOWN,
		})
		return
	}

	// 预扣兵力、英雄、体力、商队资源
	for uID, cnt := range units {
		player.Doc.SlgData.IdleTroops[uID] -= cnt
		if player.Doc.SlgData.IdleTroops[uID] <= 0 {
			delete(player.Doc.SlgData.IdleTroops, uID)
		}
	}
	for _, hid := range heroIDs {
		player.Doc.SlgData.Heroes[hid].DeployedTroopID = troopID
	}
	player.Doc.SlgData.Stamina -= staminaCost
	for itemID, amt := range tradeRes {
		player.ConsumeItem(itemID, amt)
	}
	// 主动发起 PvP 攻城或野外攻击自动破除自身和平护盾
	if req.GetMarchType() == clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY ||
		req.GetMarchType() == clientpb.SlgMarchType_SLG_MARCH_ATTACK_TROOP {
		if player.Doc.SlgData.ShieldEndMs > nowMs {
			player.Doc.SlgData.ShieldEndMs = 0
		}
	}

	_, cityX, cityY := player.ActiveCityCoords(isKvk)
	tm := worldmodel.SharedTerrainMap()
	ignoreTerrain := req.GetMarchType() == clientpb.SlgMarchType_SLG_MARCH_SCOUT
	wps := worldmodel.FindPath(tm, cityX, cityY, req.GetTargetX(), req.GetTargetY(), ignoreTerrain)
	primaryClass, rangeX100, baseSpeed, baseLoad := regionutil.LookupUnitStats(units)
	if ignoreTerrain {
		baseSpeed = 8.0
	}
	attrSnap := player.AttrTable.ToBattleSnapshot()
	speed := baseSpeed * (1.0 + float64(attrSnap.MarchSpeedBps)/10000.0)
	loadCap := int64(math.Round(float64(baseLoad) * (1.0 + float64(attrSnap.LoadCapBps)/10000.0)))
	dist := worldmodel.PathLengthTiles(wps)
	stopDistTiles := regionutil.ResolveMarchStopDistX100(int32(req.GetMarchType()), rangeX100, 1, false) / 100.0
	effectiveDist := math.Max(0.3, dist-stopDistTiles)

	tr := &db.DbSlgTroop{
		TroopID:              troopID,
		OwnerPlayerID:        player.Doc.PlayerID,
		OwnerName:            player.Doc.Nickname,
		AllianceID:           player.Doc.AllianceID,
		AllianceTag:          player.Doc.AllianceTag,
		HomeSectorID:         player.Doc.HomeSectorID,
		HomeCityX:            cityX,
		HomeCityY:            cityY,
		MarchType:            int32(req.GetMarchType()),
		State:                int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
		PrimaryUnitClass:     primaryClass,
		HeroIDs:              heroIDs,
		Units:                units,
		InitialUnits:         units,
		CurX100:              cityX * 100,
		CurY100:              cityY * 100,
		TargetX:              req.GetTargetX(),
		TargetY:              req.GetTargetY(),
		TargetObjID:          req.GetTargetObjId(),
		TargetTroopID:        req.GetTargetTroopId(),
		RallyID:              req.GetRallyId(),
		AttackRangeX100:      rangeX100,
		MoveSpeedTilesPerSec: speed,
		Waypoints:            wps,
		DepartTimeMs:         nowMs,
		ArriveTimeMs:         nowMs + int64(math.Max(400, effectiveDist/speed*1000)),
		LastTickMs:           nowMs,
		LoadCap:              loadCap,
		TradeResMap:          tradeRes,
		AttrSnapshot:         attrSnap,
	}

	raw, _ := json.Marshal(tr)
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldDispatchCmdAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldDispatchCmdAsk{
		PlayerId: player.Doc.PlayerID,
		CmdType:  manager.WorldCmdSpawnTroop,
		Payload:  raw,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		// 地图落队失败：原地原子回滚兵力、英雄、体力与商队资源！
		for uID, cnt := range units {
			player.Doc.SlgData.IdleTroops[uID] += cnt
		}
		for _, hid := range heroIDs {
			player.Doc.SlgData.Heroes[hid].DeployedTroopID = 0
		}
		player.Doc.SlgData.Stamina += staminaCost
		for itemID, amt := range tradeRes {
			player.AddItem(itemID, amt)
		}
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
			Code: clientpb.ErrorCode_ERROR_CODE_UNKNOWN,
		})
		return
	}

	playerActor.State.ActiveMarchCount++
	playerActor.State.Dirty = true
	slgWorldService.playerService.SyncPowerAndCityMeta(playerActor)

	var brief clientpb.SlgTroopBrief
	_ = proto.Unmarshal(ans.GetPayload(), &brief)
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_CREATE_RESP, &clientpb.SlgMarchCreateResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Troop: &brief,
	})
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
		City: player.ToCitySnapshotProto(isKvk),
	})
}

/*
功能: HandleMarchRedirect 处理大地图自由行军改道或战中拉扯换目标指令
*/
func (slgWorldService *SlgWorldService) HandleMarchRedirect(playerActor *playeractor.PlayerActor, req *clientpb.SlgMarchRedirectReq) {
	raw, _ := json.Marshal(map[string]any{
		"playerId":      playerActor.ID.PlayerID,
		"troopId":       req.GetTroopId(),
		"targetX":       req.GetTargetX(),
		"targetY":       req.GetTargetY(),
		"targetObjId":   req.GetTargetObjId(),
		"targetTroopId": req.GetTargetTroopId(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldDispatchCmdAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldDispatchCmdAsk{
		PlayerId: playerActor.ID.PlayerID,
		CmdType:  manager.WorldCmdRedirectTroop,
		Payload:  raw,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_REDIRECT_RESP, &clientpb.SlgMarchRedirectResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_FOUND,
		})
		return
	}
	var brief clientpb.SlgTroopBrief
	_ = proto.Unmarshal(ans.GetPayload(), &brief)
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_REDIRECT_RESP, &clientpb.SlgMarchRedirectResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Troop: &brief,
	})
}

/*
功能: HandleMarchSpeedup 消耗行军加速道具缩短指定部队的剩余行军耗时
*/
func (slgWorldService *SlgWorldService) HandleMarchSpeedup(playerActor *playeractor.PlayerActor, req *clientpb.SlgMarchSpeedupReq) {
	player := playerActor.State.Player
	itemID := req.GetItemId()
	if itemID <= 0 {
		itemID = 50011
	}
	if !player.ConsumeItem(itemID, 1) {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_SPEEDUP_RESP, &clientpb.SlgMarchSpeedupResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}
	raw, _ := json.Marshal(map[string]any{
		"playerId": playerActor.ID.PlayerID,
		"troopId":  req.GetTroopId(),
		"ratioPct": 25,
	})
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldDispatchCmdAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldDispatchCmdAsk{
		PlayerId: playerActor.ID.PlayerID,
		CmdType:  manager.WorldCmdSpeedupTroop,
		Payload:  raw,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		player.AddItem(itemID, 1) // 回滚
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_SPEEDUP_RESP, &clientpb.SlgMarchSpeedupResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_FOUND,
		})
		return
	}
	playerActor.State.Dirty = true
	var brief clientpb.SlgTroopBrief
	_ = proto.Unmarshal(ans.GetPayload(), &brief)
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_SPEEDUP_RESP, &clientpb.SlgMarchSpeedupResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Troop: &brief,
	})
}

/*
功能: HandleMarchRecall 处理行军或采集部队中途召回返城指令
*/
func (slgWorldService *SlgWorldService) HandleMarchRecall(playerActor *playeractor.PlayerActor, req *clientpb.SlgMarchRecallReq) {
	raw, _ := json.Marshal(map[string]any{
		"playerId": playerActor.ID.PlayerID,
		"troopId":  req.GetTroopId(),
	})
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldDispatchCmdAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldDispatchCmdAsk{
		PlayerId: playerActor.ID.PlayerID,
		CmdType:  manager.WorldCmdRecallTroop,
		Payload:  raw,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_RECALL_RESP, &clientpb.SlgMarchRecallResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_FOUND,
		})
		return
	}
	var brief clientpb.SlgTroopBrief
	_ = proto.Unmarshal(ans.GetPayload(), &brief)
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MARCH_RECALL_RESP, &clientpb.SlgMarchRecallResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Troop: &brief,
	})
}

/*
功能: HandleScout 消耗体力派遣斥候侦查目标城池或据点并投递侦查战报邮件
*/
func (slgWorldService *SlgWorldService) HandleScout(playerActor *playeractor.PlayerActor, req *clientpb.SlgScoutReq) {
	player := playerActor.State.Player
	isKvk := slgWorldService.appConfig.Node.IsKvkMode()
	_, cityX, cityY := player.ActiveCityCoords(isKvk)
	troopID, _ := slgWorldService.idService.NextTroopID()
	nowMs := clock.NowMillis()
	wps := []subdoc.SlgTilePos{{X: cityX, Y: cityY}, {X: req.GetTargetX(), Y: req.GetTargetY()}}
	dist := worldmodel.PathLengthTiles(wps)
	tr := &db.DbSlgTroop{
		TroopID:              troopID,
		OwnerPlayerID:        player.Doc.PlayerID,
		OwnerName:            player.Doc.Nickname + "(斥候)",
		AllianceID:           player.Doc.AllianceID,
		HomeSectorID:         player.Doc.HomeSectorID,
		HomeCityX:            cityX,
		HomeCityY:            cityY,
		MarchType:            int32(clientpb.SlgMarchType_SLG_MARCH_SCOUT),
		State:                int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
		PrimaryUnitClass:     2,
		CurX100:              cityX * 100,
		CurY100:              cityY * 100,
		TargetX:              req.GetTargetX(),
		TargetY:              req.GetTargetY(),
		TargetObjID:          req.GetTargetObjId(),
		MoveSpeedTilesPerSec: 12.0,
		Waypoints:            wps,
		DepartTimeMs:         nowMs,
		ArriveTimeMs:         nowMs + int64(math.Max(800, dist/12.0*1000)),
		LastTickMs:           nowMs,
	}
	raw, _ := json.Marshal(tr)
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldDispatchCmdAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldDispatchCmdAsk{
		PlayerId: player.Doc.PlayerID,
		CmdType:  manager.WorldCmdSpawnTroop,
		Payload:  raw,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_SCOUT_RESP, &clientpb.SlgScoutResp{
			Code: clientpb.ErrorCode_ERROR_CODE_UNKNOWN,
		})
		return
	}
	var brief clientpb.SlgTroopBrief
	_ = proto.Unmarshal(ans.GetPayload(), &brief)
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_SCOUT_RESP, &clientpb.SlgScoutResp{
		Code:  clientpb.ErrorCode_ERROR_CODE_OK,
		Troop: &brief,
	})
}

/*
功能: HandleCityRelocate 处理玩家定城或随机迁城请求并同步大地图主城坐标
*/
func (slgWorldService *SlgWorldService) HandleCityRelocate(playerActor *playeractor.PlayerActor, req *clientpb.SlgCityRelocateReq) {
	player := playerActor.State.Player
	itemID := int32(50201)
	if req.GetRelocateMode() == 2 {
		itemID = 50202
	} else if req.GetRelocateMode() == 3 {
		itemID = 50203
	}
	if !player.ConsumeItem(itemID, 1) {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_RELOCATE_RESP, &clientpb.SlgCityRelocateResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldRelocateCityAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldRelocateCityAsk{
		PlayerId:     player.Doc.PlayerID,
		RelocateMode: req.GetRelocateMode(),
		TargetX:      req.GetTargetX(),
		TargetY:      req.GetTargetY(),
	})
	if err != nil || ans == nil || !ans.GetOk() {
		player.AddItem(itemID, 1) // 原地回滚迁城令
		code := clientpb.ErrorCode_SLG_RELOCATE_BLOCKED
		if ans != nil && ans.GetErrorCode() > 0 {
			code = clientpb.ErrorCode(ans.GetErrorCode())
		}
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_RELOCATE_RESP, &clientpb.SlgCityRelocateResp{Code: code})
		return
	}
	if slgWorldService.appConfig.Node.IsKvkMode() {
		player.Doc.CrossCityX = ans.GetNewX()
		player.Doc.CrossCityY = ans.GetNewY()
	} else {
		player.Doc.SlgCityX = ans.GetNewX()
		player.Doc.SlgCityY = ans.GetNewY()
	}
	playerActor.State.Dirty = true
	slgWorldService.playerService.SyncPowerAndCityMeta(playerActor)
	slgWorldService.playerService.PersistActor(playerActor)

	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_RELOCATE_RESP, &clientpb.SlgCityRelocateResp{
		Code: clientpb.ErrorCode_ERROR_CODE_OK,
		NewX: ans.GetNewX(),
		NewY: ans.GetNewY(),
	})
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_CITY_UPDATE_PUSH, &clientpb.SlgCityUpdatePush{
		City: player.ToCitySnapshotProto(slgWorldService.appConfig.Node.IsKvkMode()),
	})
}

/*
功能: HandlePeaceShield 消耗和平护盾道具为主城开启免战保护并同步大地图状态
*/
func (slgWorldService *SlgWorldService) HandlePeaceShield(playerActor *playeractor.PlayerActor, req *clientpb.SlgPeaceShieldReq) {
	player := playerActor.State.Player
	itemID := req.GetItemId()
	if itemID <= 0 {
		itemID = 50101
	}
	itemCfg := config.Tables().TbItemConfig.Get(itemID)
	if itemCfg == nil || itemCfg.ItemType != 8 {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_PEACE_SHIELD_RESP, &clientpb.SlgPeaceShieldResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_FOUND,
		})
		return
	}
	if !player.ConsumeItem(itemID, 1) {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_PEACE_SHIELD_RESP, &clientpb.SlgPeaceShieldResp{
			Code: clientpb.ErrorCode_BAG_ITEM_NOT_ENOUGH,
		})
		return
	}
	nowMs := clock.NowMillis()
	base := nowMs
	if player.Doc.SlgData.ShieldEndMs > base {
		base = player.Doc.SlgData.ShieldEndMs
	}
	player.Doc.SlgData.ShieldEndMs = base + itemCfg.EffectParam1*1000
	playerActor.State.Dirty = true
	slgWorldService.playerService.SyncPowerAndCityMeta(playerActor)
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_PEACE_SHIELD_RESP, &clientpb.SlgPeaceShieldResp{
		Code:        clientpb.ErrorCode_ERROR_CODE_OK,
		ShieldEndMs: player.Doc.SlgData.ShieldEndMs,
	})
}

/*
功能: HandleBookmarkOp 处理大地图坐标收藏夹的查询、新增与删除请求
*/
func (slgWorldService *SlgWorldService) HandleBookmarkOp(playerActor *playeractor.PlayerActor, req *clientpb.SlgBookmarkOpReq) {
	player := playerActor.State.Player
	switch req.GetOp() {
	case 1: // 新增
		bm := subdoc.SlgBookmark{
			ID:       fmt.Sprintf("bm-%d", clock.NowMillis()),
			Label:    req.GetLabel(),
			ServerID: slgWorldService.appConfig.Node.EffectiveServerID(),
			X:        req.GetX(),
			Y:        req.GetY(),
			Tag:      req.GetTag(),
		}
		player.Doc.SlgData.Bookmarks = append(player.Doc.SlgData.Bookmarks, bm)
		playerActor.State.Dirty = true
	case 2: // 删除
		kept := player.Doc.SlgData.Bookmarks[:0]
		for _, bm := range player.Doc.SlgData.Bookmarks {
			if bm.ID != req.GetId() {
				kept = append(kept, bm)
			}
		}
		player.Doc.SlgData.Bookmarks = kept
		playerActor.State.Dirty = true
	}
	out := make([]*clientpb.SlgBookmark, 0, len(player.Doc.SlgData.Bookmarks))
	for _, bm := range player.Doc.SlgData.Bookmarks {
		out = append(out, &clientpb.SlgBookmark{
			Id:       bm.ID,
			Label:    bm.Label,
			ServerId: bm.ServerID,
			X:        bm.X,
			Y:        bm.Y,
			Tag:      bm.Tag,
		})
	}
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_BOOKMARK_OP_RESP, &clientpb.SlgBookmarkOpResp{
		Code:      clientpb.ErrorCode_ERROR_CODE_OK,
		Bookmarks: out,
	})
}

/*
功能: HandleRallyList 查询本联盟当前进行中的全部集结列表详情
*/
func (slgWorldService *SlgWorldService) HandleRallyList(playerActor *playeractor.PlayerActor) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_LIST_RESP, &clientpb.SlgRallyListResp{
			Code: clientpb.ErrorCode_ERROR_CODE_OK,
		})
		return
	}
	rallies := slgWorldService.slgRallyService.ListAllianceRallies(player.Doc.AllianceID)
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_LIST_RESP, &clientpb.SlgRallyListResp{
		Code:    clientpb.ErrorCode_ERROR_CODE_OK,
		Rallies: rallies,
	})
}

/*
功能: HandleRallyCreate 扣除发起者兵力并在 SlgRallyActor 内创建联盟集结房间
*/
func (slgWorldService *SlgWorldService) HandleRallyCreate(playerActor *playeractor.PlayerActor, req *clientpb.SlgRallyCreateReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	units := make(map[int32]int32)
	var total int32
	for uID, c := range req.GetUnitId_2CountMap() {
		if c > 0 {
			if player.Doc.SlgData.IdleTroops[uID] < c {
				slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
					Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
				})
				return
			}
			units[uID] = c
			total += c
		}
	}
	if total <= 0 {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
		})
		return
	}
	for uID, c := range units {
		player.Doc.SlgData.IdleTroops[uID] -= c
	}
	_, cityX, cityY := player.ActiveCityCoords(slgWorldService.appConfig.Node.IsKvkMode())
	warHallLv := player.Doc.SlgData.Buildings[14]
	maxTroops := int32(20000 + warHallLv*5000)

	info, code := slgWorldService.slgRallyService.CreateRally(player.Doc.AllianceID, map[string]any{
		"serverId":       slgWorldService.appConfig.Node.EffectiveServerID(),
		"allianceId":     player.Doc.AllianceID,
		"allianceTag":    player.Doc.AllianceTag,
		"homeSectorId":   player.Doc.HomeSectorID,
		"leaderPlayerId": player.Doc.PlayerID,
		"leaderName":     player.Doc.Nickname,
		"leaderCityX":    cityX,
		"leaderCityY":    cityY,
		"targetObjId":    req.GetTargetObjId(),
		"targetTroopId":  req.GetTargetTroopId(),
		"targetName":     fmt.Sprintf("目标(%d,%d)", req.GetTargetX(), req.GetTargetY()),
		"targetX":        req.GetTargetX(),
		"targetY":        req.GetTargetY(),
		"prepareSec":     req.GetPrepareSec(),
		"maxTroops":      maxTroops,
		"heroIds":        req.GetHeroIds(),
		"units":          units,
		"attrSnapshot":   player.AttrTable.ToBattleSnapshot(),
	})
	if code != clientpb.ErrorCode_ERROR_CODE_OK {
		for uID, c := range units {
			player.Doc.SlgData.IdleTroops[uID] += c
		}
	} else {
		playerActor.State.Dirty = true
	}
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_CREATE_RESP, &clientpb.SlgRallyCreateResp{
		Code:  code,
		Rally: info,
	})
}

/*
功能: HandleRallyJoin 扣除参与者兵力并派遣援军加入指定联盟集结
*/
func (slgWorldService *SlgWorldService) HandleRallyJoin(playerActor *playeractor.PlayerActor, req *clientpb.SlgRallyJoinReq) {
	player := playerActor.State.Player
	if player.Doc.AllianceID <= 0 {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
			Code: clientpb.ErrorCode_ALLIANCE_NOT_IN,
		})
		return
	}
	units := make(map[int32]int32)
	var total int32
	for uID, c := range req.GetUnitId_2CountMap() {
		if c > 0 {
			if player.Doc.SlgData.IdleTroops[uID] < c {
				slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
					Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
				})
				return
			}
			units[uID] = c
			total += c
		}
	}
	if total <= 0 {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
			Code: clientpb.ErrorCode_SLG_TROOP_NOT_ENOUGH,
		})
		return
	}
	for uID, c := range units {
		player.Doc.SlgData.IdleTroops[uID] -= c
	}
	_, cityX, cityY := player.ActiveCityCoords(slgWorldService.appConfig.Node.IsKvkMode())
	info, code := slgWorldService.slgRallyService.JoinRally(req.GetRallyId(), map[string]any{
		"playerId":     player.Doc.PlayerID,
		"nickname":     player.Doc.Nickname,
		"allianceId":   player.Doc.AllianceID,
		"heroIds":      req.GetHeroIds(),
		"units":        units,
		"homeCityX":    cityX,
		"homeCityY":    cityY,
		"attrSnapshot": player.AttrTable.ToBattleSnapshot(),
	})
	if code != clientpb.ErrorCode_ERROR_CODE_OK {
		for uID, c := range units {
			player.Doc.SlgData.IdleTroops[uID] += c
		}
	} else {
		playerActor.State.Dirty = true
	}
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_JOIN_RESP, &clientpb.SlgRallyJoinResp{
		Code:  code,
		Rally: info,
	})
}

/*
功能: HandleRallyKickOrCancel 处理集结队长踢人或解散集结并安全退还全部成员兵力
*/
func (slgWorldService *SlgWorldService) HandleRallyKickOrCancel(playerActor *playeractor.PlayerActor, req *clientpb.SlgRallyKickOrCancelReq) {
	info, code := slgWorldService.slgRallyService.KickOrCancel(req.GetRallyId(), playerActor.ID.PlayerID, req.GetCancelAll(), req.GetTargetPlayerId())
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_RALLY_KICK_CANCEL_RESP, &clientpb.SlgRallyKickOrCancelResp{
		Code:  code,
		Rally: info,
	})
}

/*
功能: HandleWonderInfo 查询大地图中央王座、关隘与圣坛等战略建筑占领归属信息
*/
func (slgWorldService *SlgWorldService) HandleWonderInfo(playerActor *playeractor.PlayerActor) {
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldDispatchCmdAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldDispatchCmdAsk{
		PlayerId: playerActor.ID.PlayerID,
		CmdType:  manager.WorldCmdWonderInfo,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_WONDER_INFO_RESP, &clientpb.SlgWonderInfoResp{
			Code: clientpb.ErrorCode_ERROR_CODE_UNKNOWN,
		})
		return
	}
	var resp clientpb.SlgWonderInfoResp
	_ = proto.Unmarshal(ans.GetPayload(), &resp)
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_WONDER_INFO_RESP, &resp)
}

/*
功能: HandleMonsterSiegeStart 处理怪物攻城 PvE 防守演练触发请求并派兵攻打主城
*/
func (slgWorldService *SlgWorldService) HandleMonsterSiegeStart(playerActor *playeractor.PlayerActor, req *clientpb.SlgMonsterSiegeStartReq) {
	player := playerActor.State.Player
	cityObjID, cityX, cityY := player.ActiveCityCoords(slgWorldService.appConfig.Node.IsKvkMode())
	wave := req.GetWaveLevel()
	if wave < 1 || wave > 5 {
		wave = 1
	}
	spawnX := cityX + 18
	spawnY := cityY + 14
	if spawnX >= 590 {
		spawnX = cityX - 18
	}
	if spawnY >= 590 {
		spawnY = cityY - 14
	}
	tm := worldmodel.SharedTerrainMap()
	wps := worldmodel.FindPath(tm, spawnX, spawnY, cityX, cityY, false)
	nowMs := clock.NowMillis()
	troopID, _ := slgWorldService.idService.NextTroopID()
	dist := worldmodel.PathLengthTiles(wps)
	speed := 1.8
	siegeTroops := int32(400 * wave)
	tr := &db.DbSlgTroop{
		TroopID:              troopID,
		OwnerPlayerID:        0, // NPC 兽潮
		OwnerName:            fmt.Sprintf("暗影兽潮·第%d波", wave),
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
		Waypoints:            wps,
		DepartTimeMs:         nowMs,
		ArriveTimeMs:         nowMs + int64(math.Max(2000, dist/speed*1000)),
		LastTickMs:           nowMs,
		AttrSnapshot:         subdoc.SlgBattleAttrSnapshot{Atk: int64(100 + wave*20), Def: int64(90 + wave*15), HP: 120},
	}
	raw, _ := json.Marshal(tr)
	ans, err := actor.CallProtoWith[*rpcpb.SlgWorldDispatchCmdAnswer](slgWorldService.actorManager, slgWorldService.actorID(), &rpcpb.SlgWorldDispatchCmdAsk{
		PlayerId: player.Doc.PlayerID,
		CmdType:  manager.WorldCmdSpawnTroop,
		Payload:  raw,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MONSTER_SIEGE_START_RESP, &clientpb.SlgMonsterSiegeStartResp{
			Code: clientpb.ErrorCode_ERROR_CODE_UNKNOWN,
		})
		return
	}
	var brief clientpb.SlgTroopBrief
	_ = proto.Unmarshal(ans.GetPayload(), &brief)
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_MONSTER_SIEGE_START_RESP, &clientpb.SlgMonsterSiegeStartResp{
		Code:       clientpb.ErrorCode_ERROR_CODE_OK,
		SiegeTroop: &brief,
	})
	// 推送敌袭红光告警
	slgWorldService.playerService.SendToActor(playerActor, clientpb.MsgId_SLG_ATTACK_WARN_PUSH, &clientpb.SlgAttackWarnPush{
		ServerId:        slgWorldService.appConfig.Node.EffectiveServerID(),
		AttackerTroopId: tr.TroopID,
		AttackerName:    tr.OwnerName,
		MarchType:       tr.MarchType,
		TargetX:         cityX,
		TargetY:         cityY,
		ArriveTimeMs:    tr.ArriveTimeMs,
		Active:          true,
	})
}

// ==================== ActorHandler 路由回调 ====================

/*
功能: HandleEnsureCity 在 SlgWorldCoordActor 内为玩家分配安全空地并协调目标 Region 建城
*/
func (slgWorldService *SlgWorldService) HandleEnsureCity(a *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldEnsureCityAsk) (*rpcpb.SlgWorldEnsureCityAnswer, error) {
	return slgWorldService.slgWorldManager.HandleEnsureCity(a, ask)
}

/*
功能: HandleRemoveCity 在 SlgWorldCoordActor 内摘除玩家主城路由索引并通知所在 Region 移除
*/
func (slgWorldService *SlgWorldService) HandleRemoveCity(a *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldRemoveCityAsk) (*rpcpb.SlgWorldRemoveCityAnswer, error) {
	return slgWorldService.slgWorldManager.HandleRemoveCity(a, ask)
}

/*
功能: HandleSetShadow 在 SlgWorldCoordActor 内设置或解除玩家主城的跨服虚影保护
*/
func (slgWorldService *SlgWorldService) HandleSetShadow(a *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldSetShadowAsk) (*rpcpb.SlgWorldSetShadowAnswer, error) {
	return slgWorldService.slgWorldManager.HandleSetShadow(a, ask)
}

/*
功能: HandleRelocateCity 在 SlgWorldCoordActor 内协调旧块摘城与新块建城完成迁城
*/
func (slgWorldService *SlgWorldService) HandleRelocateCity(a *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldRelocateCityAsk) (*rpcpb.SlgWorldRelocateCityAnswer, error) {
	return slgWorldService.slgWorldManager.HandleRelocateCity(a, ask)
}

/*
功能: HandleSyncCityMeta 将玩家主城最新属性同步下发至对应大地图 Region
*/
func (slgWorldService *SlgWorldService) HandleSyncCityMeta(a *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldSyncCityMetaAsk) (*rpcpb.SlgWorldSyncCityMetaAnswer, error) {
	return slgWorldService.slgWorldManager.HandleSyncCityMeta(a, ask)
}

/*
功能: HandleDispatchCmd 在 SlgWorldCoordActor 内分发视口订阅、搜索、战略建筑查询等协调指令
*/
func (slgWorldService *SlgWorldService) HandleDispatchCmd(a *worldactor.SlgWorldCoordActor, ask *rpcpb.SlgWorldDispatchCmdAsk) (*rpcpb.SlgWorldDispatchCmdAnswer, error) {
	return slgWorldService.slgWorldManager.HandleDispatchCmd(a, ask)
}

/*
功能: HandleMacroTick 执行大地图宏观定时巡检（如战略建筑刷新与状态同步）
*/
func (slgWorldService *SlgWorldService) HandleMacroTick(a *worldactor.SlgWorldCoordActor) (*rpcpb.SlgWorldMacroTickAnswer, error) {
	return slgWorldService.slgWorldManager.HandleMacroTick(a)
}

/*
功能: HandleWorldShutdown 优雅停服时关闭全局大地图协调者 SlgWorldCoordActor
*/
func (slgWorldService *SlgWorldService) HandleWorldShutdown(a *worldactor.SlgWorldCoordActor) (*rpcpb.SlgWorldShutdownAnswer, error) {
	return slgWorldService.slgWorldManager.HandleWorldShutdown(a)
}
