package manager

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"

	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	worldsub "simplegoactor/server/common/db/subdoc/world"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/common/xls"
	"simplegoactor/server/game/modules/player"
	"simplegoactor/server/game/modules/slgbattle"
	battleactor "simplegoactor/server/game/modules/slgbattle/actor"
	battlemgr "simplegoactor/server/game/modules/slgbattle/manager"
	rallymgr "simplegoactor/server/game/modules/slgrally/manager"
	regionactor "simplegoactor/server/game/modules/slgregion/actor"
	regionutil "simplegoactor/server/game/modules/slgregion/util"
	worldmodel "simplegoactor/server/game/modules/slgworld/model"
)

// Region 操作码
const (
	RegionOpPlaceCity         int32 = 1  // 占格建城（同步 CallProto）
	RegionOpRemoveObj         int32 = 2  // 摘除实体/主城（同步 CallProto）
	RegionOpSetShadow         int32 = 3  // 设置/解除主城跨服虚影
	RegionOpSyncCityMeta      int32 = 4  // 同步主城等级/战力/联盟/护盾/燃烧
	RegionOpSubscribeViewport int32 = 5  // 订阅/更新视口 AOI 桶并返回桶内快照
	RegionOpObjDetail         int32 = 6  // 查询单个实体详情
	RegionOpSearchNearest     int32 = 7  // 搜索本块内匹配类型与等级的实体
	RegionOpSpawnTroop        int32 = 8  // 生成出征部队（14种行军）
	RegionOpTroopHandover     int32 = 9  // 跨 Region 单向异步交接（严禁 Call，只准 Post！）
	RegionOpLineSync          int32 = 10 // 维度二穿格行军光轨跨 Region 异步同步
	RegionOpRedirectTroop     int32 = 11 // 自由行军改道/战中拉扯换目标
	RegionOpSpeedupTroop      int32 = 12 // 行军加速
	RegionOpRecallTroop       int32 = 13 // 撤军回城或脱战
	RegionOpBroadcastBattle   int32 = 14 // 广播 1Hz 战斗帧至所在 AOI 观察者
	RegionOpBattleFinished    int32 = 15 // 接收 SlgBattleActor 战毕回写
	RegionOpPlaceFlag         int32 = 16 // 放置联盟旗帜或要塞
	RegionOpQueryStrategics   int32 = 17 // 查询本块内王座/关隘/圣坛/联盟疆域摘要
	RegionOpRecallAllOfPlayer int32 = 18 // 强制召回某玩家全部部队（KvK 返乡）
	RegionOpCountPlayerTroops int32 = 19 // 统计玩家在外部队数量
)

/*
负责在 36 个并行 SlgRegionActor 邮箱内串行管理大地图地块、双维度 AOI、2Hz 移动交接与 14 种行军
*/
type SlgRegionManager struct {
	appConfig             *config.AppConfig           `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	actorManager          *actor.ActorManager         `inject:""` //用于按 ActorID 调度、投递或注册各类业务 Actor 消息
	idService             *id.IDService               `inject:""` //生成全局唯一的玩家、联盟、邮件、部队、战局等雪花 ID
	playerService         *player.PlayerService       `inject:""` //调度 PlayerActor 回发客户端消息、更新数据与持久化主档
	slgBattleService      *slgbattle.SlgBattleService `inject:""` //异步发起战局、增援、换目标与撤军
	slgRegionProtoManager *SlgRegionProtoManager      `inject:""` //将大地图对象与部队实体组装为客户端简报 Protobuf
}

/*
功能: regionCellOf 将大地图全局瓦片坐标换算为当前 Region 内的 5×5 AOI 桶索引
*/
func (slgRegionManager *SlgRegionManager) regionCellOf(rx, ry, x, y int32) (int32, int32) {
	lx := x - rx*worldmodel.DefaultRegionSize
	ly := y - ry*worldmodel.DefaultRegionSize
	cx := lx / worldmodel.DefaultAoiCell
	cy := ly / worldmodel.DefaultAoiCell
	if cx < 0 {
		cx = 0
	}
	if cx > 4 {
		cx = 4
	}
	if cy < 0 {
		cy = 0
	}
	if cy > 4 {
		cy = 4
	}
	return cx, cy
}

/*
功能: HandleRegionInit 初始化单个 100×100 Region（从本服库恢复持久化实体与部队 -> 补偿离线进度 -> 按生态带配额补刷矿点/野怪/Boss/遗迹）
*/
func (slgRegionManager *SlgRegionManager) HandleRegionInit(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionInitAsk) (*rpcpb.SlgRegionInitAnswer, error) {
	state := slgRegionActor.State
	if state.Initialized {
		return &rpcpb.SlgRegionInitAnswer{Ok: true}, nil
	}
	state.Initialized = true
	state.ServerID = slgRegionManager.appConfig.Node.EffectiveServerID()
	state.RX = ask.GetRx()
	state.RY = ask.GetRy()
	state.Tile2ObjID = make(map[int64]int64)
	state.ObjMap = make(map[int64]*db.DbSlgMapObj)
	state.ObjGatherTroop = make(map[int64]int64)
	state.ObjBattleID = make(map[int64]int64)
	state.TroopMap = make(map[int64]*db.DbSlgTroop)
	state.TroopBattleID = make(map[int64]int64)
	state.PassingLines = make(map[int64]*clientpb.SlgMarchLine)
	state.WatcherCells = make(map[int64]map[[2]int32]bool)
	state.DirtyObjIDs = make(map[int64]bool)
	state.DeletedObjIDs = make(map[int64]bool)
	state.DirtyTroopIDs = make(map[int64]bool)
	state.DeletedTroopIDs = make(map[int64]bool)
	for cx := 0; cx < 5; cx++ {
		for cy := 0; cy < 5; cy++ {
			state.AoiCells[cx][cy] = regionactor.NewSlgAoiCell()
		}
	}

	// 1. 从本服独占库恢复已持久化的实体与部队（重启零丢失！）
	if mongo.Db.DbSlgMapObj != nil {
		docs, err := mongo.Db.DbSlgMapObj.FindMany(bson.M{"region_x": state.RX, "region_y": state.RY}, nil, 5000)
		if err == nil {
			for _, obj := range docs {
				slgRegionManager.addObjToState(state, obj, false)
			}
		}
	}
	if mongo.Db.DbSlgTroop != nil {
		troops, err := mongo.Db.DbSlgTroop.FindMany(bson.M{"region_x": state.RX, "region_y": state.RY}, nil, 5000)
		if err == nil {
			nowMs := clock.NowMillis()
			for _, tr := range troops {
				// 离线恢复补偿：推进停服期间的行军/采集时间差
				slgRegionManager.addTroopToState(state, tr, false)
				slgRegionManager.advanceTroop(state, tr, nowMs)
			}
		}
	}

	// 2. 放置落在本 Region 内的固定战略据点（帝国王座/石桥关隘/圣坛）
	tm := worldmodel.SharedTerrainMap()
	for _, sp := range tm.Strategics {
		spRX, spRY := tm.RegionOf(sp.X, sp.Y)
		if spRX != state.RX || spRY != state.RY {
			continue
		}
		if slgRegionManager.hasObjTypeAt(state, sp.X, sp.Y, sp.ObjType) {
			continue
		}
		objID, _ := slgRegionManager.idService.NextMapObjID()
		cfg := config.Tables().TbSlgMapObjConfig.Get(sp.ConfigID)
		troops := int32(2500)
		atk := int32(180)
		def := int32(160)
		if cfg != nil && cfg.MonsterTroops > 0 {
			troops = cfg.MonsterTroops
			atk = cfg.MonsterAtk
			def = cfg.MonsterDef
		}
		obj := &db.DbSlgMapObj{
			ObjID:            objID,
			ObjType:          sp.ObjType,
			ConfigID:         sp.ConfigID,
			RegionX:          state.RX,
			RegionY:          state.RY,
			X:                sp.X,
			Y:                sp.Y,
			Footprint:        sp.Footprint,
			Level:            1,
			Name:             sp.Name,
			MonsterTroops:    troops,
			MonsterMaxTroops: troops,
			MonsterAtk:       atk,
			MonsterDef:       def,
			UpdatedAt:        clock.NowMillis(),
		}
		slgRegionManager.addObjToState(state, obj, true)
	}

	// 3. 按三层生态带与策划配额补刷本 Region 资源田、野怪、精英巨龙 Boss 与远古遗迹
	slgRegionManager.seedWildObjects(state)
	return &rpcpb.SlgRegionInitAnswer{Ok: true}, nil
}

/*
功能: hasObjTypeAt 判断指定大地图坐标格上是否已存在指定类型的静态对象
*/
func (slgRegionManager *SlgRegionManager) hasObjTypeAt(state *regionactor.SlgRegionActorState, x, y, objType int32) bool {
	if objID, ok := state.Tile2ObjID[regionutil.TileKey(x, y)]; ok {
		if obj := state.ObjMap[objID]; obj != nil && obj.ObjType == objType {
			return true
		}
	}
	return false
}

/*
功能: seedWildObjects 按生态带配额在空白 Region 内初始补刷资源矿点、野怪、Boss 与遗迹
*/
func (slgRegionManager *SlgRegionManager) seedWildObjects(state *regionactor.SlgRegionActorState) {
	tm := worldmodel.SharedTerrainMap()
	baseX := state.RX * worldmodel.DefaultRegionSize
	baseY := state.RY * worldmodel.DefaultRegionSize
	rng := rand.New(rand.NewPCG(uint64(state.ServerID*100+state.RX*10+state.RY+1), 0x5160beef))

	countByCfg := make(map[int32]int32)
	for _, obj := range state.ObjMap {
		if obj.ConfigID > 0 {
			countByCfg[obj.ConfigID]++
		}
	}

	for _, cfg := range config.Tables().TbSlgMapObjConfig.GetDataList() {
		if cfg.SpawnQuotaPerRegion <= 0 {
			continue
		}
		// 仅自然刷资源点(2~5)、野怪(6)、精英巨龙(7)、远古遗迹(13)
		if !((cfg.ObjType >= 2 && cfg.ObjType <= 7) || cfg.ObjType == 13) {
			continue
		}
		// 控制单 Region 密度适中（保证 36 块总计 ~1500+ 丰富实体且启服毫秒级完成）
		quota := cfg.SpawnQuotaPerRegion
		if quota > 3 {
			quota = 3
		}
		need := quota - countByCfg[cfg.ConfigId]
		for i := int32(0); i < need; i++ {
			for attempt := 0; attempt < 12; attempt++ {
				x := baseX + int32(rng.IntN(int(worldmodel.DefaultRegionSize-4))) + 2
				y := baseY + int32(rng.IntN(int(worldmodel.DefaultRegionSize-4))) + 2
				zone := tm.ZoneOf(x, y)
				if zone < cfg.ZoneMin || zone > cfg.ZoneMax {
					continue
				}
				fp := cfg.Footprint
				if fp <= 0 {
					fp = 1
				}
				if !slgRegionManager.canPlaceFootprint(state, x, y, fp) {
					continue
				}
				objID, err := slgRegionManager.idService.NextMapObjID()
				if err != nil {
					break
				}
				obj := &db.DbSlgMapObj{
					ObjID:                objID,
					ObjType:              int32(cfg.ObjType),
					ConfigID:             cfg.ConfigId,
					RegionX:              state.RX,
					RegionY:              state.RY,
					X:                    x,
					Y:                    y,
					Footprint:            fp,
					Level:                cfg.Level,
					Name:                 cfg.Name,
					RemainResource:       cfg.ResourceAmount,
					TotalResource:        cfg.ResourceAmount,
					ResourceItemID:       cfg.ResourceItemId,
					BaseGatherRatePerMin: cfg.GatherRatePerMin,
					MonsterTroops:        cfg.MonsterTroops,
					MonsterMaxTroops:     cfg.MonsterTroops,
					MonsterAtk:           cfg.MonsterAtk,
					MonsterDef:           cfg.MonsterDef,
					UpdatedAt:            clock.NowMillis(),
				}
				slgRegionManager.addObjToState(state, obj, true)
				break
			}
		}
	}
}

/*
功能: canPlaceFootprint 校验指定大地图坐标及其占地矩形范围内是否无障碍且未被占用
*/
func (slgRegionManager *SlgRegionManager) canPlaceFootprint(state *regionactor.SlgRegionActorState, x, y, footprint int32) bool {
	tm := worldmodel.SharedTerrainMap()
	if !tm.IsFootprintPassable(x, y, footprint) {
		return false
	}
	baseX := state.RX * worldmodel.DefaultRegionSize
	baseY := state.RY * worldmodel.DefaultRegionSize
	for dy := int32(0); dy < footprint; dy++ {
		for dx := int32(0); dx < footprint; dx++ {
			tx, ty := x+dx, y+dy
			if tx < baseX || ty < baseY || tx >= baseX+worldmodel.DefaultRegionSize || ty >= baseY+worldmodel.DefaultRegionSize {
				return false
			}
			if _, occupied := state.Tile2ObjID[regionutil.TileKey(tx, ty)]; occupied {
				return false
			}
		}
	}
	return true
}

/*
功能: addObjToState 将大地图静态实体加入当前 Region 内存表、占位索引与 AOI 桶
*/
func (slgRegionManager *SlgRegionManager) addObjToState(state *regionactor.SlgRegionActorState, obj *db.DbSlgMapObj, markDirty bool) {
	fp := obj.Footprint
	if fp <= 0 {
		fp = 1
	}
	obj.Footprint = fp
	state.ObjMap[obj.ObjID] = obj
	for dy := int32(0); dy < fp; dy++ {
		for dx := int32(0); dx < fp; dx++ {
			state.Tile2ObjID[regionutil.TileKey(obj.X+dx, obj.Y+dy)] = obj.ObjID
		}
	}
	cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, obj.X, obj.Y)
	state.AoiCells[cx][cy].ObjIDs[obj.ObjID] = true
	if markDirty {
		state.DirtyObjIDs[obj.ObjID] = true
		delete(state.DeletedObjIDs, obj.ObjID)
	}
}

/*
功能: removeObjFromState 从当前 Region 内存表、占位索引与 AOI 桶中摘除静态地图对象
*/
func (slgRegionManager *SlgRegionManager) removeObjFromState(state *regionactor.SlgRegionActorState, objID int64) *db.DbSlgMapObj {
	obj, ok := state.ObjMap[objID]
	if !ok {
		return nil
	}
	for dy := int32(0); dy < obj.Footprint; dy++ {
		for dx := int32(0); dx < obj.Footprint; dx++ {
			delete(state.Tile2ObjID, regionutil.TileKey(obj.X+dx, obj.Y+dy))
		}
	}
	cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, obj.X, obj.Y)
	delete(state.AoiCells[cx][cy].ObjIDs, objID)
	delete(state.ObjMap, objID)
	delete(state.ObjGatherTroop, objID)
	delete(state.ObjBattleID, objID)
	delete(state.DirtyObjIDs, objID)
	state.DeletedObjIDs[objID] = true

	slgRegionManager.broadcastObjLeave(state, cx, cy, objID)
	return obj
}

/*
功能: addTroopToState 将行军部队加入当前 Region 内存表与对应 AOI 桶
*/
func (slgRegionManager *SlgRegionManager) addTroopToState(state *regionactor.SlgRegionActorState, tr *db.DbSlgTroop, markDirty bool) {
	tr.RegionX = state.RX
	tr.RegionY = state.RY
	state.TroopMap[tr.TroopID] = tr
	cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, tr.CurX100/100, tr.CurY100/100)
	state.AoiCells[cx][cy].TroopIDs[tr.TroopID] = true
	if markDirty {
		state.DirtyTroopIDs[tr.TroopID] = true
		delete(state.DeletedTroopIDs, tr.TroopID)
	}
}

/*
功能: removeTroopFromState 从当前 Region 内存表与 AOI 桶中摘除行军部队
*/
func (slgRegionManager *SlgRegionManager) removeTroopFromState(state *regionactor.SlgRegionActorState, troopID int64, markDeleted bool) *db.DbSlgTroop {
	tr, ok := state.TroopMap[troopID]
	if !ok {
		return nil
	}
	cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, tr.CurX100/100, tr.CurY100/100)
	delete(state.AoiCells[cx][cy].TroopIDs, troopID)
	delete(state.TroopMap, troopID)
	delete(state.TroopBattleID, troopID)
	if tr.TargetObjID > 0 && state.ObjGatherTroop[tr.TargetObjID] == troopID {
		delete(state.ObjGatherTroop, tr.TargetObjID)
	}
	if markDeleted {
		delete(state.DirtyTroopIDs, troopID)
		state.DeletedTroopIDs[troopID] = true
	}
	slgRegionManager.broadcastTroopLeave(state, cx, cy, troopID)
	return tr
}

/*
功能: HandleRegionOp 在 Region 邮箱内串行处理建城、摘城、AOI、行军、跨区 Handover、穿格光轨、战斗回写等全量操作
*/
func (slgRegionManager *SlgRegionManager) HandleRegionOp(
	slgRegionActor *regionactor.SlgRegionActor,
	ask *rpcpb.SlgRegionOpAsk,
) (*rpcpb.SlgRegionOpAnswer, error) {
	state := slgRegionActor.State
	if !state.Initialized {
		_, _ = slgRegionManager.HandleRegionInit(slgRegionActor, &rpcpb.SlgRegionInitAsk{Rx: slgRegionActor.ID.RX, Ry: slgRegionActor.ID.RY})
	}

	switch ask.GetOpType() {
	case RegionOpPlaceCity:
		var req struct {
			ObjID        int64  `json:"objId"`
			PlayerID     int64  `json:"playerId"`
			Nickname     string `json:"nickname"`
			AllianceID   int64  `json:"allianceId"`
			AllianceTag  string `json:"allianceTag"`
			HomeSectorID int32  `json:"homeSectorId"`
			CastleLevel  int32  `json:"castleLevel"`
			Power        int64  `json:"power"`
			TargetX      int32  `json:"targetX"` // <=0 表示块内安全区随机找空位
			TargetY      int32  `json:"targetY"`
			CrossShadow  bool   `json:"crossShadow"`
			ShieldEndMs  int64  `json:"shieldEndMs"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)

		// 幂等防双城：若该玩家在本块已有主城则直接返回现有坐标
		for _, existing := range state.ObjMap {
			if existing.ObjType == 1 && existing.OwnerPlayerID == req.PlayerID {
				out, _ := json.Marshal(map[string]any{"objId": existing.ObjID, "x": existing.X, "y": existing.Y})
				return &rpcpb.SlgRegionOpAnswer{Ok: true, Payload: out}, nil
			}
		}

		var placeX, placeY int32
		found := false
		if req.TargetX > 0 && req.TargetY > 0 {
			if slgRegionManager.canPlaceFootprint(state, req.TargetX, req.TargetY, 2) {
				placeX, placeY, found = req.TargetX, req.TargetY, true
			}
		} else {
			baseX := state.RX * worldmodel.DefaultRegionSize
			baseY := state.RY * worldmodel.DefaultRegionSize
			rng := rand.New(rand.NewPCG(uint64(clock.NowMillis()+req.PlayerID), uint64(state.RX*31+state.RY+7)))
			for attempt := 0; attempt < 200; attempt++ {
				x := baseX + int32(rng.IntN(int(worldmodel.DefaultRegionSize-8))) + 4
				y := baseY + int32(rng.IntN(int(worldmodel.DefaultRegionSize-8))) + 4
				if slgRegionManager.canPlaceFootprint(state, x, y, 2) {
					placeX, placeY, found = x, y, true
					break
				}
			}
		}
		if !found {
			return &rpcpb.SlgRegionOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)}, nil
		}

		objID := req.ObjID
		if objID <= 0 {
			var err error
			objID, err = slgRegionManager.idService.NextMapObjID()
			if err != nil {
				return &rpcpb.SlgRegionOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
			}
		}
		cityObj := &db.DbSlgMapObj{
			ObjID:         objID,
			ObjType:       1,
			ConfigID:      1,
			RegionX:       state.RX,
			RegionY:       state.RY,
			X:             placeX,
			Y:             placeY,
			Footprint:     2,
			Level:         req.CastleLevel,
			Name:          req.Nickname + "的城堡",
			OwnerPlayerID: req.PlayerID,
			OwnerName:     req.Nickname,
			AllianceID:    req.AllianceID,
			AllianceTag:   req.AllianceTag,
			HomeSectorID:  req.HomeSectorID,
			ShieldEndMs:   req.ShieldEndMs,
			WallHP:        10000,
			MaxWallHP:     10000,
			CrossShadow:   req.CrossShadow,
			Power:         req.Power,
			UpdatedAt:     clock.NowMillis(),
		}
		// 主城建城立即同步落盘（保证唯一部分索引 uniq_owner_city 硬约束生效）
		if mongo.Db.DbSlgMapObj != nil {
			if err := mongo.Db.DbSlgMapObj.Replace(cityObj.ObjID, cityObj); err != nil {
				slog.Warn("replace city obj failed", "playerId", req.PlayerID, "error", err)
			}
		}
		slgRegionManager.addObjToState(state, cityObj, false)
		cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, placeX, placeY)
		slgRegionManager.broadcastObjEnter(state, cx, cy, cityObj)

		out, _ := json.Marshal(map[string]any{"objId": cityObj.ObjID, "x": placeX, "y": placeY})
		return &rpcpb.SlgRegionOpAnswer{Ok: true, Payload: out}, nil

	case RegionOpRemoveObj:
		var req struct {
			ObjID int64 `json:"objId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		removed := slgRegionManager.removeObjFromState(state, req.ObjID)
		if removed != nil && mongo.Db.DbSlgMapObj != nil {
			_, _ = mongo.Db.DbSlgMapObj.DeleteOne(req.ObjID)
			delete(state.DeletedObjIDs, req.ObjID)
		}
		return &rpcpb.SlgRegionOpAnswer{Ok: true}, nil

	case RegionOpSetShadow:
		var req struct {
			ObjID       int64 `json:"objId"`
			CrossShadow bool  `json:"crossShadow"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		if obj := state.ObjMap[req.ObjID]; obj != nil {
			obj.CrossShadow = req.CrossShadow
			state.DirtyObjIDs[obj.ObjID] = true
			if mongo.Db.DbSlgMapObj != nil {
				_ = mongo.Db.DbSlgMapObj.Replace(obj.ObjID, obj)
			}
			cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, obj.X, obj.Y)
			slgRegionManager.broadcastObjEnter(state, cx, cy, obj)
		}
		return &rpcpb.SlgRegionOpAnswer{Ok: true}, nil

	case RegionOpSyncCityMeta:
		var req struct {
			ObjID       int64  `json:"objId"`
			Nickname    string `json:"nickname"`
			AllianceID  int64  `json:"allianceId"`
			AllianceTag string `json:"allianceTag"`
			CastleLevel int32  `json:"castleLevel"`
			Power       int64  `json:"power"`
			ShieldEndMs int64  `json:"shieldEndMs"`
			WallHP      int32  `json:"wallHp"`
			MaxWallHP   int32  `json:"maxWallHp"`
			BurnEndMs   int64  `json:"burnEndMs"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		if obj := state.ObjMap[req.ObjID]; obj != nil {
			if req.Nickname != "" {
				obj.OwnerName = req.Nickname
				obj.Name = req.Nickname + "的城堡"
			}
			obj.AllianceID = req.AllianceID
			obj.AllianceTag = req.AllianceTag
			if req.CastleLevel > 0 {
				obj.Level = req.CastleLevel
			}
			obj.Power = req.Power
			obj.ShieldEndMs = req.ShieldEndMs
			if req.MaxWallHP > 0 {
				obj.MaxWallHP = req.MaxWallHP
				obj.WallHP = req.WallHP
			}
			obj.BurnEndMs = req.BurnEndMs
			state.DirtyObjIDs[obj.ObjID] = true
			cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, obj.X, obj.Y)
			slgRegionManager.broadcastObjEnter(state, cx, cy, obj)
		}
		return &rpcpb.SlgRegionOpAnswer{Ok: true}, nil

	case RegionOpSubscribeViewport:
		var req struct {
			PlayerID int64 `json:"playerId"`
			MinX     int32 `json:"minX"`
			MinY     int32 `json:"minY"`
			MaxX     int32 `json:"maxX"`
			MaxY     int32 `json:"maxY"`
			Unsub    bool  `json:"unsub"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		oldCells := state.WatcherCells[req.PlayerID]
		for cKey := range oldCells {
			delete(state.AoiCells[cKey[0]][cKey[1]].Watchers, req.PlayerID)
		}
		if req.Unsub {
			delete(state.WatcherCells, req.PlayerID)
			return &rpcpb.SlgRegionOpAnswer{Ok: true}, nil
		}

		// 计算本 Region 内覆盖的 20×20 桶（带 +10 格滞后防抖缓冲）
		baseX := state.RX * worldmodel.DefaultRegionSize
		baseY := state.RY * worldmodel.DefaultRegionSize
		lMinX := regionutil.Max32(0, req.MinX-10-baseX)
		lMinY := regionutil.Max32(0, req.MinY-10-baseY)
		lMaxX := regionutil.Min32(worldmodel.DefaultRegionSize-1, req.MaxX+10-baseX)
		lMaxY := regionutil.Min32(worldmodel.DefaultRegionSize-1, req.MaxY+10-baseY)

		newCells := make(map[[2]int32]bool)
		seenObj := make(map[int64]bool)
		seenTroop := make(map[int64]bool)
		seenLine := make(map[int64]bool)
		objs := make([]*clientpb.SlgMapObjBrief, 0)
		troops := make([]*clientpb.SlgTroopBrief, 0)
		lines := make([]*clientpb.SlgMarchLine, 0)

		if lMinX <= lMaxX && lMinY <= lMaxY {
			cMinX := lMinX / worldmodel.DefaultAoiCell
			cMaxX := lMaxX / worldmodel.DefaultAoiCell
			cMinY := lMinY / worldmodel.DefaultAoiCell
			cMaxY := lMaxY / worldmodel.DefaultAoiCell
			for cx := cMinX; cx <= cMaxX && cx < 5; cx++ {
				for cy := cMinY; cy <= cMaxY && cy < 5; cy++ {
					newCells[[2]int32{cx, cy}] = true
					cell := state.AoiCells[cx][cy]
					cell.Watchers[req.PlayerID] = true
					for objID := range cell.ObjIDs {
						if !seenObj[objID] {
							seenObj[objID] = true
							if obj := state.ObjMap[objID]; obj != nil {
								objs = append(objs, slgRegionManager.slgRegionProtoManager.ToObjBriefProto(state, obj))
							}
						}
					}
					for trID := range cell.TroopIDs {
						if !seenTroop[trID] {
							seenTroop[trID] = true
							if tr := state.TroopMap[trID]; tr != nil {
								troops = append(troops, slgRegionManager.slgRegionProtoManager.ToTroopBriefProto(state, tr))
							}
						}
					}
					for lineID := range cell.PassingLineIDs {
						if !seenLine[lineID] {
							seenLine[lineID] = true
							if ln := state.PassingLines[lineID]; ln != nil {
								lines = append(lines, ln)
							}
						}
					}
				}
			}
		}
		if len(newCells) == 0 {
			delete(state.WatcherCells, req.PlayerID)
		} else {
			state.WatcherCells[req.PlayerID] = newCells
		}

		snapBytes, _ := proto.Marshal(&clientpb.SlgViewportSnapshotPush{
			ServerId:     state.ServerID,
			MapSize:      worldmodel.DefaultMapSize,
			Objs:         objs,
			Troops:       troops,
			Lines:        lines,
			ServerTimeMs: clock.NowMillis(),
		})
		return &rpcpb.SlgRegionOpAnswer{Ok: true, Payload: snapBytes}, nil

	case RegionOpObjDetail:
		var req struct {
			ObjID int64 `json:"objId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		obj := state.ObjMap[req.ObjID]
		if obj == nil {
			return &rpcpb.SlgRegionOpAnswer{Ok: false}, nil
		}
		detail := &clientpb.SlgMapObjDetail{
			Brief:                 slgRegionManager.slgRegionProtoManager.ToObjBriefProto(state, obj),
			RemainResource:        obj.RemainResource,
			TotalResource:         obj.TotalResource,
			GarrisonTroopCount:    obj.MonsterTroops,
			BuildProgressPermille: obj.BuildProgressPermille,
			OccupyAllianceName:    obj.AllianceName,
			Power:                 obj.Power,
			ResourceItemId:        obj.ResourceItemID,
			BaseGatherRatePm:      obj.BaseGatherRatePerMin,
			WallHp:                obj.WallHP,
			MaxWallHp:             obj.MaxWallHP,
			BurnEndMs:             obj.BurnEndMs,
		}
		if trID := state.ObjGatherTroop[obj.ObjID]; trID > 0 {
			if tr := state.TroopMap[trID]; tr != nil {
				detail.GatheringTroopId = tr.TroopID
				detail.GatheringPlayerId = tr.OwnerPlayerID
				detail.GatheringPlayerName = tr.OwnerName
				detail.GatheringTroopCount = regionutil.SumUnits(tr.Units)
				detail.GatheredAmount = tr.CarriedAmount
				detail.GatherLoadCap = tr.LoadCap
				detail.GatherSpeedPm = tr.GatherRatePerMin
				if tr.GatherRatePerMin > 0 {
					remRes := regionutil.Min64(obj.RemainResource, tr.LoadCap-tr.CarriedAmount)
					if remRes > 0 {
						detail.GatherRemainSec = int32(remRes * 60 / int64(tr.GatherRatePerMin))
					}
				}
			}
		}
		raw, _ := proto.Marshal(detail)
		return &rpcpb.SlgRegionOpAnswer{Ok: true, Payload: raw}, nil

	case RegionOpSearchNearest:
		var req struct {
			ObjType int32 `json:"objType"`
			Level   int32 `json:"level"`
			OriginX int32 `json:"originX"`
			OriginY int32 `json:"originY"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		var best *db.DbSlgMapObj
		bestDist := math.MaxFloat64
		for _, obj := range state.ObjMap {
			if obj.ObjType != req.ObjType {
				continue
			}
			if req.Level > 0 && obj.Level != req.Level {
				continue
			}
			d := math.Hypot(float64(obj.X-req.OriginX), float64(obj.Y-req.OriginY))
			if d < bestDist {
				bestDist = d
				best = obj
			}
		}
		if best == nil {
			return &rpcpb.SlgRegionOpAnswer{Ok: false}, nil
		}
		raw, _ := proto.Marshal(slgRegionManager.slgRegionProtoManager.ToObjBriefProto(state, best))
		return &rpcpb.SlgRegionOpAnswer{Ok: true, Payload: raw}, nil

	case RegionOpSpawnTroop:
		var tr db.DbSlgTroop
		_ = json.Unmarshal(ask.GetPayload(), &tr)
		if tr.TroopID <= 0 {
			tr.TroopID, _ = slgRegionManager.idService.NextTroopID()
		}
		// 按目标实际占地半径校准抵达时间，使客户端 60fps 插值与服务端接战停靠时刻严丝合缝
		if len(tr.Waypoints) >= 2 && tr.MoveSpeedTilesPerSec > 0 {
			targetFootprint := int32(1)
			if tr.TargetObjID > 0 {
				if targetObj := state.ObjMap[tr.TargetObjID]; targetObj != nil && targetObj.Footprint > 0 {
					targetFootprint = targetObj.Footprint
				}
			}
			stopDistTiles := regionutil.ResolveMarchStopDistX100(
				tr.MarchType,
				tr.AttackRangeX100,
				targetFootprint,
				tr.State == int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING),
			) / 100.0
			totalDist := worldmodel.PathLengthTiles(tr.Waypoints)
			effectiveDist := math.Max(0.3, totalDist-stopDistTiles)
			tr.ArriveTimeMs = tr.DepartTimeMs + int64(math.Max(400, effectiveDist/tr.MoveSpeedTilesPerSec*1000))
		}
		slgRegionManager.addTroopToState(state, &tr, true)
		slgRegionManager.syncMarchLineAcrossRegions(state.ServerID, &tr, false)
		cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, tr.CurX100/100, tr.CurY100/100)
		slgRegionManager.broadcastTroopEnter(state, cx, cy, &tr)
		raw, _ := proto.Marshal(slgRegionManager.slgRegionProtoManager.ToTroopBriefProto(state, &tr))
		return &rpcpb.SlgRegionOpAnswer{Ok: true, Payload: raw}, nil

	case RegionOpTroopHandover:
		// 严格单向异步跨 Region 交接（幂等防重：若已存在则忽略）
		var tr db.DbSlgTroop
		_ = json.Unmarshal(ask.GetPayload(), &tr)
		if _, exists := state.TroopMap[tr.TroopID]; exists {
			return &rpcpb.SlgRegionOpAnswer{Ok: true}, nil
		}
		slgRegionManager.addTroopToState(state, &tr, true)
		cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, tr.CurX100/100, tr.CurY100/100)
		slgRegionManager.broadcastTroopEnter(state, cx, cy, &tr)
		return &rpcpb.SlgRegionOpAnswer{Ok: true}, nil

	case RegionOpLineSync:
		var req struct {
			Remove  bool       `json:"remove"`
			TroopID int64      `json:"troopId"`
			Cells   [][2]int32 `json:"cells"`
			LineRaw []byte     `json:"lineRaw"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		if req.Remove {
			delete(state.PassingLines, req.TroopID)
			for cx := 0; cx < 5; cx++ {
				for cy := 0; cy < 5; cy++ {
					cell := state.AoiCells[cx][cy]
					if cell.PassingLineIDs[req.TroopID] {
						delete(cell.PassingLineIDs, req.TroopID)
						slgRegionManager.pushDeltaToCellWatchers(state, cell, &clientpb.SlgMapDeltaPush{
							ServerId:     state.ServerID,
							LeaveLineIds: []int64{req.TroopID},
							ServerTimeMs: clock.NowMillis(),
						})
					}
				}
			}
			return &rpcpb.SlgRegionOpAnswer{Ok: true}, nil
		}
		var line clientpb.SlgMarchLine
		if err := proto.Unmarshal(req.LineRaw, &line); err == nil {
			state.PassingLines[line.GetTroopId()] = &line
			for _, c := range req.Cells {
				if c[0] >= 0 && c[0] < 5 && c[1] >= 0 && c[1] < 5 {
					cell := state.AoiCells[c[0]][c[1]]
					cell.PassingLineIDs[line.GetTroopId()] = true
					slgRegionManager.pushDeltaToCellWatchers(state, cell, &clientpb.SlgMapDeltaPush{
						ServerId:     state.ServerID,
						EnterLines:   []*clientpb.SlgMarchLine{&line},
						ServerTimeMs: clock.NowMillis(),
					})
				}
			}
		}
		return &rpcpb.SlgRegionOpAnswer{Ok: true}, nil

	case RegionOpRedirectTroop:
		var req struct {
			PlayerID      int64 `json:"playerId"`
			TroopID       int64 `json:"troopId"`
			TargetX       int32 `json:"targetX"`
			TargetY       int32 `json:"targetY"`
			TargetObjID   int64 `json:"targetObjId"`
			TargetTroopID int64 `json:"targetTroopId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		tr := state.TroopMap[req.TroopID]
		if tr == nil || tr.OwnerPlayerID != req.PlayerID {
			return &rpcpb.SlgRegionOpAnswer{Ok: false}, nil
		}
		// 若正在战斗中，转发给 SlgBattleActor 执行实时换目标/风筝走位
		if bID := state.TroopBattleID[tr.TroopID]; bID > 0 {
			slgRegionManager.slgBattleService.PostRedirectBattle(bID, tr.TroopID, req.TargetTroopID, req.TargetX*100, req.TargetY*100)
			raw, _ := proto.Marshal(slgRegionManager.slgRegionProtoManager.ToTroopBriefProto(state, tr))
			return &rpcpb.SlgRegionOpAnswer{Ok: true, Payload: raw}, nil
		}
		slgRegionManager.redirectMarch(state, tr, req.TargetX, req.TargetY, req.TargetObjID, req.TargetTroopID, int32(clientpb.SlgMarchType_SLG_MARCH_MOVE_AND_CAMP))
		raw, _ := proto.Marshal(slgRegionManager.slgRegionProtoManager.ToTroopBriefProto(state, tr))
		return &rpcpb.SlgRegionOpAnswer{Ok: true, Payload: raw}, nil

	case RegionOpSpeedupTroop:
		var req struct {
			PlayerID int64 `json:"playerId"`
			TroopID  int64 `json:"troopId"`
			RatioPct int32 `json:"ratioPct"` // 默认 25%
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		tr := state.TroopMap[req.TroopID]
		if tr == nil || tr.OwnerPlayerID != req.PlayerID {
			return &rpcpb.SlgRegionOpAnswer{Ok: false}, nil
		}
		nowMs := clock.NowMillis()
		tr.MoveSpeedTilesPerSec *= 1.35
		rem := tr.ArriveTimeMs - nowMs
		if rem > 1000 {
			tr.ArriveTimeMs = nowMs + rem*75/100
		}
		state.DirtyTroopIDs[tr.TroopID] = true
		raw, _ := proto.Marshal(slgRegionManager.slgRegionProtoManager.ToTroopBriefProto(state, tr))
		return &rpcpb.SlgRegionOpAnswer{Ok: true, Payload: raw}, nil

	case RegionOpRecallTroop:
		var req struct {
			PlayerID int64 `json:"playerId"`
			TroopID  int64 `json:"troopId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		tr := state.TroopMap[req.TroopID]
		if tr == nil || tr.OwnerPlayerID != req.PlayerID {
			return &rpcpb.SlgRegionOpAnswer{Ok: false}, nil
		}
		if bID := state.TroopBattleID[tr.TroopID]; bID > 0 {
			slgRegionManager.slgBattleService.PostRetreatBattle(bID, tr.TroopID)
		} else {
			slgRegionManager.startReturnHome(state, tr)
		}
		raw, _ := proto.Marshal(slgRegionManager.slgRegionProtoManager.ToTroopBriefProto(state, tr))
		return &rpcpb.SlgRegionOpAnswer{Ok: true, Payload: raw}, nil

	case RegionOpBroadcastBattle:
		var frame clientpb.SlgBattleFramePush
		if err := proto.Unmarshal(ask.GetPayload(), &frame); err == nil {
			cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, frame.GetCenterX(), frame.GetCenterY())
			watchers := slgRegionManager.collectCellAndNeighborWatchers(state, cx, cy)
			for pid := range watchers {
				slgRegionManager.playerService.PushProtoToPlayer(pid, clientpb.MsgId_SLG_BATTLE_FRAME_PUSH, &frame)
			}
		}
		return &rpcpb.SlgRegionOpAnswer{Ok: true}, nil

	case RegionOpBattleFinished:
		var res battlemgr.BattleFinishResult
		_ = json.Unmarshal(ask.GetPayload(), &res)
		slgRegionManager.handleBattleFinishedInRegion(state, &res)
		return &rpcpb.SlgRegionOpAnswer{Ok: true}, nil

	case RegionOpPlaceFlag:
		var req struct {
			ObjType      int32  `json:"objType"`
			X            int32  `json:"x"`
			Y            int32  `json:"y"`
			PlayerID     int64  `json:"playerId"`
			Nickname     string `json:"nickname"`
			AllianceID   int64  `json:"allianceId"`
			AllianceTag  string `json:"allianceTag"`
			HomeSectorID int32  `json:"homeSectorId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		fp := int32(1)
		name := fmt.Sprintf("[%s]联盟旗帜", req.AllianceTag)
		if req.ObjType == int32(clientpb.SlgMapObjType_SLG_MAP_OBJ_ALLIANCE_FORT) {
			fp = 2
			name = fmt.Sprintf("[%s]联盟要塞", req.AllianceTag)
		}
		if !slgRegionManager.canPlaceFootprint(state, req.X, req.Y, fp) {
			return &rpcpb.SlgRegionOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)}, nil
		}
		objID, _ := slgRegionManager.idService.NextMapObjID()
		obj := &db.DbSlgMapObj{
			ObjID:                 objID,
			ObjType:               req.ObjType,
			ConfigID:              req.ObjType * 100,
			RegionX:               state.RX,
			RegionY:               state.RY,
			X:                     req.X,
			Y:                     req.Y,
			Footprint:             fp,
			Level:                 1,
			Name:                  name,
			OwnerPlayerID:         req.PlayerID,
			OwnerName:             req.Nickname,
			AllianceID:            req.AllianceID,
			AllianceTag:           req.AllianceTag,
			AllianceName:          req.AllianceTag,
			HomeSectorID:          req.HomeSectorID,
			BuildProgressPermille: 1000,
			MonsterTroops:         500,
			MonsterMaxTroops:      500,
			UpdatedAt:             clock.NowMillis(),
		}
		slgRegionManager.addObjToState(state, obj, true)
		cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, obj.X, obj.Y)
		slgRegionManager.broadcastObjEnter(state, cx, cy, obj)
		out, _ := json.Marshal(map[string]any{"objId": objID})
		return &rpcpb.SlgRegionOpAnswer{Ok: true, Payload: out}, nil

	case RegionOpQueryStrategics:
		nodes := make([]*clientpb.SlgStrategicNode, 0)
		territories := make([]*clientpb.SlgMacroTerritory, 0)
		hotspots := make([]*clientpb.SlgMacroHotspot, 0)
		for _, obj := range state.ObjMap {
			if obj.ObjType == 10 || obj.ObjType == 11 || obj.ObjType == 12 {
				nodes = append(nodes, &clientpb.SlgStrategicNode{
					ObjId:             obj.ObjID,
					ObjType:           clientpb.SlgMapObjType(obj.ObjType),
					Name:              obj.Name,
					X:                 obj.X,
					Y:                 obj.Y,
					OwnerAllianceId:   obj.AllianceID,
					OwnerAllianceName: obj.AllianceName,
				})
				hsType := int32(2)
				if obj.ObjType == 12 {
					hsType = 1
				} else if obj.ObjType == 11 {
					hsType = 3
				}
				hotspots = append(hotspots, &clientpb.SlgMacroHotspot{
					HotspotType:     hsType,
					X:               obj.X,
					Y:               obj.Y,
					Label:           obj.Name,
					OwnerAllianceId: obj.AllianceID,
				})
			} else if obj.ObjType == 8 || obj.ObjType == 9 {
				rad := int32(7)
				if obj.ObjType == 9 {
					rad = 14
				}
				territories = append(territories, &clientpb.SlgMacroTerritory{
					AllianceId:   obj.AllianceID,
					AllianceName: obj.AllianceTag,
					CenterX:      obj.X,
					CenterY:      obj.Y,
					Radius:       rad,
					HomeSectorId: obj.HomeSectorID,
				})
			}
			if state.ObjBattleID[obj.ObjID] > 0 {
				hotspots = append(hotspots, &clientpb.SlgMacroHotspot{
					HotspotType: 4,
					X:           obj.X,
					Y:           obj.Y,
					Label:       "激烈交火",
				})
			}
		}
		out, _ := json.Marshal(map[string]any{
			"nodes":       nodes,
			"territories": territories,
			"hotspots":    hotspots,
		})
		return &rpcpb.SlgRegionOpAnswer{Ok: true, Payload: out}, nil

	case RegionOpCountPlayerTroops:
		var req struct {
			PlayerID int64 `json:"playerId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		var count int32
		for _, tr := range state.TroopMap {
			if tr.OwnerPlayerID == req.PlayerID {
				count++
			}
		}
		out, _ := json.Marshal(map[string]any{"count": count})
		return &rpcpb.SlgRegionOpAnswer{Ok: true, Payload: out}, nil

	case RegionOpRecallAllOfPlayer:
		var req struct {
			PlayerID int64 `json:"playerId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		for tid, tr := range state.TroopMap {
			if tr.OwnerPlayerID != req.PlayerID {
				continue
			}
			if bID := state.TroopBattleID[tid]; bID > 0 {
				slgRegionManager.slgBattleService.PostRetreatBattle(bID, tid)
			}
			slgRegionManager.removeTroopFromState(state, tid, true)
			slgRegionManager.syncMarchLineAcrossRegions(state.ServerID, tr, true)
			slgRegionManager.creditTroopBackHome(tr)
		}
		return &rpcpb.SlgRegionOpAnswer{Ok: true}, nil
	}

	return &rpcpb.SlgRegionOpAnswer{Ok: false}, nil
}

/*
功能: HandleRegionTick 2Hz（500ms）推进本 Region 全部在外部队移动、采集、跨区单向 Handover 与 30s 脏盘批量落库
*/
func (slgRegionManager *SlgRegionManager) HandleRegionTick(slgRegionActor *regionactor.SlgRegionActor, ask *rpcpb.SlgRegionTickAsk) (*rpcpb.SlgRegionTickAnswer, error) {
	state := slgRegionActor.State
	if !state.Initialized {
		return &rpcpb.SlgRegionTickAnswer{Ok: true}, nil
	}
	nowMs := ask.GetNowMs()
	if nowMs <= 0 {
		nowMs = clock.NowMillis()
	}

	troopIDs := make([]int64, 0, len(state.TroopMap))
	for tid := range state.TroopMap {
		troopIDs = append(troopIDs, tid)
	}
	for _, tid := range troopIDs {
		tr := state.TroopMap[tid]
		if tr == nil {
			continue
		}
		slgRegionManager.advanceTroop(state, tr, nowMs)
	}

	if ask.GetFlushDb() {
		slgRegionManager.flushDirtyToMongo(state)
	}
	return &rpcpb.SlgRegionTickAnswer{Ok: true}, nil
}

/*
功能: HandleRegionShutdown 停服全量刷盘后关闭 RegionActor
*/
func (slgRegionManager *SlgRegionManager) HandleRegionShutdown(slgRegionActor *regionactor.SlgRegionActor) (*rpcpb.SlgRegionShutdownAnswer, error) {
	if slgRegionActor.State != nil && slgRegionActor.State.Initialized {
		for objID := range slgRegionActor.State.ObjMap {
			slgRegionActor.State.DirtyObjIDs[objID] = true
		}
		for tid := range slgRegionActor.State.TroopMap {
			slgRegionActor.State.DirtyTroopIDs[tid] = true
		}
		slgRegionManager.flushDirtyToMongo(slgRegionActor.State)
	}
	slgRegionActor.Close()
	return &rpcpb.SlgRegionShutdownAnswer{Ok: true}, nil
}

/*
功能: flushDirtyToMongo 将当前脏状态数据持久化回写至 MongoDB
*/
func (slgRegionManager *SlgRegionManager) flushDirtyToMongo(state *regionactor.SlgRegionActorState) {
	if mongo.Db.DbSlgMapObj != nil {
		for objID := range state.DirtyObjIDs {
			if obj := state.ObjMap[objID]; obj != nil {
				_ = mongo.Db.DbSlgMapObj.Replace(objID, obj)
			}
		}
		for objID := range state.DeletedObjIDs {
			_, _ = mongo.Db.DbSlgMapObj.DeleteOne(objID)
		}
	}
	if mongo.Db.DbSlgTroop != nil {
		for tid := range state.DirtyTroopIDs {
			if tr := state.TroopMap[tid]; tr != nil {
				_ = mongo.Db.DbSlgTroop.Replace(tid, tr)
			}
		}
		for tid := range state.DeletedTroopIDs {
			_, _ = mongo.Db.DbSlgTroop.DeleteOne(tid)
		}
	}
	state.DirtyObjIDs = make(map[int64]bool)
	state.DeletedObjIDs = make(map[int64]bool)
	state.DirtyTroopIDs = make(map[int64]bool)
	state.DeletedTroopIDs = make(map[int64]bool)
}

/*
功能: advanceTroop 按时间步长推进单支部队沿路径点移动并处理跨块交接与抵达事件
*/
func (slgRegionManager *SlgRegionManager) advanceTroop(state *regionactor.SlgRegionActorState, tr *db.DbSlgTroop, nowMs int64) {
	dtSec := float64(nowMs-tr.LastTickMs) / 1000.0
	if dtSec <= 0 {
		tr.LastTickMs = nowMs
		return
	}
	tr.LastTickMs = nowMs

	// 1. 采集中：按采集速率累计资源，采满负重或矿点枯竭则自动返城
	if tr.State == int32(clientpb.SlgTroopState_SLG_TROOP_GATHERING) {
		obj := state.ObjMap[tr.TargetObjID]
		if obj == nil || obj.RemainResource <= 0 {
			slgRegionManager.finishGatherAndReturn(state, tr, obj)
			return
		}
		ratePerSec := float64(tr.GatherRatePerMin) / 60.0
		if ratePerSec < 5 {
			ratePerSec = 15
		}
		gain := int64(math.Round(ratePerSec * dtSec))
		if gain <= 0 {
			gain = 1
		}
		space := tr.LoadCap - tr.CarriedAmount
		if gain > space {
			gain = space
		}
		if gain > obj.RemainResource {
			gain = obj.RemainResource
		}
		tr.CarriedAmount += gain
		obj.RemainResource -= gain
		state.DirtyTroopIDs[tr.TroopID] = true
		state.DirtyObjIDs[obj.ObjID] = true

		if tr.CarriedAmount >= tr.LoadCap || obj.RemainResource <= 0 {
			slgRegionManager.finishGatherAndReturn(state, tr, obj)
		}
		return
	}

	// 2. 仅行军中 / 返程中推进位置
	if tr.State != int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING) &&
		tr.State != int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING) {
		return
	}

	oldCX, oldCY := slgRegionManager.regionCellOf(state.RX, state.RY, tr.CurX100/100, tr.CurY100/100)
	isReturning := tr.State == int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING)
	targetFootprint := int32(1)
	if !isReturning && tr.TargetObjID > 0 {
		if targetObj := state.ObjMap[tr.TargetObjID]; targetObj != nil && targetObj.Footprint > 0 {
			targetFootprint = targetObj.Footprint
		}
	}
	stopDistX100 := regionutil.ResolveMarchStopDistX100(tr.MarchType, tr.AttackRangeX100, targetFootprint, isReturning)
	moveDistX100 := tr.MoveSpeedTilesPerSec * dtSec * 100.0
	arrived := slgRegionManager.moveAlongWaypointsWithStop(tr, moveDistX100, stopDistX100)
	state.DirtyTroopIDs[tr.TroopID] = true

	// 3. 跨 Region 边界检测 -> 严格单向异步 PostProto(RegionOpTroopHandover) 零死锁交接！
	tm := worldmodel.SharedTerrainMap()
	newRX, newRY := tm.RegionOf(tr.CurX100/100, tr.CurY100/100)
	if !arrived && (newRX != state.RX || newRY != state.RY) {
		slgRegionManager.removeTroopFromState(state, tr.TroopID, false)
		trCopy := *tr
		trCopy.RegionX = newRX
		trCopy.RegionY = newRY
		raw, _ := json.Marshal(&trCopy)
		_ = slgRegionManager.actorManager.PostProto(
			regionactor.SlgRegionActorID{ServerID: state.ServerID, RX: newRX, RY: newRY},
			&rpcpb.SlgRegionOpAsk{OpType: RegionOpTroopHandover, Payload: raw},
		)
		return
	}

	// 4. 更新本 Region 内 AOI 桶并差量推送
	newCX, newCY := slgRegionManager.regionCellOf(state.RX, state.RY, tr.CurX100/100, tr.CurY100/100)
	if oldCX != newCX || oldCY != newCY {
		delete(state.AoiCells[oldCX][oldCY].TroopIDs, tr.TroopID)
		state.AoiCells[newCX][newCY].TroopIDs[tr.TroopID] = true
	}
	slgRegionManager.broadcastTroopEnter(state, newCX, newCY, tr)

	// 5. 抵达目标点：分派返城入账或 14 种行军到达行为！
	if arrived {
		if tr.State == int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING) {
			slgRegionManager.removeTroopFromState(state, tr.TroopID, true)
			slgRegionManager.syncMarchLineAcrossRegions(state.ServerID, tr, true)
			slgRegionManager.creditTroopBackHome(tr)
			return
		}
		slgRegionManager.onTroopArrived(state, tr)
	}
}

/*
功能: moveAlongWaypointsWithStop 按固定步长沿路径点折线推进部队，并在距目标中心 stopDistX100 外缘提前停靠开战（杜绝重叠）
*/
func (slgRegionManager *SlgRegionManager) moveAlongWaypointsWithStop(tr *db.DbSlgTroop, remainDistX100 float64, stopDistX100 float64) bool {
	if len(tr.Waypoints) == 0 {
		return true
	}
	last := tr.Waypoints[len(tr.Waypoints)-1]
	finalX := float64(last.X * 100)
	finalY := float64(last.Y * 100)
	cx := float64(tr.CurX100)
	cy := float64(tr.CurY100)

	if stopDistX100 > 0 && math.Hypot(finalX-cx, finalY-cy) <= stopDistX100 {
		return true
	}

	for remainDistX100 > 0 {
		nextIdx := int(tr.WaypointIdx) + 1
		if nextIdx >= len(tr.Waypoints) {
			if stopDistX100 <= 0 {
				tr.CurX100 = last.X * 100
				tr.CurY100 = last.Y * 100
			}
			return true
		}
		dstX := float64(tr.Waypoints[nextIdx].X * 100)
		dstY := float64(tr.Waypoints[nextIdx].Y * 100)
		prevX := cx
		prevY := cy
		dx := dstX - cx
		dy := dstY - cy
		segLen := math.Hypot(dx, dy)
		if segLen <= remainDistX100 || segLen < 1.0 {
			cx = dstX
			cy = dstY
			tr.WaypointIdx = int32(nextIdx)
			remainDistX100 -= segLen
		} else {
			ratio := remainDistX100 / segLen
			cx += dx * ratio
			cy += dy * ratio
			remainDistX100 = 0
		}

		// 若本步进入目标停靠/射程半径内，精准停在外缘不与目标实体重叠
		if stopDistX100 > 0 {
			distToFinal := math.Hypot(finalX-cx, finalY-cy)
			if distToFinal <= stopDistX100 {
				vx := prevX - finalX
				vy := prevY - finalY
				vLen := math.Hypot(vx, vy)
				if vLen > 1.0 {
					cx = finalX + (vx/vLen)*stopDistX100
					cy = finalY + (vy/vLen)*stopDistX100
				}
				tr.CurX100 = int32(math.Round(cx))
				tr.CurY100 = int32(math.Round(cy))
				return true
			}
		}
	}

	tr.CurX100 = int32(math.Round(cx))
	tr.CurY100 = int32(math.Round(cy))
	if stopDistX100 > 0 && math.Hypot(finalX-cx, finalY-cy) <= stopDistX100 {
		return true
	}
	return int(tr.WaypointIdx) >= len(tr.Waypoints)-1
}

/*
功能: onTroopArrived 完整分发 14 种 SLG 行军到达行为
*/
func (slgRegionManager *SlgRegionManager) onTroopArrived(state *regionactor.SlgRegionActorState, tr *db.DbSlgTroop) {
	slgRegionManager.syncMarchLineAcrossRegions(state.ServerID, tr, true)
	mType := clientpb.SlgMarchType(tr.MarchType)

	switch mType {
	case clientpb.SlgMarchType_SLG_MARCH_MOVE_AND_CAMP:
		tr.State = int32(clientpb.SlgTroopState_SLG_TROOP_CAMPING)
		cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, tr.CurX100/100, tr.CurY100/100)
		slgRegionManager.broadcastTroopEnter(state, cx, cy, tr)

	case clientpb.SlgMarchType_SLG_MARCH_SCOUT:
		// 高速斥候侦查：瞬采目标情报发侦查邮件并立刻返程
		obj := state.ObjMap[tr.TargetObjID]
		intel := map[string]any{
			"targetX": tr.TargetX,
			"targetY": tr.TargetY,
			"name":    "未知坐标",
		}
		if obj != nil {
			intel["name"] = obj.Name
			intel["level"] = obj.Level
			intel["ownerName"] = obj.OwnerName
			intel["allianceTag"] = obj.AllianceTag
			intel["power"] = obj.Power
			intel["garrisonTroops"] = obj.MonsterTroops
			intel["wallHp"] = obj.WallHP
			intel["remainResource"] = obj.RemainResource
		}
		intelJSON, _ := json.Marshal(intel)
		rpc.PostCenter(rpcpb.CenterRpcServiceClient.SendMail, &rpcpb.CenterSendMailAsk{
			ReceiverId:     tr.OwnerPlayerID,
			ReceiverServer: state.ServerID,
			Category:       int32(clientpb.MailCategory_MAIL_CATEGORY_SCOUT),
			Title:          fmt.Sprintf("斥候侦查报告 (%d,%d)", tr.TargetX, tr.TargetY),
			Content:        fmt.Sprintf("斥候已完成对 (%d,%d) 的情报侦查，详情见战报卡片。", tr.TargetX, tr.TargetY),
			ReportJson:     string(intelJSON),
		})
		slgRegionManager.startReturnHome(state, tr)

	case clientpb.SlgMarchType_SLG_MARCH_GATHER_RESOURCE:
		obj := state.ObjMap[tr.TargetObjID]
		if obj == nil || obj.RemainResource <= 0 {
			slgRegionManager.startReturnHome(state, tr)
			return
		}
		// 若已有敌方部队正在采集，立刻拉起实时抢矿 PvP 战斗！
		if occTroopID := state.ObjGatherTroop[obj.ObjID]; occTroopID > 0 && occTroopID != tr.TroopID {
			if occ := state.TroopMap[occTroopID]; occ != nil && !regionutil.IsSameSide(tr, occ) {
				slgRegionManager.launchTroopVsTroopBattle(state, tr, occ, "pvp_field", obj.ObjID)
				return
			}
		}
		tr.State = int32(clientpb.SlgTroopState_SLG_TROOP_GATHERING)
		tr.CarriedResourceItemID = obj.ResourceItemID
		baseRate := obj.BaseGatherRatePerMin
		if baseRate <= 0 {
			baseRate = 950
		}
		tr.GatherRatePerMin = int32(math.Round(float64(baseRate) * (1.0 + float64(tr.AttrSnapshot.GatherSpeedBps)/10000.0)))
		state.ObjGatherTroop[obj.ObjID] = tr.TroopID
		cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, tr.CurX100/100, tr.CurY100/100)
		slgRegionManager.broadcastTroopEnter(state, cx, cy, tr)

	case clientpb.SlgMarchType_SLG_MARCH_ATTACK_MONSTER,
		clientpb.SlgMarchType_SLG_MARCH_RALLY_START:
		obj := state.ObjMap[tr.TargetObjID]
		if obj == nil {
			slgRegionManager.startReturnHome(state, tr)
			return
		}
		kind := "pve"
		if obj.ObjType == 1 {
			kind = "city_siege"
		} else if obj.ObjType >= 8 && obj.ObjType <= 12 {
			kind = "building_siege"
		}
		slgRegionManager.launchTroopVsObjBattle(state, tr, obj, kind)

	case clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY:
		obj := state.ObjMap[tr.TargetObjID]
		if obj == nil || obj.CrossShadow || obj.ShieldEndMs > clock.NowMillis() {
			slgRegionManager.startReturnHome(state, tr)
			return
		}
		slgRegionManager.launchTroopVsObjBattle(state, tr, obj, "city_siege")

	case clientpb.SlgMarchType_SLG_MARCH_ATTACK_BUILDING:
		obj := state.ObjMap[tr.TargetObjID]
		if obj == nil {
			slgRegionManager.startReturnHome(state, tr)
			return
		}
		slgRegionManager.launchTroopVsObjBattle(state, tr, obj, "building_siege")

	case clientpb.SlgMarchType_SLG_MARCH_ATTACK_TROOP,
		clientpb.SlgMarchType_SLG_MARCH_RALLY_INTERCEPT:
		targetTr := state.TroopMap[tr.TargetTroopID]
		if targetTr == nil || regionutil.IsSameSide(tr, targetTr) {
			slgRegionManager.startReturnHome(state, tr)
			return
		}
		slgRegionManager.launchTroopVsTroopBattle(state, tr, targetTr, "pvp_field", 0)

	case clientpb.SlgMarchType_SLG_MARCH_REINFORCE_GARRISON:
		tr.State = int32(clientpb.SlgTroopState_SLG_TROOP_GARRISONED)
		cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, tr.CurX100/100, tr.CurY100/100)
		slgRegionManager.broadcastTroopEnter(state, cx, cy, tr)

	case clientpb.SlgMarchType_SLG_MARCH_BUILD_TERRITORY:
		if obj := state.ObjMap[tr.TargetObjID]; obj != nil && (obj.ObjType == 8 || obj.ObjType == 9) {
			obj.BuildProgressPermille = 1000
			state.DirtyObjIDs[obj.ObjID] = true
			cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, obj.X, obj.Y)
			slgRegionManager.broadcastObjEnter(state, cx, cy, obj)
		}
		slgRegionManager.startReturnHome(state, tr)

	case clientpb.SlgMarchType_SLG_MARCH_ALLIANCE_TRADE:
		if obj := state.ObjMap[tr.TargetObjID]; obj != nil && obj.OwnerPlayerID > 0 && len(tr.TradeResMap) > 0 {
			delivered := make(map[int32]int64, len(tr.TradeResMap))
			for itemID, amt := range tr.TradeResMap {
				if amt > 0 {
					delivered[itemID] = amt * 95 / 100 // 5% 商栈税率
				}
			}
			slgRegionManager.playerService.PostMarchReturn(obj.OwnerPlayerID, &rpcpb.PlayerMarchReturnAsk{
				RewardItems: delivered,
			})
			tr.TradeResMap = nil
		}
		slgRegionManager.startReturnHome(state, tr)

	case clientpb.SlgMarchType_SLG_MARCH_EXPLORE_DISCOVERY:
		obj := state.ObjMap[tr.TargetObjID]
		if obj != nil {
			if tr.RewardItems == nil {
				tr.RewardItems = make(map[int32]int64)
			}
			tr.RewardItems[1001] += 15000
			tr.RewardItems[1004] += 5000
			tr.RewardItems[50001] += 2
			tr.HeroExpGain += 200
			slgRegionManager.removeObjFromState(state, obj.ObjID)
			rpc.PostCenter(rpcpb.CenterRpcServiceClient.SendMail, &rpcpb.CenterSendMailAsk{
				ReceiverId:     tr.OwnerPlayerID,
				ReceiverServer: state.ServerID,
				Category:       int32(clientpb.MailCategory_MAIL_CATEGORY_GATHER),
				Title:          "远古遗迹奇遇探索收获",
				Content:        "部队探索遗迹发现丰厚宝藏：粮食 +15000、金币 +5000、5分钟加速卡 ×2！",
			})
		}
		slgRegionManager.startReturnHome(state, tr)

	case clientpb.SlgMarchType_SLG_MARCH_MONSTER_SIEGE:
		// 兽潮反向攻城抵达玩家主城
		if obj := state.ObjMap[tr.TargetObjID]; obj != nil {
			slgRegionManager.launchTroopVsObjBattle(state, tr, obj, "pve")
		} else {
			slgRegionManager.removeTroopFromState(state, tr.TroopID, true)
		}

	default:
		slgRegionManager.startReturnHome(state, tr)
	}
}

/*
功能: finishGatherAndReturn 结算矿点采集产出扣减矿量并切换部队为满载返城状态
*/
func (slgRegionManager *SlgRegionManager) finishGatherAndReturn(state *regionactor.SlgRegionActorState, tr *db.DbSlgTroop, obj *db.DbSlgMapObj) {
	if obj != nil {
		if state.ObjGatherTroop[obj.ObjID] == tr.TroopID {
			delete(state.ObjGatherTroop, obj.ObjID)
		}
		if obj.RemainResource <= 0 {
			slgRegionManager.removeObjFromState(state, obj.ObjID)
		}
	}
	if tr.CarriedResourceItemID > 0 && tr.CarriedAmount > 0 {
		if tr.RewardItems == nil {
			tr.RewardItems = make(map[int32]int64)
		}
		tr.RewardItems[tr.CarriedResourceItemID] += tr.CarriedAmount
		rpc.PostCenter(rpcpb.CenterRpcServiceClient.SendMail, &rpcpb.CenterSendMailAsk{
			ReceiverId:     tr.OwnerPlayerID,
			ReceiverServer: state.ServerID,
			Category:       int32(clientpb.MailCategory_MAIL_CATEGORY_GATHER),
			Title:          "资源采集完成报告",
			Content:        fmt.Sprintf("部队圆满完成野外采集，满载资源 %d 单位返回主城！", tr.CarriedAmount),
		})
	}
	slgRegionManager.startReturnHome(state, tr)
}

/*
功能: startReturnHome 将大地图部队切换为返城行军状态并重新规划返回主城的路线
*/
func (slgRegionManager *SlgRegionManager) startReturnHome(state *regionactor.SlgRegionActorState, tr *db.DbSlgTroop) {
	if tr.OwnerPlayerID <= 0 {
		// 兽潮等 NPC 部队无归城，直接清理
		slgRegionManager.removeTroopFromState(state, tr.TroopID, true)
		return
	}
	if tr.TargetObjID > 0 && state.ObjGatherTroop[tr.TargetObjID] == tr.TroopID {
		delete(state.ObjGatherTroop, tr.TargetObjID)
	}
	tm := worldmodel.SharedTerrainMap()
	sx, sy := tr.CurX100/100, tr.CurY100/100
	wps := worldmodel.FindPath(tm, sx, sy, tr.HomeCityX, tr.HomeCityY, tr.MarchType == int32(clientpb.SlgMarchType_SLG_MARCH_SCOUT))
	nowMs := clock.NowMillis()
	dist := worldmodel.PathLengthTiles(wps)
	speed := tr.MoveSpeedTilesPerSec
	if speed <= 0 {
		speed = 3.0
	}
	tr.State = int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING)
	tr.TargetX = tr.HomeCityX
	tr.TargetY = tr.HomeCityY
	tr.Waypoints = wps
	tr.WaypointIdx = 0
	tr.DepartTimeMs = nowMs
	tr.ArriveTimeMs = nowMs + int64(math.Max(1000, dist/speed*1000))
	tr.LastTickMs = nowMs
	state.DirtyTroopIDs[tr.TroopID] = true

	slgRegionManager.syncMarchLineAcrossRegions(state.ServerID, tr, false)
	cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, sx, sy)
	slgRegionManager.broadcastTroopEnter(state, cx, cy, tr)
}

/*
功能: redirectMarch 重新计算部队从当前位置前往新目标的 A* 路径并更新行军状态
*/
func (slgRegionManager *SlgRegionManager) redirectMarch(state *regionactor.SlgRegionActorState, tr *db.DbSlgTroop, tx, ty int32, targetObjID, targetTroopID int64, marchType int32) {
	if tr.TargetObjID > 0 && state.ObjGatherTroop[tr.TargetObjID] == tr.TroopID {
		delete(state.ObjGatherTroop, tr.TargetObjID)
	}
	slgRegionManager.syncMarchLineAcrossRegions(state.ServerID, tr, true)
	tm := worldmodel.SharedTerrainMap()
	sx, sy := tr.CurX100/100, tr.CurY100/100
	wps := worldmodel.FindPath(tm, sx, sy, tx, ty, false)
	nowMs := clock.NowMillis()
	dist := worldmodel.PathLengthTiles(wps)
	speed := tr.MoveSpeedTilesPerSec
	if speed <= 0 {
		speed = 2.5
	}
	targetFootprint := int32(1)
	if targetObjID > 0 {
		if targetObj := state.ObjMap[targetObjID]; targetObj != nil && targetObj.Footprint > 0 {
			targetFootprint = targetObj.Footprint
		}
	}
	stopDistTiles := regionutil.ResolveMarchStopDistX100(marchType, tr.AttackRangeX100, targetFootprint, false) / 100.0
	effectiveDist := math.Max(0.3, dist-stopDistTiles)
	tr.MarchType = marchType
	tr.State = int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING)
	tr.TargetX = tx
	tr.TargetY = ty
	tr.TargetObjID = targetObjID
	tr.TargetTroopID = targetTroopID
	tr.Waypoints = wps
	tr.WaypointIdx = 0
	tr.DepartTimeMs = nowMs
	tr.ArriveTimeMs = nowMs + int64(math.Max(400, effectiveDist/speed*1000))
	tr.LastTickMs = nowMs
	state.DirtyTroopIDs[tr.TroopID] = true
	slgRegionManager.syncMarchLineAcrossRegions(state.ServerID, tr, false)
	cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, sx, sy)
	slgRegionManager.broadcastTroopEnter(state, cx, cy, tr)
}

/*
功能: troopToBattleParticipant 将大地图行军部队转换为 SlgBattleActor 所需的参战单位快照
*/
func (slgRegionManager *SlgRegionManager) troopToBattleParticipant(tr *db.DbSlgTroop, side int32) *battleactor.BattleParticipant {
	var leadHero int32
	if len(tr.HeroIDs) > 0 {
		leadHero = tr.HeroIDs[0]
	}
	total := regionutil.SumUnits(tr.Units)
	return &battleactor.BattleParticipant{
		UnitEntityID:    tr.TroopID,
		Side:            side,
		OwnerPlayerID:   tr.OwnerPlayerID,
		Name:            tr.OwnerName,
		AllianceID:      tr.AllianceID,
		HomeSectorID:    tr.HomeSectorID,
		LeadHeroID:      leadHero,
		HeroIDs:         append([]int32(nil), tr.HeroIDs...),
		UnitClass:       tr.PrimaryUnitClass,
		BodyRadiusX100:  regionutil.TroopBodyRadiusX100,
		AttackRangeX100: tr.AttackRangeX100,
		MoveSpeedTiles:  tr.MoveSpeedTilesPerSec,
		X100:            tr.CurX100,
		Y100:            tr.CurY100,
		InitialUnits:    regionutil.CloneInt32Map(tr.Units),
		CurrentTroops:   total,
		MaxTroops:       total,
		Attr:            tr.AttrSnapshot,
	}
}

/*
功能: launchTroopVsObjBattle 在 Region 内为行军部队与静态地图对象（野怪/城池/据点）创建实时战局
*/
func (slgRegionManager *SlgRegionManager) launchTroopVsObjBattle(state *regionactor.SlgRegionActorState, tr *db.DbSlgTroop, obj *db.DbSlgMapObj, kind string) {
	tr.State = int32(clientpb.SlgTroopState_SLG_TROOP_FIGHTING)
	// 若该实体已在进行实时战斗，直接动态增援入团实现多队围殴！
	if existingBattleID := state.ObjBattleID[obj.ObjID]; existingBattleID > 0 {
		state.TroopBattleID[tr.TroopID] = existingBattleID
		slgRegionManager.slgBattleService.PostReinforceBattle(existingBattleID, slgRegionManager.troopToBattleParticipant(tr, 1))
		return
	}

	battleID, _ := slgRegionManager.idService.NextBattleID()
	state.ObjBattleID[obj.ObjID] = battleID
	state.TroopBattleID[tr.TroopID] = battleID

	defTroops := obj.MonsterTroops
	if defTroops <= 0 {
		defTroops = 600
	}
	var rewardExp int32 = 180
	var rewardItemID int32
	var rewardItemCount int64
	if cfg := config.Tables().TbSlgMapObjConfig.Get(obj.ConfigID); cfg != nil {
		rewardExp = cfg.RewardExp
		rewardItemID = cfg.RewardItemId
		rewardItemCount = int64(cfg.RewardItemCount)
	}
	leash := int32(0)
	if obj.ObjType == 6 || obj.ObjType == 7 {
		leash = 1000 // 野怪 10 格仇恨拉脱半径
	}
	defPart := &battleactor.BattleParticipant{
		UnitEntityID:    obj.ObjID,
		IsStaticObj:     true,
		Side:            2,
		OwnerPlayerID:   obj.OwnerPlayerID,
		Name:            obj.Name,
		AllianceID:      obj.AllianceID,
		HomeSectorID:    obj.HomeSectorID,
		UnitClass:       1,
		BodyRadiusX100:  regionutil.ObjBodyRadiusX100(obj.Footprint),
		AttackRangeX100: 150,
		MoveSpeedTiles:  1.4,
		X100:            obj.X * 100,
		Y100:            obj.Y * 100,
		HomeX100:        obj.X * 100,
		HomeY100:        obj.Y * 100,
		LeashRadiusX100: leash,
		InitialUnits:    map[int32]int32{11: defTroops},
		CurrentTroops:   defTroops,
		MaxTroops:       defTroops,
		Attr: worldsub.SlgBattleAttrSnapshot{
			Atk: int64(regionutil.Max32(90, obj.MonsterAtk)),
			Def: int64(regionutil.Max32(90, obj.MonsterDef)),
			HP:  120,
		},
		RewardExp:       rewardExp,
		RewardItemID:    rewardItemID,
		RewardItemCount: rewardItemCount,
	}

	slgRegionManager.slgBattleService.PostStartBattle(battlemgr.BattleCreatePayload{
		BattleID:     battleID,
		ServerID:     state.ServerID,
		OriginRX:     state.RX,
		OriginRY:     state.RY,
		BattleKind:   kind,
		TargetObjID:  obj.ObjID,
		CenterX:      obj.X,
		CenterY:      obj.Y,
		Participants: []*battleactor.BattleParticipant{slgRegionManager.troopToBattleParticipant(tr, 1), defPart},
	})
}

/*
功能: launchTroopVsTroopBattle 在 Region 内为两支敌对野外行军部队创建或并入实时团战
*/
func (slgRegionManager *SlgRegionManager) launchTroopVsTroopBattle(state *regionactor.SlgRegionActorState, atkTr, defTr *db.DbSlgTroop, kind string, objID int64) {
	atkTr.State = int32(clientpb.SlgTroopState_SLG_TROOP_FIGHTING)
	if existingBattleID := state.TroopBattleID[defTr.TroopID]; existingBattleID > 0 {
		state.TroopBattleID[atkTr.TroopID] = existingBattleID
		slgRegionManager.slgBattleService.PostReinforceBattle(existingBattleID, slgRegionManager.troopToBattleParticipant(atkTr, 1))
		return
	}
	defTr.State = int32(clientpb.SlgTroopState_SLG_TROOP_FIGHTING)
	battleID, _ := slgRegionManager.idService.NextBattleID()
	state.TroopBattleID[atkTr.TroopID] = battleID
	state.TroopBattleID[defTr.TroopID] = battleID
	if objID > 0 {
		state.ObjBattleID[objID] = battleID
	}

	slgRegionManager.slgBattleService.PostStartBattle(battlemgr.BattleCreatePayload{
		BattleID:     battleID,
		ServerID:     state.ServerID,
		OriginRX:     state.RX,
		OriginRY:     state.RY,
		BattleKind:   kind,
		TargetObjID:  objID,
		CenterX:      defTr.CurX100 / 100,
		CenterY:      defTr.CurY100 / 100,
		Participants: []*battleactor.BattleParticipant{slgRegionManager.troopToBattleParticipant(atkTr, 1), slgRegionManager.troopToBattleParticipant(defTr, 2)},
	})
}

/*
功能: handleBattleFinishedInRegion 在 Region 内处理战毕回写，更新部队兵力、野怪刷新、城池燃烧与归城
*/
func (slgRegionManager *SlgRegionManager) handleBattleFinishedInRegion(state *regionactor.SlgRegionActorState, res *battlemgr.BattleFinishResult) {
	if res.TargetObjID > 0 && state.ObjBattleID[res.TargetObjID] == res.BattleID {
		delete(state.ObjBattleID, res.TargetObjID)
	}
	obj := state.ObjMap[res.TargetObjID]

	// 结算静态目标归属与销毁
	if obj != nil {
		if res.WinnerSide == 1 {
			switch obj.ObjType {
			case 6, 7: // 野怪 / 巨龙 Boss 被击杀，销毁
				slgRegionManager.removeObjFromState(state, obj.ObjID)
			case 1: // 攻城胜利：点燃城墙 + 扣耐久 + 掠夺非保护资源
				obj.WallHP -= 2500
				if obj.WallHP < 0 {
					obj.WallHP = 0
				}
				obj.BurnEndMs = clock.NowMillis() + 30*60*1000
				state.DirtyObjIDs[obj.ObjID] = true
				if obj.OwnerPlayerID > 0 {
					lootReq := map[int32]int64{1001: 15000, 1002: 15000, 1003: 8000, 1004: 5000}
					if ans, err := slgRegionManager.playerService.RequestCityAttacked(obj.OwnerPlayerID, &rpcpb.PlayerCityAttackedAsk{
						WallDamage:  2500,
						BurnEndMs:   obj.BurnEndMs,
						LootRequest: lootReq,
						WallBroken:  obj.WallHP == 0,
					}); err == nil && ans != nil {
						for _, u := range res.Units {
							if u.Side == 1 && !u.IsStaticObj {
								if tr := state.TroopMap[u.UnitEntityID]; tr != nil {
									if tr.RewardItems == nil {
										tr.RewardItems = make(map[int32]int64)
									}
									for itemID, amt := range ans.GetActualLoot() {
										tr.RewardItems[itemID] += amt
									}
									break
								}
							}
						}
					}
				}
				cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, obj.X, obj.Y)
				slgRegionManager.broadcastObjEnter(state, cx, cy, obj)
			case 8, 9, 10, 11, 12: // 占领关隘/圣坛/联盟旗帜要塞/帝国王座！
				for _, u := range res.Units {
					if u.Side == 1 && !u.IsStaticObj {
						if tr := state.TroopMap[u.UnitEntityID]; tr != nil {
							obj.OwnerPlayerID = tr.OwnerPlayerID
							obj.OwnerName = tr.OwnerName
							obj.AllianceID = tr.AllianceID
							obj.AllianceTag = tr.AllianceTag
							obj.AllianceName = tr.AllianceTag
							obj.HomeSectorID = tr.HomeSectorID
							obj.OccupyStartMs = clock.NowMillis()
							obj.MonsterTroops = obj.MonsterMaxTroops
							state.DirtyObjIDs[obj.ObjID] = true
							cx, cy := slgRegionManager.regionCellOf(state.RX, state.RY, obj.X, obj.Y)
							slgRegionManager.broadcastObjEnter(state, cx, cy, obj)
							break
						}
					}
				}
			}
		} else {
			for _, u := range res.Units {
				if u.IsStaticObj && u.UnitEntityID == obj.ObjID {
					obj.MonsterTroops = u.RemainTroops
					state.DirtyObjIDs[obj.ObjID] = true
				}
			}
		}
	}

	// 回写所有参战部队伤亡、奖励并触发返城
	for _, u := range res.Units {
		if u.IsStaticObj {
			continue
		}
		delete(state.TroopBattleID, u.UnitEntityID)
		tr := state.TroopMap[u.UnitEntityID]
		if tr == nil {
			continue
		}
		tr.Units = u.SurvivedUnits
		if tr.WoundedUnits == nil {
			tr.WoundedUnits = make(map[int32]int32)
		}
		for uid, c := range u.WoundedUnits {
			tr.WoundedUnits[uid] += c
		}
		tr.HeroExpGain += u.HeroExpGain
		tr.KillsGain += u.KillsGain
		if res.WinnerSide == u.Side && res.RewardItemID > 0 && res.RewardItemCount > 0 {
			if tr.RewardItems == nil {
				tr.RewardItems = make(map[int32]int64)
			}
			tr.RewardItems[res.RewardItemID] += res.RewardItemCount
		}
		slgRegionManager.startReturnHome(state, tr)
	}
}

/*
功能: creditTroopBackHome 将归城部队兵力、重伤兵与携带战利品异步回写至所属 PlayerActor
*/
func (slgRegionManager *SlgRegionManager) creditTroopBackHome(tr *db.DbSlgTroop) {
	if tr.OwnerPlayerID <= 0 {
		return
	}
	var kvkScore int64
	if slgRegionManager.appConfig != nil && slgRegionManager.appConfig.Node.IsKvkMode() && tr.KillsGain > 0 {
		kvkScore = tr.KillsGain * 10
	}
	slgRegionManager.playerService.PostMarchReturn(tr.OwnerPlayerID, &rpcpb.PlayerMarchReturnAsk{
		TroopId:        tr.TroopID,
		HeroIds:        tr.HeroIDs,
		SurvivedTroops: tr.Units,
		WoundedTroops:  tr.WoundedUnits,
		RewardItems:    tr.RewardItems,
		HeroExpGain:    tr.HeroExpGain,
		KillsGain:      tr.KillsGain,
		KvkScoreGain:   kvkScore,
	})
}

/*
功能: syncMarchLineAcrossRegions 维度二 AOI：将行军折线通过 DDA 光栅化异步同步给所有途径 Region 的 20×20 桶
*/
func (slgRegionManager *SlgRegionManager) syncMarchLineAcrossRegions(serverID int32, tr *db.DbSlgTroop, remove bool) {
	cells := worldmodel.RasterizeLineCells(tr.Waypoints, worldmodel.DefaultMapSize, worldmodel.DefaultRegionSize, worldmodel.DefaultAoiCell)
	byRegion := make(map[[2]int32][][2]int32)
	for _, c := range cells {
		rk := [2]int32{c.RX, c.RY}
		byRegion[rk] = append(byRegion[rk], [2]int32{c.CellX, c.CellY})
	}
	var lineRaw []byte
	if !remove {
		wps := make([]*clientpb.TilePos, 0, len(tr.Waypoints))
		for _, wp := range tr.Waypoints {
			wps = append(wps, &clientpb.TilePos{X: wp.X, Y: wp.Y})
		}
		style := int32(1)
		switch clientpb.SlgMarchType(tr.MarchType) {
		case clientpb.SlgMarchType_SLG_MARCH_RALLY_START, clientpb.SlgMarchType_SLG_MARCH_RALLY_JOIN:
			style = 3
		case clientpb.SlgMarchType_SLG_MARCH_ALLIANCE_TRADE:
			style = 4
		case clientpb.SlgMarchType_SLG_MARCH_SCOUT:
			style = 5
		case clientpb.SlgMarchType_SLG_MARCH_MONSTER_SIEGE, clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY:
			style = 6
		}
		lineRaw, _ = proto.Marshal(&clientpb.SlgMarchLine{
			TroopId:       tr.TroopID,
			OwnerPlayerId: tr.OwnerPlayerID,
			AllianceId:    tr.AllianceID,
			MarchType:     clientpb.SlgMarchType(tr.MarchType),
			LineStyle:     style,
			DepartTimeMs:  tr.DepartTimeMs,
			ArriveTimeMs:  tr.ArriveTimeMs,
			Waypoints:     wps,
		})
	}
	for rk, cellCoords := range byRegion {
		payload, _ := json.Marshal(map[string]any{
			"remove":  remove,
			"troopId": tr.TroopID,
			"cells":   cellCoords,
			"lineRaw": lineRaw,
		})
		_ = slgRegionManager.actorManager.PostProto(
			regionactor.SlgRegionActorID{ServerID: serverID, RX: rk[0], RY: rk[1]},
			&rpcpb.SlgRegionOpAsk{OpType: RegionOpLineSync, Payload: payload},
		)
	}
}

/*
功能: pushDeltaToCellWatchers 向指定 AOI 桶及周边九宫格在线订阅玩家批量推送增量事件
*/
func (slgRegionManager *SlgRegionManager) pushDeltaToCellWatchers(state *regionactor.SlgRegionActorState, cell *regionactor.SlgAoiCell, delta *clientpb.SlgMapDeltaPush) {
	if len(cell.Watchers) == 0 || slgRegionManager.playerService == nil {
		return
	}
	raw, err := proto.Marshal(delta)
	if err != nil {
		return
	}
	for pid := range cell.Watchers {
		slgRegionManager.playerService.PushRawToPlayer(pid, int32(clientpb.MsgId_SLG_MAP_DELTA_PUSH), raw)
	}
}

/*
功能: broadcastObjEnter 向相邻 AOI 桶内全部在线观察者广播地图实体出现增量推送
*/
func (slgRegionManager *SlgRegionManager) broadcastObjEnter(state *regionactor.SlgRegionActorState, cx, cy int32, obj *db.DbSlgMapObj) {
	slgRegionManager.pushDeltaToCellWatchers(state, state.AoiCells[cx][cy], &clientpb.SlgMapDeltaPush{
		ServerId:     state.ServerID,
		EnterObjs:    []*clientpb.SlgMapObjBrief{slgRegionManager.slgRegionProtoManager.ToObjBriefProto(state, obj)},
		ServerTimeMs: clock.NowMillis(),
	})
}

/*
功能: broadcastObjLeave 向相邻 AOI 桶内全部在线观察者广播地图实体消失增量推送
*/
func (slgRegionManager *SlgRegionManager) broadcastObjLeave(state *regionactor.SlgRegionActorState, cx, cy int32, objID int64) {
	slgRegionManager.pushDeltaToCellWatchers(state, state.AoiCells[cx][cy], &clientpb.SlgMapDeltaPush{
		ServerId:     state.ServerID,
		LeaveObjIds:  []int64{objID},
		ServerTimeMs: clock.NowMillis(),
	})
}

/*
功能: broadcastTroopEnter 向相邻 AOI 桶内全部在线观察者广播部队进入或状态更新推送
*/
func (slgRegionManager *SlgRegionManager) broadcastTroopEnter(state *regionactor.SlgRegionActorState, cx, cy int32, tr *db.DbSlgTroop) {
	slgRegionManager.pushDeltaToCellWatchers(state, state.AoiCells[cx][cy], &clientpb.SlgMapDeltaPush{
		ServerId:     state.ServerID,
		EnterTroops:  []*clientpb.SlgTroopBrief{slgRegionManager.slgRegionProtoManager.ToTroopBriefProto(state, tr)},
		ServerTimeMs: clock.NowMillis(),
	})
}

/*
功能: broadcastTroopLeave 向相邻 AOI 桶内全部在线观察者广播部队离开或消失推送
*/
func (slgRegionManager *SlgRegionManager) broadcastTroopLeave(state *regionactor.SlgRegionActorState, cx, cy int32, troopID int64) {
	slgRegionManager.pushDeltaToCellWatchers(state, state.AoiCells[cx][cy], &clientpb.SlgMapDeltaPush{
		ServerId:      state.ServerID,
		LeaveTroopIds: []int64{troopID},
		ServerTimeMs:  clock.NowMillis(),
	})
}

/*
功能: collectCellAndNeighborWatchers 收集指定 AOI 桶及其周边九宫格内全部在线订阅玩家 ID
*/
func (slgRegionManager *SlgRegionManager) collectCellAndNeighborWatchers(state *regionactor.SlgRegionActorState, cx, cy int32) map[int64]bool {
	out := make(map[int64]bool)
	for dx := int32(-1); dx <= 1; dx++ {
		for dy := int32(-1); dy <= 1; dy++ {
			nx, ny := cx+dx, cy+dy
			if nx >= 0 && nx < 5 && ny >= 0 && ny < 5 {
				for pid := range state.AoiCells[nx][ny].Watchers {
					out[pid] = true
				}
			}
		}
	}
	return out
}

/*
功能: BuildTroopForRallyLaunch 从集结发车载荷构建大军部队对象（供 SlgRegionService.PostLaunchRallyArmy 使用）
*/
func BuildTroopForRallyLaunch(l rallymgr.RallyLaunchPayload, troopID int64) *db.DbSlgTroop {
	tm := worldmodel.SharedTerrainMap()
	wps := worldmodel.FindPath(tm, l.StartX, l.StartY, l.TargetX, l.TargetY, false)
	nowMs := clock.NowMillis()
	speed := 2.4
	dist := worldmodel.PathLengthTiles(wps)
	rx, ry := tm.RegionOf(l.StartX, l.StartY)
	return &db.DbSlgTroop{
		TroopID:              troopID,
		OwnerPlayerID:        l.LeaderPlayerID,
		OwnerName:            fmt.Sprintf("[%s]%s(集结大军)", l.AllianceTag, l.LeaderName),
		AllianceID:           l.AllianceID,
		AllianceTag:          l.AllianceTag,
		HomeSectorID:         l.HomeSectorID,
		HomeCityX:            l.StartX,
		HomeCityY:            l.StartY,
		RegionX:              rx,
		RegionY:              ry,
		MarchType:            int32(clientpb.SlgMarchType_SLG_MARCH_RALLY_START),
		State:                int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING),
		PrimaryUnitClass:     1,
		HeroIDs:              l.HeroIDs,
		Units:                regionutil.CloneInt32Map(l.MergedUnits),
		InitialUnits:         regionutil.CloneInt32Map(l.MergedUnits),
		CurX100:              l.StartX * 100,
		CurY100:              l.StartY * 100,
		TargetX:              l.TargetX,
		TargetY:              l.TargetY,
		TargetObjID:          l.TargetObjID,
		TargetTroopID:        l.TargetTroopID,
		RallyID:              l.RallyID,
		AttackRangeX100:      150,
		MoveSpeedTilesPerSec: speed,
		Waypoints:            wps,
		DepartTimeMs:         nowMs,
		ArriveTimeMs:         nowMs + int64(math.Max(1000, dist/speed*1000)),
		LastTickMs:           nowMs,
		LoadCap:              int64(regionutil.SumUnits(l.MergedUnits)) * 20,
		AttrSnapshot:         l.AttrSnapshot,
	}
}

// unused guard for xls import
var _ *xls.SlgMapObjConfig
