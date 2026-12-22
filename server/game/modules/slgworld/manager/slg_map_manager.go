package manager

import (
	"math"
	"math/rand/v2"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
	mapactor "simplegoactor/server/game/modules/slgworld/actor"
	"simplegoactor/server/game/modules/slgworld/model"
	maputil "simplegoactor/server/game/modules/slgworld/util"
)

/*
单一 SlgMapActor 大地图静态实体、主城落位/迁城/强飞、30×30 纯内存九宫格 AOI 与脏集持久化管理器
*/
type SlgMapManager struct {
	appConfig            *config.AppConfig     `inject:""` //读取当前游戏服业务服号与运行模式（normal/kvk）
	idService            *id.IDService         `inject:""` //生成全局唯一的大地图静态实体 ID
	playerService        *player.PlayerService `inject:""` //向在线玩家实时推送视口快照、增量 Delta 与宏观沙盘
	slgMapProtoManager   *SlgMapProtoManager   `inject:""` //将静态实体、部队与宏观沙盘状态组装为客户端 Protobuf 视图
	slgMapPersistManager *SlgMapPersistManager `inject:""` //执行 LF 风格纯内存主键合并、I/D 零写抵消与错峰分页 BulkWrite 落盘
}

/*
功能: aoiCellOf 将大地图全局瓦片坐标 (x, y) 换算为 30×30 纯内存 AOI 桶索引 (cx, cy)
*/
func (slgMapManager *SlgMapManager) aoiCellOf(x, y int32) (int32, int32) {
	// 1. 按单个 AOI 桶边长整除换算初步桶索引
	cx := x / model.DefaultAoiCell
	cy := y / model.DefaultAoiCell
	// 2. 将越界坐标钳制到合法的 [0, DefaultAoiGrid-1] 区间
	if cx < 0 {
		cx = 0
	}
	if cx >= model.DefaultAoiGrid {
		cx = model.DefaultAoiGrid - 1
	}
	if cy < 0 {
		cy = 0
	}
	if cy >= model.DefaultAoiGrid {
		cy = model.DefaultAoiGrid - 1
	}
	return cx, cy
}

/*
功能: ensureMapInitialized 确保单一 SlgMapActor 在处理任意业务消息前已完成启动恢复与野外生态初始化
*/
func (slgMapManager *SlgMapManager) ensureMapInitialized(slgMapActor *mapactor.SlgMapActor) *mapactor.SlgMapActorState {
	if slgMapActor.State == nil {
		slgMapActor.State = &mapactor.SlgMapActorState{}
	}
	if !slgMapActor.State.Initialized {
		_, _ = slgMapManager.HandleInitMap(slgMapActor, &rpcpb.SlgMapInitAsk{})
	}
	return slgMapActor.State
}

/*
功能: HandleInitMap 初始化全服唯一 600×600 大地图（恢复持久化实体与部队 -> 放置战略据点 -> 按 36 生态区补刷野外矿点/野怪/Boss/遗迹）
*/
func (slgMapManager *SlgMapManager) HandleInitMap(
	slgMapActor *mapactor.SlgMapActor,
	_ *rpcpb.SlgMapInitAsk,
) (*rpcpb.SlgMapInitAnswer, error) {
	// 1. 初始化全图内存索引表与 30×30 纯内存九宫格 AOI 桶
	if slgMapActor.State == nil {
		slgMapActor.State = &mapactor.SlgMapActorState{}
	}
	state := slgMapActor.State
	if state.Initialized {
		return &rpcpb.SlgMapInitAnswer{Ok: true}, nil
	}
	state.Initialized = true
	state.ServerID = slgMapManager.appConfig.Node.EffectiveServerID()
	state.Tile2ObjID = make(map[int64]int64)
	state.ObjMap = make(map[int64]*db.DbSlgMapObj)
	state.Player2CityObjID = make(map[int64]int64)
	state.ObjGatherTroop = make(map[int64]int64)
	state.ObjBattleID = make(map[int64]int64)
	state.TroopMap = make(map[int64]*db.DbSlgTroop)
	state.TroopBattleID = make(map[int64]int64)
	state.PassingLines = make(map[int64]*clientpb.SlgMarchLine)
	state.LineCells = make(map[int64][][2]int32)
	state.WatcherCells = make(map[int64]map[[2]int32]bool)
	state.MacroWatchers = make(map[int64]bool)
	state.DirtyObjIDs = make(map[int64]bool)
	state.DeletedObjIDs = make(map[int64]bool)
	state.DirtyTroopIDs = make(map[int64]bool)
	state.DeletedTroopIDs = make(map[int64]bool)
	for cx := 0; cx < model.DefaultAoiGrid; cx++ {
		for cy := 0; cy < model.DefaultAoiGrid; cy++ {
			state.AoiCells[cx][cy] = model.NewSlgAoiCell()
		}
	}

	// 2. 从本服独占库恢复全部已持久化地图实体与在外部队（重启零丢失）
	if mongo.Db.DbSlgMapObj != nil {
		docs, err := mongo.Db.DbSlgMapObj.FindMany(mongo.All[db.DbSlgMapObj](), mongo.NoSort[db.DbSlgMapObj](), 20000)
		if err == nil {
			for _, obj := range docs {
				slgMapManager.AddObjToState(state, obj, false)
			}
		}
	}
	if mongo.Db.DbSlgTroop != nil {
		troops, err := mongo.Db.DbSlgTroop.FindMany(mongo.All[db.DbSlgTroop](), mongo.NoSort[db.DbSlgTroop](), 10000)
		if err == nil {
			for _, troop := range troops {
				slgMapManager.AddTroopToState(state, troop, false)
			}
		}
	}

	// 3. 放置固定战略据点（帝国王座/石桥关隘/圣坛）
	terrainMap := model.SharedTerrainMap()
	for _, sp := range terrainMap.Strategics {
		if slgMapManager.hasObjTypeAt(state, sp.X, sp.Y, sp.ObjType) {
			continue
		}
		objID, err := slgMapManager.idService.NextMapObjID()
		if err != nil {
			continue
		}
		cfg := config.Tables().TbSlgMapObjConfig.Get(sp.ConfigID)
		troops := int32(2500)
		atk := int32(180)
		def := int32(160)
		if cfg != nil && cfg.MonsterTroops > 0 {
			troops = cfg.MonsterTroops
			atk = cfg.MonsterAtk
			def = cfg.MonsterDef
		}
		rx, ry := terrainMap.RegionOf(sp.X, sp.Y)
		obj := &db.DbSlgMapObj{
			ObjID:            objID,
			ObjType:          sp.ObjType,
			ConfigID:         sp.ConfigID,
			RegionX:          rx,
			RegionY:          ry,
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
		slgMapManager.AddObjToState(state, obj, true)
	}

	// 4. 按 36 个 100×100 生态区配额补刷野外资源田、野怪、精英巨龙 Boss 与远古遗迹
	for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
		for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
			slgMapManager.SeedWildObjectsInZone(state, rx, ry)
		}
	}
	return &rpcpb.SlgMapInitAnswer{Ok: true}, nil
}

/*
功能: hasObjTypeAt 判断指定坐标格上是否已存在指定类型的静态对象
*/
func (slgMapManager *SlgMapManager) hasObjTypeAt(state *mapactor.SlgMapActorState, x, y, objType int32) bool {
	if objID, ok := state.Tile2ObjID[maputil.TileKey(x, y)]; ok {
		if obj := state.ObjMap[objID]; obj != nil && obj.ObjType == objType {
			return true
		}
	}
	return false
}

/*
功能: SeedWildObjectsInZone 按生态带配额在指定 100×100 生态区补刷资源矿点、野怪、Boss 与遗迹（启服初始化与定时时间片轮巡共用）
*/
func (slgMapManager *SlgMapManager) SeedWildObjectsInZone(state *mapactor.SlgMapActorState, zoneRX, zoneRY int32) {
	// 1. 定位目标 100×100 生态区边界并统计当前各配置 ID 的已存在实体数量
	terrainMap := model.SharedTerrainMap()
	baseX := zoneRX * model.DefaultRegionSize
	baseY := zoneRY * model.DefaultRegionSize
	rng := rand.New(rand.NewPCG(uint64(state.ServerID*100+zoneRX*10+zoneRY+1), uint64(0x5160beef+clock.NowMillis()/60000)))

	countByCfg := make(map[int32]int32)
	for _, obj := range state.ObjMap {
		if obj.ConfigID > 0 && obj.X >= baseX && obj.X < baseX+model.DefaultRegionSize && obj.Y >= baseY && obj.Y < baseY+model.DefaultRegionSize {
			countByCfg[obj.ConfigID]++
		}
	}

	// 2. 遍历野外配置表，按区配额缺口随机抽点校验生态带与空地占地后补刷入图
	for _, cfg := range config.Tables().TbSlgMapObjConfig.GetDataList() {
		if cfg.SpawnQuotaPerRegion <= 0 {
			continue
		}
		if !maputil.IsWildSpawnObjType(int32(cfg.ObjType)) {
			continue
		}
		quota := cfg.SpawnQuotaPerRegion
		if quota > 3 {
			quota = 3
		}
		need := quota - countByCfg[cfg.ConfigId]
		for i := int32(0); i < need; i++ {
			for attempt := 0; attempt < 12; attempt++ {
				x := baseX + int32(rng.IntN(int(model.DefaultRegionSize-4))) + 2
				y := baseY + int32(rng.IntN(int(model.DefaultRegionSize-4))) + 2
				zone := terrainMap.ZoneOf(x, y)
				if zone < cfg.ZoneMin || zone > cfg.ZoneMax {
					continue
				}
				fp := cfg.Footprint
				if fp <= 0 {
					fp = 1
				}
				if !slgMapManager.CanPlaceFootprint(state, x, y, fp) {
					continue
				}
				objID, err := slgMapManager.idService.NextMapObjID()
				if err != nil {
					break
				}
				obj := &db.DbSlgMapObj{
					ObjID:                objID,
					ObjType:              int32(cfg.ObjType),
					ConfigID:             cfg.ConfigId,
					RegionX:              zoneRX,
					RegionY:              zoneRY,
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
				slgMapManager.AddObjToState(state, obj, true)
				break
			}
		}
	}
}

/*
功能: CanPlaceFootprint 校验大地图全局坐标 (x, y) 及其占地矩形范围内是否可通行且未被占用
*/
func (slgMapManager *SlgMapManager) CanPlaceFootprint(state *mapactor.SlgMapActorState, x, y, footprint int32) bool {
	// 1. 校验目标矩形范围在静态地形图上全部可通行
	terrainMap := model.SharedTerrainMap()
	if !terrainMap.IsFootprintPassable(x, y, footprint) {
		return false
	}
	// 2. 逐格校验边界范围且未被任何已有静态地图实体占用
	for dy := int32(0); dy < footprint; dy++ {
		for dx := int32(0); dx < footprint; dx++ {
			tx, ty := x+dx, y+dy
			if tx < 0 || ty < 0 || tx >= model.DefaultMapSize || ty >= model.DefaultMapSize {
				return false
			}
			if _, occupied := state.Tile2ObjID[maputil.TileKey(tx, ty)]; occupied {
				return false
			}
		}
	}
	return true
}

/*
功能: AddObjToState 将静态地图实体加入全图权威索引表、瓦片占位表与 30×30 AOI 空间桶
*/
func (slgMapManager *SlgMapManager) AddObjToState(state *mapactor.SlgMapActorState, obj *db.DbSlgMapObj, markDirty bool) {
	// 1. 规范占地尺寸并登记实体总表、玩家主城索引及多格瓦片占位表
	fp := obj.Footprint
	if fp <= 0 {
		fp = 1
	}
	obj.Footprint = fp
	state.ObjMap[obj.ObjID] = obj
	if maputil.IsCityObjType(obj.ObjType) && obj.OwnerPlayerID > 0 {
		state.Player2CityObjID[obj.OwnerPlayerID] = obj.ObjID
	}
	for dy := int32(0); dy < fp; dy++ {
		for dx := int32(0); dx < fp; dx++ {
			state.Tile2ObjID[maputil.TileKey(obj.X+dx, obj.Y+dy)] = obj.ObjID
		}
	}
	// 2. 挂入对应 30×30 AOI 空间桶，并按需投递新增记录至异步持久化缓冲区
	cx, cy := slgMapManager.aoiCellOf(obj.X, obj.Y)
	state.AoiCells[cx][cy].ObjIDs[obj.ObjID] = true
	if markDirty {
		delete(state.DirtyObjIDs, obj.ObjID)
		delete(state.DeletedObjIDs, obj.ObjID)
		if slgMapManager.slgMapPersistManager != nil {
			slgMapManager.slgMapPersistManager.RecordObjInsert(obj, false)
		}
	}
}

/*
功能: RemoveObjFromState 从全图内存表、瓦片占位索引与 AOI 空间桶摘除静态地图实体并广播离开
*/
func (slgMapManager *SlgMapManager) RemoveObjFromState(state *mapactor.SlgMapActorState, objID int64) *db.DbSlgMapObj {
	// 1. 校验实体存在并清理其瓦片占位、AOI 桶、主城/采集/战局全部内存索引
	obj, ok := state.ObjMap[objID]
	if !ok {
		return nil
	}
	for dy := int32(0); dy < obj.Footprint; dy++ {
		for dx := int32(0); dx < obj.Footprint; dx++ {
			delete(state.Tile2ObjID, maputil.TileKey(obj.X+dx, obj.Y+dy))
		}
	}
	cx, cy := slgMapManager.aoiCellOf(obj.X, obj.Y)
	delete(state.AoiCells[cx][cy].ObjIDs, objID)
	delete(state.ObjMap, objID)
	if maputil.IsCityObjType(obj.ObjType) && state.Player2CityObjID[obj.OwnerPlayerID] == objID {
		delete(state.Player2CityObjID, obj.OwnerPlayerID)
	}
	delete(state.ObjGatherTroop, objID)
	delete(state.ObjBattleID, objID)
	// 2. 登记异步删除持久化并向所在 AOI 桶广播实体离开增量
	delete(state.DirtyObjIDs, objID)
	delete(state.DeletedObjIDs, objID)
	if slgMapManager.slgMapPersistManager != nil {
		slgMapManager.slgMapPersistManager.RecordObjDelete(objID, false)
	}
	slgMapManager.BroadcastObjLeave(state, cx, cy, objID)
	return obj
}

/*
功能: AddTroopToState 将在外部队加入全图权威索引表与对应 30×30 AOI 空间桶
*/
func (slgMapManager *SlgMapManager) AddTroopToState(state *mapactor.SlgMapActorState, troop *db.DbSlgTroop, markDirty bool) {
	state.TroopMap[troop.TroopID] = troop
	cx, cy := slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
	state.AoiCells[cx][cy].TroopIDs[troop.TroopID] = true
	if markDirty {
		delete(state.DirtyTroopIDs, troop.TroopID)
		delete(state.DeletedTroopIDs, troop.TroopID)
		if slgMapManager.slgMapPersistManager != nil {
			slgMapManager.slgMapPersistManager.RecordTroopInsert(troop)
		}
	}
}

/*
功能: RemoveTroopFromState 从全图权威索引表与 AOI 桶摘除指定部队并广播离开
*/
func (slgMapManager *SlgMapManager) RemoveTroopFromState(state *mapactor.SlgMapActorState, troopID int64, markDeleted bool) *db.DbSlgTroop {
	// 1. 校验部队存在、取消关联敌袭告警并清理 AOI 桶、部队表、战局与采集占位索引
	troop, ok := state.TroopMap[troopID]
	if !ok {
		return nil
	}
	slgMapManager.ClearTroopAttackWarning(state, troop)
	cx, cy := slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
	delete(state.AoiCells[cx][cy].TroopIDs, troopID)
	delete(state.TroopMap, troopID)
	delete(state.TroopBattleID, troopID)
	if troop.TargetObjID > 0 && state.ObjGatherTroop[troop.TargetObjID] == troopID {
		delete(state.ObjGatherTroop, troop.TargetObjID)
	}
	// 2. 按需登记异步删除持久化并向所在 AOI 桶广播部队离开增量
	if markDeleted {
		delete(state.DirtyTroopIDs, troopID)
		delete(state.DeletedTroopIDs, troopID)
		if slgMapManager.slgMapPersistManager != nil {
			slgMapManager.slgMapPersistManager.RecordTroopDelete(troopID)
		}
	}
	slgMapManager.BroadcastTroopLeave(state, cx, cy, troopID)
	return troop
}

/*
功能: candidateSpawnZones 按区服模式与归属本服 ID 返回候选安全区生态块列表（KvK 5 阵营均匀落位战场外环）
*/
func (slgMapManager *SlgMapManager) candidateSpawnZones(homeSectorID int32) [][2]int32 {
	// 1. KvK 跨服战场模式下按归属本服阵营分配对应的外环区块列表
	if slgMapManager.appConfig != nil && slgMapManager.appConfig.Node.IsKvkMode() {
		switch homeSectorID {
		case maputil.KvkHomeSectorNorthWest:
			return [][2]int32{{0, 2}, {0, 3}, {0, 1}, {1, 2}}
		case maputil.KvkHomeSectorEast:
			return [][2]int32{{5, 2}, {5, 3}, {5, 1}, {4, 2}}
		case maputil.KvkHomeSectorNorth:
			return [][2]int32{{2, 0}, {3, 0}, {1, 0}, {2, 1}}
		case maputil.KvkHomeSectorSouth:
			return [][2]int32{{2, 5}, {3, 5}, {4, 5}, {3, 4}}
		default:
			return [][2]int32{{0, 0}, {5, 0}, {0, 5}, {5, 5}}
		}
	}
	// 2. 常规服模式下返回全图四周外环安全区区块集合
	return [][2]int32{
		{0, 0}, {5, 0}, {0, 5}, {5, 5},
		{1, 0}, {4, 0}, {0, 1}, {5, 1},
		{0, 4}, {5, 4}, {1, 5}, {4, 5},
	}
}

/*
功能: findRandomCitySpot 在候选外环安全区寻找合法 2×2 空地（支持强制远离指定坐标 minDistTiles，用于城防归零打飞）
*/
func (slgMapManager *SlgMapManager) findRandomCitySpot(
	state *mapactor.SlgMapActorState,
	homeSectorID int32,
	seed int64,
	avoidX, avoidY int32,
	minDistTiles float64,
) (int32, int32, bool) {
	// 1. 获取候选外环安全区列表并根据种子确定轮巡起点与伪随机源
	candidates := slgMapManager.candidateSpawnZones(homeSectorID)
	startIdx := int((seed & 0x7fffffff) % int64(len(candidates)))
	rng := rand.New(rand.NewPCG(uint64(clock.NowMillis()+seed), 0xc1710f17))
	// 2. 逐区随机抽样坐标，满足最小避让距离且 2×2 空地可落位时立即返回
	for i := 0; i < len(candidates); i++ {
		zone := candidates[(startIdx+i)%len(candidates)]
		baseX := zone[0] * model.DefaultRegionSize
		baseY := zone[1] * model.DefaultRegionSize
		for attempt := 0; attempt < 120; attempt++ {
			x := baseX + int32(rng.IntN(int(model.DefaultRegionSize-8))) + 4
			y := baseY + int32(rng.IntN(int(model.DefaultRegionSize-8))) + 4
			if minDistTiles > 0 && math.Hypot(float64(x-avoidX), float64(y-avoidY)) < minDistTiles {
				continue
			}
			if slgMapManager.CanPlaceFootprint(state, x, y, 2) {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

/*
功能: HandleEnsureMapCity 幂等确保玩家在当前大地图拥有唯一主城（防孤儿无城、防双城）
*/
func (slgMapManager *SlgMapManager) HandleEnsureMapCity(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapEnsureCityAsk,
) (*rpcpb.SlgMapEnsureCityAnswer, error) {
	// 1. 幂等校验：若玩家已有主城则直接返回现有权威坐标
	state := slgMapManager.ensureMapInitialized(slgMapActor)
	if existingID, ok := state.Player2CityObjID[ask.GetPlayerId()]; ok {
		if existing := state.ObjMap[existingID]; existing != nil {
			return &rpcpb.SlgMapEnsureCityAnswer{
				Ok:        true,
				CityObjId: existing.ObjID,
				X:         existing.X,
				Y:         existing.Y,
			}, nil
		}
	}

	// 2. 在候选外环安全区寻找合法 2×2 空地
	placeX, placeY, found := slgMapManager.findRandomCitySpot(state, ask.GetHomeSectorId(), ask.GetPlayerId(), 0, 0, 0)
	if !found {
		return &rpcpb.SlgMapEnsureCityAnswer{Ok: false}, nil
	}

	// 3. 构造主城实体文档、立即落库并向所在 AOI 桶广播建城事件
	objID := ask.GetExistingObj()
	if objID <= 0 {
		var err error
		objID, err = slgMapManager.idService.NextMapObjID()
		if err != nil {
			return &rpcpb.SlgMapEnsureCityAnswer{Ok: false}, nil
		}
	}
	rx, ry := model.SharedTerrainMap().RegionOf(placeX, placeY)
	cityObj := &db.DbSlgMapObj{
		ObjID:         objID,
		ObjType:       int32(clientpb.SlgMapObjType_SLG_MAP_OBJ_CITY),
		ConfigID:      1,
		RegionX:       rx,
		RegionY:       ry,
		X:             placeX,
		Y:             placeY,
		Footprint:     maputil.CityDefaultFootprint,
		Level:         ask.GetCastleLevel(),
		Name:          ask.GetNickname() + "的城堡",
		OwnerPlayerID: ask.GetPlayerId(),
		OwnerName:     ask.GetNickname(),
		AllianceID:    ask.GetAllianceId(),
		AllianceTag:   ask.GetAllianceTag(),
		HomeSectorID:  ask.GetHomeSectorId(),
		WallHP:        maputil.CityDefaultMaxWallHP,
		MaxWallHP:     maputil.CityDefaultMaxWallHP,
		Power:         ask.GetPower(),
		UpdatedAt:     clock.NowMillis(),
	}
	slgMapManager.AddObjToState(state, cityObj, false)
	if slgMapManager.slgMapPersistManager != nil {
		slgMapManager.slgMapPersistManager.RecordObjInsert(cityObj, true)
	}
	cx, cy := slgMapManager.aoiCellOf(placeX, placeY)
	slgMapManager.BroadcastObjEnter(state, cx, cy, cityObj)
	return &rpcpb.SlgMapEnsureCityAnswer{
		Ok:        true,
		CityObjId: cityObj.ObjID,
		X:         placeX,
		Y:         placeY,
	}, nil
}

/*
功能: HandleRemoveMapCity 迁服或 KvK 返乡摘除主城（可选二次校验全图无外出行军）
*/
func (slgMapManager *SlgMapManager) HandleRemoveMapCity(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapRemoveCityAsk,
) (*rpcpb.SlgMapRemoveCityAnswer, error) {
	// 1. 按需二次校验全图无外出行军，再定位待摘除的主城实体 ID
	state := slgMapManager.ensureMapInitialized(slgMapActor)
	if ask.GetCheckMarch() && slgMapManager.countPlayerTroops(state, ask.GetPlayerId()) > 0 {
		return &rpcpb.SlgMapRemoveCityAnswer{
			Ok:        false,
			ErrorCode: int32(clientpb.ErrorCode_SLG_MIGRATE_HAS_ACTIVE_MARCH),
		}, nil
	}
	cityObjID := ask.GetCityObjId()
	if cityObjID <= 0 {
		cityObjID = state.Player2CityObjID[ask.GetPlayerId()]
	}
	if cityObjID <= 0 {
		return &rpcpb.SlgMapRemoveCityAnswer{Ok: true}, nil
	}
	// 2. 从全图状态与 AOI 桶摘除主城并触发异步删除立即落盘
	removed := slgMapManager.RemoveObjFromState(state, cityObjID)
	if removed != nil && slgMapManager.slgMapPersistManager != nil {
		slgMapManager.slgMapPersistManager.RecordObjDelete(cityObjID, true)
	}
	return &rpcpb.SlgMapRemoveCityAnswer{Ok: true}, nil
}

/*
功能: HandleSetMapCityShadow 设置或解除本服主城跨服免战虚影（CROSS_WAR_SHADOW）
*/
func (slgMapManager *SlgMapManager) HandleSetMapCityShadow(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapSetShadowAsk,
) (*rpcpb.SlgMapSetShadowAnswer, error) {
	// 1. 定位玩家主城实体并更新跨服虚影保护标记与时间戳
	state := slgMapManager.ensureMapInitialized(slgMapActor)
	cityObjID := state.Player2CityObjID[ask.GetPlayerId()]
	if cityObj := state.ObjMap[cityObjID]; cityObj != nil {
		cityObj.CrossShadow = ask.GetCrossShadow()
		cityObj.UpdatedAt = clock.NowMillis()
		// 2. 投递持久化更新并向所在 AOI 桶广播主城最新外观状态
		if slgMapManager.slgMapPersistManager != nil {
			slgMapManager.slgMapPersistManager.RecordObjUpdate(cityObj, true)
		}
		cx, cy := slgMapManager.aoiCellOf(cityObj.X, cityObj.Y)
		slgMapManager.BroadcastObjEnter(state, cx, cy, cityObj)
	}
	return &rpcpb.SlgMapSetShadowAnswer{Ok: true}, nil
}

/*
功能: HandleRelocateMapCity 随机/定点/新手主城迁城（单 SlgMapActor 内原子摘旧落新，完整保留城池外观属性）
*/
func (slgMapManager *SlgMapManager) HandleRelocateMapCity(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapRelocateCityAsk,
) (*rpcpb.SlgMapRelocateCityAnswer, error) {
	// 1. 校验无在外部队并定位玩家当前主城
	state := slgMapManager.ensureMapInitialized(slgMapActor)
	if slgMapManager.countPlayerTroops(state, ask.GetPlayerId()) > 0 {
		return &rpcpb.SlgMapRelocateCityAnswer{
			Ok:        false,
			ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_HAS_MARCH),
		}, nil
	}
	cityObj := state.ObjMap[state.Player2CityObjID[ask.GetPlayerId()]]
	if cityObj == nil {
		return &rpcpb.SlgMapRelocateCityAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_INVALID)}, nil
	}

	// 2. 确定目标新坐标（随机模式保证远离原位置，定点模式校验目标空地）
	var dstX, dstY int32
	if ask.GetRelocateMode() == 1 {
		var ok bool
		dstX, dstY, ok = slgMapManager.findRandomCitySpot(state, cityObj.HomeSectorID, clock.NowMillis()+ask.GetPlayerId(), cityObj.X, cityObj.Y, 30)
		if !ok {
			return &rpcpb.SlgMapRelocateCityAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)}, nil
		}
	} else {
		dstX, dstY = ask.GetTargetX(), ask.GetTargetY()
		if !slgMapManager.CanPlaceFootprint(state, dstX, dstY, 2) {
			return &rpcpb.SlgMapRelocateCityAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)}, nil
		}
	}

	// 3. 单 Actor 内原子移动主城：旧位置广播 ObjLeave -> 新位置登记占位并广播 ObjEnter -> 立即落库
	slgMapManager.MoveCityObjAtomically(state, cityObj, dstX, dstY, false)
	return &rpcpb.SlgMapRelocateCityAnswer{Ok: true, NewX: dstX, NewY: dstY}, nil
}

/*
功能: ForceFlyAwayBrokenCity 城防耐久归零时将守方主城原地摘除并强制随机打飞至远离原地（≥80格）的安全区，同时异步通知 PlayerActor
*/
func (slgMapManager *SlgMapManager) ForceFlyAwayBrokenCity(state *mapactor.SlgMapActorState, cityObj *db.DbSlgMapObj) (int32, int32, bool) {
	// 1. 寻找远离当前坐标 ≥80 格的合法安全区落点（若外环较满则降级不限距离）
	oldX, oldY := cityObj.X, cityObj.Y
	dstX, dstY, ok := slgMapManager.findRandomCitySpot(state, cityObj.HomeSectorID, clock.NowMillis()+cityObj.OwnerPlayerID*17, oldX, oldY, 80)
	if !ok {
		dstX, dstY, ok = slgMapManager.findRandomCitySpot(state, cityObj.HomeSectorID, clock.NowMillis()+cityObj.OwnerPlayerID*31, oldX, oldY, 0)
	}
	if !ok {
		return oldX, oldY, false
	}

	// 2. 单 Actor 内原子摘旧城、重置满城防熄火并落位新坐标（旧位置立刻广播 ObjLeave 消失！）
	slgMapManager.MoveCityObjAtomically(state, cityObj, dstX, dstY, true)

	// 3. 异步单向通知守方 PlayerActor 更新坐标、重置满城防并投递被打飞系统邮件（严禁反向同步 Call）
	if cityObj.OwnerPlayerID > 0 {
		_ = actor.PostProto(
			playeractor.PlayerActorID{PlayerID: cityObj.OwnerPlayerID},
			&rpcpb.PlayerCityForcedRelocateAsk{
				OldX: oldX,
				OldY: oldY,
				NewX: dstX,
				NewY: dstY,
			},
		)
	}
	return dstX, dstY, true
}

/*
功能: MoveCityObjAtomically 在单 SlgMapActor 内原子完成主城旧位摘除、新位落点、满城防重置（可选）与实时广播落库
*/
func (slgMapManager *SlgMapManager) MoveCityObjAtomically(
	state *mapactor.SlgMapActorState,
	cityObj *db.DbSlgMapObj,
	dstX, dstY int32,
	resetWallAndFire bool,
) {
	// 1. 从旧占位索引与旧 AOI 桶移除并向旧视口观察者广播 ObjLeave
	for dy := int32(0); dy < cityObj.Footprint; dy++ {
		for dx := int32(0); dx < cityObj.Footprint; dx++ {
			delete(state.Tile2ObjID, maputil.TileKey(cityObj.X+dx, cityObj.Y+dy))
		}
	}
	oldCX, oldCY := slgMapManager.aoiCellOf(cityObj.X, cityObj.Y)
	delete(state.AoiCells[oldCX][oldCY].ObjIDs, cityObj.ObjID)
	slgMapManager.BroadcastObjLeave(state, oldCX, oldCY, cityObj.ObjID)

	// 2. 写入新坐标与状态（破城打飞时同步重置满城防与熄火）
	rx, ry := model.SharedTerrainMap().RegionOf(dstX, dstY)
	cityObj.X = dstX
	cityObj.Y = dstY
	cityObj.RegionX = rx
	cityObj.RegionY = ry
	if resetWallAndFire {
		if cityObj.MaxWallHP <= 0 {
			cityObj.MaxWallHP = maputil.CityDefaultMaxWallHP
		}
		cityObj.WallHP = cityObj.MaxWallHP
		cityObj.BurnEndMs = 0
	}
	cityObj.UpdatedAt = clock.NowMillis()

	// 3. 登记新占位索引与新 AOI 桶，广播 ObjEnter 并非阻塞唤醒异步 BulkWrite 落库
	for dy := int32(0); dy < cityObj.Footprint; dy++ {
		for dx := int32(0); dx < cityObj.Footprint; dx++ {
			state.Tile2ObjID[maputil.TileKey(dstX+dx, dstY+dy)] = cityObj.ObjID
		}
	}
	newCX, newCY := slgMapManager.aoiCellOf(dstX, dstY)
	state.AoiCells[newCX][newCY].ObjIDs[cityObj.ObjID] = true
	delete(state.DirtyObjIDs, cityObj.ObjID)
	delete(state.DeletedObjIDs, cityObj.ObjID)
	if slgMapManager.slgMapPersistManager != nil {
		slgMapManager.slgMapPersistManager.RecordObjUpdate(cityObj, true)
	}
	slgMapManager.BroadcastObjEnter(state, newCX, newCY, cityObj)

	// 4. 主城迁离旧坐标后，消除指向旧坐标的敌袭告警并遣返扑空的在途/驻防部队
	slgMapManager.handleCityMovedTroops(state, cityObj)
}

/*
功能: ClearAttackWarning 向指定守城玩家推送取消敌袭告警通知
*/
func (slgMapManager *SlgMapManager) ClearAttackWarning(state *mapactor.SlgMapActorState, defenderPlayerID int64, attackerTroopID int64) {
	if defenderPlayerID <= 0 || attackerTroopID <= 0 || slgMapManager.playerService == nil {
		return
	}
	slgMapManager.playerService.PushProtoToPlayer(defenderPlayerID, clientpb.MsgId_SLG_ATTACK_WARN_PUSH, &clientpb.SlgAttackWarnPush{
		ServerId:        state.ServerID,
		AttackerTroopId: attackerTroopID,
		Active:          false,
	})
}

/*
功能: ClearTroopAttackWarning 若部队当前指向某玩家主城且属于敌袭类型，立即取消该守方的红光告警
*/
func (slgMapManager *SlgMapManager) ClearTroopAttackWarning(state *mapactor.SlgMapActorState, troop *db.DbSlgTroop) {
	// 1. 过滤非敌袭攻城类行军及无效目标
	if troop == nil || troop.TargetObjID <= 0 {
		return
	}
	marchType := clientpb.SlgMarchType(troop.MarchType)
	if marchType != clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY &&
		marchType != clientpb.SlgMarchType_SLG_MARCH_RALLY_START &&
		marchType != clientpb.SlgMarchType_SLG_MARCH_MONSTER_SIEGE {
		return
	}
	// 2. 定位目标玩家主城并向守方推送取消敌袭告警
	targetObj := state.ObjMap[troop.TargetObjID]
	if targetObj == nil || !maputil.IsCityObjType(targetObj.ObjType) || targetObj.OwnerPlayerID <= 0 {
		return
	}
	slgMapManager.ClearAttackWarning(state, targetObj.OwnerPlayerID, troop.TroopID)
}

/*
功能: handleCityMovedTroops 主城迁城或被打飞后，取消全部指向旧坐标的敌袭告警并让扑空在途或旧城驻防部队返城
*/
func (slgMapManager *SlgMapManager) handleCityMovedTroops(state *mapactor.SlgMapActorState, cityObj *db.DbSlgMapObj) {
	// 1. 扫描全图指向该主城的在途与驻防部队并逐一消除守方敌袭告警
	if cityObj == nil {
		return
	}
	terrainMap := model.SharedTerrainMap()
	nowMs := clock.NowMillis()
	for _, troop := range state.TroopMap {
		if troop.TargetObjID != cityObj.ObjID {
			continue
		}
		if troop.State != int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING) &&
			troop.State != int32(clientpb.SlgTroopState_SLG_TROOP_GARRISONED) {
			continue
		}
		slgMapManager.ClearAttackWarning(state, cityObj.OwnerPlayerID, troop.TroopID)

		// 2. 兽潮攻城扑空后直接消散，玩家部队则重算 A* 返城路径并广播最新光轨与状态
		if clientpb.SlgMarchType(troop.MarchType) == clientpb.SlgMarchType_SLG_MARCH_MONSTER_SIEGE {
			slgMapManager.RemoveTroopFromState(state, troop.TroopID, true)
			continue
		}
		if ownerCity := state.ObjMap[state.Player2CityObjID[troop.OwnerPlayerID]]; ownerCity != nil {
			troop.HomeCityX = ownerCity.X
			troop.HomeCityY = ownerCity.Y
		}
		startX, startY := troop.CurX100/100, troop.CurY100/100
		waypoints := model.FindPath(terrainMap, startX, startY, troop.HomeCityX, troop.HomeCityY, troop.MarchType == int32(clientpb.SlgMarchType_SLG_MARCH_SCOUT))
		speed := troop.MoveSpeedTilesPerSec
		if speed < 2.0 {
			speed = 3.0
		}
		dist := model.PathLengthTiles(waypoints)
		troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING)
		troop.TargetX = troop.HomeCityX
		troop.TargetY = troop.HomeCityY
		troop.TargetObjID = 0
		troop.TargetTroopID = 0
		troop.Waypoints = waypoints
		troop.WaypointIdx = 0
		troop.DepartTimeMs = nowMs
		troop.ArriveTimeMs = nowMs + int64(math.Max(400, dist/speed*1000))
		troop.LastTickMs = nowMs
		state.DirtyTroopIDs[troop.TroopID] = true
		slgMapManager.SyncMarchLine(state, troop, false)
		cx, cy := slgMapManager.aoiCellOf(startX, startY)
		slgMapManager.BroadcastTroopEnter(state, cx, cy, troop)
	}
}

/*
功能: HandleSyncMapCityMeta 同步主城等级、战力、联盟标签、护盾与城墙燃烧状态并广播视口刷新
*/
func (slgMapManager *SlgMapManager) HandleSyncMapCityMeta(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapSyncCityMetaAsk,
) (*rpcpb.SlgMapSyncCityMetaAnswer, error) {
	// 1. 定位玩家主城实体并更新昵称、联盟标签、主城等级、战力、护盾与城墙燃烧字段
	state := slgMapManager.ensureMapInitialized(slgMapActor)
	cityObj := state.ObjMap[state.Player2CityObjID[ask.GetPlayerId()]]
	if cityObj == nil {
		return &rpcpb.SlgMapSyncCityMetaAnswer{Ok: true}, nil
	}
	if ask.GetNickname() != "" {
		cityObj.OwnerName = ask.GetNickname()
		cityObj.Name = ask.GetNickname() + "的城堡"
	}
	cityObj.AllianceID = ask.GetAllianceId()
	cityObj.AllianceTag = ask.GetAllianceTag()
	if ask.GetCastleLevel() > 0 {
		cityObj.Level = ask.GetCastleLevel()
	}
	if ask.GetPower() > 0 {
		cityObj.Power = ask.GetPower()
	}
	cityObj.ShieldEndMs = ask.GetShieldEndMs()
	if ask.GetMaxWallHp() > 0 {
		cityObj.MaxWallHP = ask.GetMaxWallHp()
		cityObj.WallHP = ask.GetWallHp()
	}
	cityObj.BurnEndMs = ask.GetBurnEndMs()
	cityObj.UpdatedAt = clock.NowMillis()
	// 2. 标记实体脏态并向所在 AOI 桶广播最新主城外观
	state.DirtyObjIDs[cityObj.ObjID] = true
	cx, cy := slgMapManager.aoiCellOf(cityObj.X, cityObj.Y)
	slgMapManager.BroadcastObjEnter(state, cx, cy, cityObj)
	return &rpcpb.SlgMapSyncCityMetaAnswer{Ok: true}, nil
}

/*
功能: HandleSubscribeMapViewport 更新玩家 30×30 纯内存 AOI 视口订阅，LOD3 下发宏观沙盘，LOD0~2 下发可见对象/部队/光轨全量快照
*/
func (slgMapManager *SlgMapManager) HandleSubscribeMapViewport(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapViewportSubscribeAsk,
) (*rpcpb.SlgMapViewportSubscribeAnswer, error) {
	state := slgMapManager.ensureMapInitialized(slgMapActor)
	playerID := ask.GetPlayerId()

	// 1. 宏观缩放层（LOD3）：退订微观桶，加入宏观沙盘观察者集合并立刻推送宏观快照
	if ask.GetZoomLod() >= 3 {
		slgMapManager.unsubscribePlayerCells(state, playerID)
		state.MacroWatchers[playerID] = true
		slgMapManager.pushMacroSnapshotToPlayers(state, []int64{playerID})
		return &rpcpb.SlgMapViewportSubscribeAnswer{Ok: true}, nil
	}
	delete(state.MacroWatchers, playerID)

	// 2. 计算视口覆盖的 30×30 AOI 桶矩形范围并差量更新订阅集合
	minCX, minCY := slgMapManager.aoiCellOf(ask.GetMinX(), ask.GetMinY())
	maxCX, maxCY := slgMapManager.aoiCellOf(ask.GetMaxX(), ask.GetMaxY())
	if maxCX < minCX {
		maxCX = minCX
	}
	if maxCY < minCY {
		maxCY = minCY
	}
	newCells := make(map[[2]int32]bool)
	for cx := minCX; cx <= maxCX; cx++ {
		for cy := minCY; cy <= maxCY; cy++ {
			newCells[[2]int32{cx, cy}] = true
		}
	}
	oldCells := state.WatcherCells[playerID]
	for oldCoord := range oldCells {
		if !newCells[oldCoord] {
			delete(state.AoiCells[oldCoord[0]][oldCoord[1]].Watchers, playerID)
		}
	}
	for newCoord := range newCells {
		state.AoiCells[newCoord[0]][newCoord[1]].Watchers[playerID] = true
	}
	state.WatcherCells[playerID] = newCells

	// 3. 收集所有命中桶内的静态实体、在外部队与行军光轨（纯内存 O(k) 去重汇总，零 RPC！）
	snapshot := &clientpb.SlgViewportSnapshotPush{
		ServerId:     state.ServerID,
		MapSize:      model.DefaultMapSize,
		ServerTimeMs: clock.NowMillis(),
	}
	seenObjs := make(map[int64]bool)
	seenTroops := make(map[int64]bool)
	seenLines := make(map[int64]bool)
	for coord := range newCells {
		cell := state.AoiCells[coord[0]][coord[1]]
		for objID := range cell.ObjIDs {
			if seenObjs[objID] {
				continue
			}
			if obj := state.ObjMap[objID]; obj != nil {
				seenObjs[objID] = true
				snapshot.Objs = append(snapshot.Objs, slgMapManager.slgMapProtoManager.ToObjBriefProto(state, obj))
			}
		}
		for troopID := range cell.TroopIDs {
			if seenTroops[troopID] {
				continue
			}
			if troop := state.TroopMap[troopID]; troop != nil {
				seenTroops[troopID] = true
				snapshot.Troops = append(snapshot.Troops, slgMapManager.slgMapProtoManager.ToTroopBriefProto(state, troop))
			}
		}
		for troopID := range cell.PassingLineIDs {
			if seenLines[troopID] {
				continue
			}
			if lineProto := state.PassingLines[troopID]; lineProto != nil {
				seenLines[troopID] = true
				snapshot.Lines = append(snapshot.Lines, lineProto)
			}
		}
	}
	slgMapManager.playerService.PushProtoToPlayer(playerID, clientpb.MsgId_SLG_VIEWPORT_SNAPSHOT_PUSH, snapshot)
	return &rpcpb.SlgMapViewportSubscribeAnswer{Ok: true}, nil
}

/*
功能: unsubscribePlayerCells 将指定玩家从所有已订阅的微观 AOI 空间桶移除
*/
func (slgMapManager *SlgMapManager) unsubscribePlayerCells(state *mapactor.SlgMapActorState, playerID int64) {
	if oldCells, ok := state.WatcherCells[playerID]; ok {
		for coord := range oldCells {
			delete(state.AoiCells[coord[0]][coord[1]].Watchers, playerID)
		}
		delete(state.WatcherCells, playerID)
	}
}

/*
功能: HandleQueryMapObjDetail O(1) 查询全图任意静态实体的实时详情视图
*/
func (slgMapManager *SlgMapManager) HandleQueryMapObjDetail(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapObjDetailAsk,
) (*rpcpb.SlgMapObjDetailAnswer, error) {
	state := slgMapManager.ensureMapInitialized(slgMapActor)
	obj := state.ObjMap[ask.GetObjId()]
	if obj == nil {
		return &rpcpb.SlgMapObjDetailAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_INVALID)}, nil
	}
	raw, _ := proto.Marshal(slgMapManager.slgMapProtoManager.BuildObjDetailProto(state, obj))
	return &rpcpb.SlgMapObjDetailAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleSearchNearestMapObj 全图搜索距离起点最近的指定类型与等级实体
*/
func (slgMapManager *SlgMapManager) HandleSearchNearestMapObj(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapSearchNearestAsk,
) (*rpcpb.SlgMapSearchNearestAnswer, error) {
	// 1. 确定搜索原点坐标（未指定时回退为玩家当前主城坐标）
	state := slgMapManager.ensureMapInitialized(slgMapActor)
	originX, originY := ask.GetOriginX(), ask.GetOriginY()
	if originX == 0 && originY == 0 {
		if cityObj := state.ObjMap[state.Player2CityObjID[ask.GetPlayerId()]]; cityObj != nil {
			originX, originY = cityObj.X, cityObj.Y
		}
	}
	// 2. 遍历全图静态实体筛选匹配类型与等级且欧氏距离最近的目标并序列化返回
	var bestObj *db.DbSlgMapObj
	bestDist := math.MaxFloat64
	for _, obj := range state.ObjMap {
		if obj.ObjType != ask.GetObjType() {
			continue
		}
		if ask.GetLevel() > 0 && obj.Level != ask.GetLevel() {
			continue
		}
		dist := math.Hypot(float64(obj.X-originX), float64(obj.Y-originY))
		if dist < bestDist {
			bestDist = dist
			bestObj = obj
		}
	}
	if bestObj == nil {
		return &rpcpb.SlgMapSearchNearestAnswer{Ok: false}, nil
	}
	raw, _ := proto.Marshal(slgMapManager.slgMapProtoManager.ToObjBriefProto(state, bestObj))
	return &rpcpb.SlgMapSearchNearestAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleQueryMapWonderInfo 汇总全服王座、关隘与圣坛占领归属信息
*/
func (slgMapManager *SlgMapManager) HandleQueryMapWonderInfo(
	slgMapActor *mapactor.SlgMapActor,
	_ *rpcpb.SlgMapWonderInfoAsk,
) (*rpcpb.SlgMapWonderInfoAnswer, error) {
	// 1. 遍历全图静态实体筛选战略节点并提取王座占领者信息
	state := slgMapManager.ensureMapInitialized(slgMapActor)
	resp := &clientpb.SlgWonderInfoResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		ServerId: state.ServerID,
	}
	for _, obj := range state.ObjMap {
		if obj.ObjType < 8 || obj.ObjType > 12 {
			continue
		}
		node := &clientpb.SlgStrategicNode{
			ObjId:             obj.ObjID,
			ObjType:           clientpb.SlgMapObjType(obj.ObjType),
			Name:              obj.Name,
			X:                 obj.X,
			Y:                 obj.Y,
			OwnerAllianceId:   obj.AllianceID,
			OwnerAllianceName: obj.AllianceName,
		}
		resp.Nodes = append(resp.Nodes, node)
		if obj.ObjType == int32(clientpb.SlgMapObjType_SLG_MAP_OBJ_WONDER) && obj.AllianceID > 0 {
			resp.KingPlayerId = obj.OwnerPlayerID
			resp.KingNickname = obj.OwnerName
			resp.KingAllianceId = obj.AllianceID
			resp.KingAllianceName = obj.AllianceName
			resp.OccupyStartMs = obj.OccupyStartMs
		}
	}
	// 2. 序列化奇观与战略节点响应载荷并返回
	raw, _ := proto.Marshal(resp)
	return &rpcpb.SlgMapWonderInfoAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandlePlaceMapAllianceFlag 校验占地并在大地图放置联盟领地旗帜或联盟要塞
*/
func (slgMapManager *SlgMapManager) HandlePlaceMapAllianceFlag(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapPlaceFlagAsk,
) (*rpcpb.SlgMapPlaceFlagAnswer, error) {
	// 1. 按建筑类型确定占地尺寸与名称并校验目标坐标可落位
	state := slgMapManager.ensureMapInitialized(slgMapActor)
	fp := int32(1)
	name := "[" + ask.GetAllianceTag() + "]联盟旗帜"
	if ask.GetObjType() == 9 {
		fp = 2
		name = "[" + ask.GetAllianceTag() + "]联盟要塞"
	}
	if !slgMapManager.CanPlaceFootprint(state, ask.GetX(), ask.GetY(), fp) {
		return &rpcpb.SlgMapPlaceFlagAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)}, nil
	}
	// 2. 分配实体 ID、构造联盟旗帜/要塞实体并落位入图、异步落盘与广播出现
	objID, err := slgMapManager.idService.NextMapObjID()
	if err != nil {
		return &rpcpb.SlgMapPlaceFlagAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	rx, ry := model.SharedTerrainMap().RegionOf(ask.GetX(), ask.GetY())
	obj := &db.DbSlgMapObj{
		ObjID:                 objID,
		ObjType:               ask.GetObjType(),
		ConfigID:              ask.GetObjType(),
		RegionX:               rx,
		RegionY:               ry,
		X:                     ask.GetX(),
		Y:                     ask.GetY(),
		Footprint:             fp,
		Level:                 1,
		Name:                  name,
		OwnerPlayerID:         ask.GetPlayerId(),
		OwnerName:             ask.GetNickname(),
		AllianceID:            ask.GetAllianceId(),
		AllianceTag:           ask.GetAllianceTag(),
		AllianceName:          ask.GetAllianceTag(),
		HomeSectorID:          ask.GetHomeSectorId(),
		BuildProgressPermille: 100,
		MonsterTroops:         1500,
		MonsterMaxTroops:      1500,
		MonsterAtk:            150,
		MonsterDef:            140,
		UpdatedAt:             clock.NowMillis(),
	}
	slgMapManager.AddObjToState(state, obj, true)
	cx, cy := slgMapManager.aoiCellOf(obj.X, obj.Y)
	slgMapManager.BroadcastObjEnter(state, cx, cy, obj)
	return &rpcpb.SlgMapPlaceFlagAnswer{Ok: true, ObjId: objID}, nil
}

/*
功能: HandleCountMapPlayerTroops O(n) 统计指定玩家当前在大地图全部在外部队数量
*/
func (slgMapManager *SlgMapManager) HandleCountMapPlayerTroops(
	slgMapActor *mapactor.SlgMapActor,
	ask *rpcpb.SlgMapCountPlayerTroopsAsk,
) (*rpcpb.SlgMapCountPlayerTroopsAnswer, error) {
	state := slgMapManager.ensureMapInitialized(slgMapActor)
	return &rpcpb.SlgMapCountPlayerTroopsAnswer{Ok: true, Count: slgMapManager.countPlayerTroops(state, ask.GetPlayerId())}, nil
}

/*
功能: countPlayerTroops 统计玩家在当前大地图中的在外部队总数
*/
func (slgMapManager *SlgMapManager) countPlayerTroops(state *mapactor.SlgMapActorState, playerID int64) int32 {
	var count int32
	for _, troop := range state.TroopMap {
		if troop.OwnerPlayerID == playerID {
			count++
		}
	}
	return count
}

/*
功能: HandleTickMapMacro 定时向所有处于宏观缩放 LOD3 的在线观察者刷新全服战略沙盘快照
*/
func (slgMapManager *SlgMapManager) HandleTickMapMacro(
	slgMapActor *mapactor.SlgMapActor,
	_ *rpcpb.SlgMapMacroTickAsk,
) (*rpcpb.SlgMapMacroTickAnswer, error) {
	// 1. 校验存在处于宏观缩放 LOD3 的在线观察者
	state := slgMapManager.ensureMapInitialized(slgMapActor)
	if len(state.MacroWatchers) == 0 {
		return &rpcpb.SlgMapMacroTickAnswer{Ok: true}, nil
	}
	// 2. 收集全部宏观观察者 ID 并批量推送最新战略沙盘快照
	playerIDs := make([]int64, 0, len(state.MacroWatchers))
	for playerID := range state.MacroWatchers {
		playerIDs = append(playerIDs, playerID)
	}
	slgMapManager.pushMacroSnapshotToPlayers(state, playerIDs)
	return &rpcpb.SlgMapMacroTickAnswer{Ok: true}, nil
}

/*
功能: pushMacroSnapshotToPlayers 构造宏观沙盘快照并推送至目标在线玩家列表
*/
func (slgMapManager *SlgMapManager) pushMacroSnapshotToPlayers(state *mapactor.SlgMapActorState, playerIDs []int64) {
	if len(playerIDs) == 0 || slgMapManager.playerService == nil {
		return
	}
	raw, err := proto.Marshal(slgMapManager.slgMapProtoManager.BuildMacroSnapshotProto(state))
	if err != nil {
		return
	}
	for _, playerID := range playerIDs {
		slgMapManager.playerService.PushRawToPlayer(playerID, int32(clientpb.MsgId_SLG_MACRO_MAP_PUSH), raw)
	}
}

/*
功能: FlushDirtyToMongo 在 SlgMapActor 内微秒级深拷贝高频脏实体与脏部队快照至异步缓冲区（零阻塞大地图主循环）
*/
func (slgMapManager *SlgMapManager) FlushDirtyToMongo(state *mapactor.SlgMapActorState) {
	if slgMapManager.slgMapPersistManager == nil {
		state.DirtyObjIDs = make(map[int64]bool)
		state.DeletedObjIDs = make(map[int64]bool)
		state.DirtyTroopIDs = make(map[int64]bool)
		state.DeletedTroopIDs = make(map[int64]bool)
		return
	}
	slgMapManager.slgMapPersistManager.SyncDirtyStateToBuffers(state, false)
}

/*
功能: HandleShutdownMap 优雅停服将全量快照入缓冲区、停止后台定时器并同步排空全部 BulkWrite 后关闭唯一 SlgMapActor
*/
func (slgMapManager *SlgMapManager) HandleShutdownMap(slgMapActor *mapactor.SlgMapActor) (*rpcpb.SlgMapShutdownAnswer, error) {
	// 1. 若大地图已初始化则将全量静态实体与在外部队快照同步入异步写回缓冲区
	if slgMapActor.State != nil && slgMapActor.State.Initialized {
		for objID := range slgMapActor.State.ObjMap {
			slgMapActor.State.DirtyObjIDs[objID] = true
		}
		for troopID := range slgMapActor.State.TroopMap {
			slgMapActor.State.DirtyTroopIDs[troopID] = true
		}
		if slgMapManager.slgMapPersistManager != nil {
			slgMapManager.slgMapPersistManager.SyncDirtyStateToBuffers(slgMapActor.State, false)
		}
	}
	// 2. 停止异步刷盘定时器、同步排空全部待写变更并关闭 SlgMapActor
	if slgMapManager.slgMapPersistManager != nil {
		slgMapManager.slgMapPersistManager.StopAndDrain()
	}
	slgMapActor.Close()
	return &rpcpb.SlgMapShutdownAnswer{Ok: true}, nil
}

/*
功能: SyncMarchLine 纯内存 DDA 光栅化同步或移除行军光轨至途径的 30×30 AOI 桶并广播给观察者
*/
func (slgMapManager *SlgMapManager) SyncMarchLine(state *mapactor.SlgMapActorState, troop *db.DbSlgTroop, remove bool) {
	// 1. 清理该部队旧光轨占用的 AOI 桶，记录受影响观察者
	affectedWatchers := make(map[int64]bool)
	if oldCells, exists := state.LineCells[troop.TroopID]; exists {
		for _, coord := range oldCells {
			cell := state.AoiCells[coord[0]][coord[1]]
			delete(cell.PassingLineIDs, troop.TroopID)
			for watcherID := range cell.Watchers {
				affectedWatchers[watcherID] = true
			}
		}
		delete(state.LineCells, troop.TroopID)
	}
	if remove {
		delete(state.PassingLines, troop.TroopID)
		slgMapManager.pushDeltaToWatchers(affectedWatchers, &clientpb.SlgMapDeltaPush{
			ServerId:     state.ServerID,
			LeaveLineIds: []int64{troop.TroopID},
			ServerTimeMs: clock.NowMillis(),
		})
		return
	}

	// 2. 光栅化最新行军折线并登记至对应 30×30 AOI 桶，增量广播行军光轨
	newCells := model.RasterizeGlobalAoiCells(troop.Waypoints, model.DefaultMapSize, model.DefaultAoiCell)
	lineProto := slgMapManager.slgMapProtoManager.ToMarchLineProto(troop)
	state.PassingLines[troop.TroopID] = lineProto
	state.LineCells[troop.TroopID] = newCells
	for _, coord := range newCells {
		cell := state.AoiCells[coord[0]][coord[1]]
		cell.PassingLineIDs[troop.TroopID] = true
		for watcherID := range cell.Watchers {
			affectedWatchers[watcherID] = true
		}
	}
	slgMapManager.pushDeltaToWatchers(affectedWatchers, &clientpb.SlgMapDeltaPush{
		ServerId:     state.ServerID,
		EnterLines:   []*clientpb.SlgMarchLine{lineProto},
		ServerTimeMs: clock.NowMillis(),
	})
}

/*
功能: pushDeltaToWatchers 向去重后的在线观察者集合批量推送大地图增量 Delta
*/
func (slgMapManager *SlgMapManager) pushDeltaToWatchers(watchers map[int64]bool, delta *clientpb.SlgMapDeltaPush) {
	if len(watchers) == 0 || slgMapManager.playerService == nil {
		return
	}
	raw, err := proto.Marshal(delta)
	if err != nil {
		return
	}
	for playerID := range watchers {
		slgMapManager.playerService.PushRawToPlayer(playerID, int32(clientpb.MsgId_SLG_MAP_DELTA_PUSH), raw)
	}
}

/*
功能: BroadcastObjEnter 向实体所在 AOI 桶在线观察者广播实体出现或状态更新增量
*/
func (slgMapManager *SlgMapManager) BroadcastObjEnter(state *mapactor.SlgMapActorState, cx, cy int32, obj *db.DbSlgMapObj) {
	slgMapManager.pushDeltaToWatchers(state.AoiCells[cx][cy].Watchers, &clientpb.SlgMapDeltaPush{
		ServerId:     state.ServerID,
		EnterObjs:    []*clientpb.SlgMapObjBrief{slgMapManager.slgMapProtoManager.ToObjBriefProto(state, obj)},
		ServerTimeMs: clock.NowMillis(),
	})
}

/*
功能: BroadcastObjLeave 向实体所在 AOI 桶在线观察者广播实体消失增量
*/
func (slgMapManager *SlgMapManager) BroadcastObjLeave(state *mapactor.SlgMapActorState, cx, cy int32, objID int64) {
	slgMapManager.pushDeltaToWatchers(state.AoiCells[cx][cy].Watchers, &clientpb.SlgMapDeltaPush{
		ServerId:     state.ServerID,
		LeaveObjIds:  []int64{objID},
		ServerTimeMs: clock.NowMillis(),
	})
}

/*
功能: BroadcastTroopEnter 向部队所在 AOI 桶在线观察者广播部队出现或移动增量
*/
func (slgMapManager *SlgMapManager) BroadcastTroopEnter(state *mapactor.SlgMapActorState, cx, cy int32, troop *db.DbSlgTroop) {
	slgMapManager.pushDeltaToWatchers(state.AoiCells[cx][cy].Watchers, &clientpb.SlgMapDeltaPush{
		ServerId:     state.ServerID,
		EnterTroops:  []*clientpb.SlgTroopBrief{slgMapManager.slgMapProtoManager.ToTroopBriefProto(state, troop)},
		ServerTimeMs: clock.NowMillis(),
	})
}

/*
功能: BroadcastTroopLeave 向部队所在 AOI 桶在线观察者广播部队消失增量
*/
func (slgMapManager *SlgMapManager) BroadcastTroopLeave(state *mapactor.SlgMapActorState, cx, cy int32, troopID int64) {
	slgMapManager.pushDeltaToWatchers(state.AoiCells[cx][cy].Watchers, &clientpb.SlgMapDeltaPush{
		ServerId:      state.ServerID,
		LeaveTroopIds: []int64{troopID},
		ServerTimeMs:  clock.NowMillis(),
	})
}

/*
功能: CollectNineGridWatchers 收集中心 AOI 桶及周边九宫格内全部在线观察者（纯内存 O(9)，零跨块边界！）
*/
func (slgMapManager *SlgMapManager) CollectNineGridWatchers(state *mapactor.SlgMapActorState, x, y int32) map[int64]bool {
	// 1. 定位中心坐标所属的 AOI 空间桶索引
	cx, cy := slgMapManager.aoiCellOf(x, y)
	watchers := make(map[int64]bool)
	// 2. 遍历中心桶及周边 8 个相邻桶，合并去重全部在线观察者
	for dx := int32(-1); dx <= 1; dx++ {
		for dy := int32(-1); dy <= 1; dy++ {
			nx, ny := cx+dx, cy+dy
			if nx >= 0 && nx < model.DefaultAoiGrid && ny >= 0 && ny < model.DefaultAoiGrid {
				for playerID := range state.AoiCells[nx][ny].Watchers {
					watchers[playerID] = true
				}
			}
		}
	}
	return watchers
}
