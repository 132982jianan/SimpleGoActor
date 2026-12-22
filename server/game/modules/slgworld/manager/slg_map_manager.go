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
	cellX := x / model.DefaultAoiCell
	cellY := y / model.DefaultAoiCell
	// 2. 将越界坐标钳制到合法的 [0, DefaultAoiGrid-1] 区间
	if cellX < 0 {
		cellX = 0
	}
	if cellX >= model.DefaultAoiGrid {
		cellX = model.DefaultAoiGrid - 1
	}
	if cellY < 0 {
		cellY = 0
	}
	if cellY >= model.DefaultAoiGrid {
		cellY = model.DefaultAoiGrid - 1
	}
	return cellX, cellY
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
	mapState := slgMapActor.State
	if mapState.Initialized {
		return &rpcpb.SlgMapInitAnswer{Ok: true}, nil
	}
	mapState.Initialized = true
	mapState.ServerID = slgMapManager.appConfig.Node.EffectiveServerID()
	mapState.Tile2ObjID = make(map[int64]int64)
	mapState.ObjMap = make(map[int64]*db.DbSlgMapObj)
	mapState.Player2CityObjID = make(map[int64]int64)
	mapState.ObjGatherTroop = make(map[int64]int64)
	mapState.ObjBattleID = make(map[int64]int64)
	mapState.TroopMap = make(map[int64]*db.DbSlgTroop)
	mapState.TroopBattleID = make(map[int64]int64)
	mapState.PassingLines = make(map[int64]*clientpb.SlgMarchLine)
	mapState.LineCells = make(map[int64][][2]int32)
	mapState.WatcherCells = make(map[int64]map[[2]int32]bool)
	mapState.MacroWatchers = make(map[int64]bool)
	mapState.DirtyObjIDs = make(map[int64]bool)
	mapState.DeletedObjIDs = make(map[int64]bool)
	mapState.DirtyTroopIDs = make(map[int64]bool)
	mapState.DeletedTroopIDs = make(map[int64]bool)
	for cellX := 0; cellX < model.DefaultAoiGrid; cellX++ {
		for cellY := 0; cellY < model.DefaultAoiGrid; cellY++ {
			mapState.AoiCells[cellX][cellY] = model.NewSlgAoiCell()
		}
	}
	if slgMapManager.slgMapPersistManager != nil {
		slgMapManager.slgMapPersistManager.Start(mapState)
	}

	// 2. 从本服独占库恢复全部已持久化地图实体与在外部队（重启零丢失）
	if mongo.Db.DbSlgMapObj != nil {
		mapObjDocs, err := mongo.Db.DbSlgMapObj.FindMany(mongo.All[db.DbSlgMapObj](), mongo.NoSort[db.DbSlgMapObj](), 20000)
		if err == nil {
			for _, mapObjDoc := range mapObjDocs {
				slgMapManager.AddObjToState(mapState, mapObjDoc, false)
			}
		}
	}
	if mongo.Db.DbSlgTroop != nil {
		troopDocs, err := mongo.Db.DbSlgTroop.FindMany(mongo.All[db.DbSlgTroop](), mongo.NoSort[db.DbSlgTroop](), 10000)
		if err == nil {
			for _, troopDoc := range troopDocs {
				slgMapManager.AddTroopToState(mapState, troopDoc, false)
			}
		}
	}

	// 3. 放置固定战略据点（帝国王座/石桥关隘/圣坛）
	terrainMap := model.SharedTerrainMap()
	for _, strategicPoint := range terrainMap.Strategics {
		if slgMapManager.hasObjTypeAt(mapState, strategicPoint.X, strategicPoint.Y, strategicPoint.ObjType) {
			continue
		}
		objID, err := slgMapManager.idService.NextMapObjID()
		if err != nil {
			continue
		}
		mapObjConfig := config.Tables().TbSlgMapObjConfig.Get(strategicPoint.ConfigID)
		monsterTroops := int32(2500)
		monsterAtk := int32(180)
		monsterDef := int32(160)
		if mapObjConfig != nil && mapObjConfig.MonsterTroops > 0 {
			monsterTroops = mapObjConfig.MonsterTroops
			monsterAtk = mapObjConfig.MonsterAtk
			monsterDef = mapObjConfig.MonsterDef
		}
		regionX, regionY := terrainMap.RegionOf(strategicPoint.X, strategicPoint.Y)
		strategicObj := &db.DbSlgMapObj{
			ObjID:            objID,
			ObjType:          strategicPoint.ObjType,
			ConfigID:         strategicPoint.ConfigID,
			RegionX:          regionX,
			RegionY:          regionY,
			X:                strategicPoint.X,
			Y:                strategicPoint.Y,
			Footprint:        strategicPoint.Footprint,
			Level:            1,
			Name:             strategicPoint.Name,
			MonsterTroops:    monsterTroops,
			MonsterMaxTroops: monsterTroops,
			MonsterAtk:       monsterAtk,
			MonsterDef:       monsterDef,
			UpdatedAt:        clock.NowMillis(),
		}
		slgMapManager.AddObjToState(mapState, strategicObj, true)
	}

	// 4. 按 36 个 100×100 生态区配额补刷野外资源田、野怪、精英巨龙 Boss 与远古遗迹
	for regionX := int32(0); regionX < model.DefaultRegionGrid; regionX++ {
		for regionY := int32(0); regionY < model.DefaultRegionGrid; regionY++ {
			slgMapManager.SeedWildObjectsInZone(mapState, regionX, regionY)
		}
	}
	return &rpcpb.SlgMapInitAnswer{Ok: true}, nil
}

/*
功能: hasObjTypeAt 判断指定坐标格上是否已存在指定类型的静态对象
*/
func (slgMapManager *SlgMapManager) hasObjTypeAt(mapState *mapactor.SlgMapActorState, x, y, objType int32) bool {
	if objID, ok := mapState.Tile2ObjID[maputil.TileKey(x, y)]; ok {
		if mapObj := mapState.ObjMap[objID]; mapObj != nil && mapObj.ObjType == objType {
			return true
		}
	}
	return false
}

/*
功能: SeedWildObjectsInZone 按生态带配额在指定 100×100 生态区补刷资源矿点、野怪、Boss 与遗迹（启服初始化与定时时间片轮巡共用）
*/
func (slgMapManager *SlgMapManager) SeedWildObjectsInZone(mapState *mapactor.SlgMapActorState, zoneRegionX, zoneRegionY int32) {
	// 1. 定位目标 100×100 生态区边界并统计当前各配置 ID 的已存在实体数量
	terrainMap := model.SharedTerrainMap()
	baseX := zoneRegionX * model.DefaultRegionSize
	baseY := zoneRegionY * model.DefaultRegionSize
	rng := rand.New(rand.NewPCG(uint64(mapState.ServerID*100+zoneRegionX*10+zoneRegionY+1), uint64(0x5160beef+clock.NowMillis()/60000)))

	countByConfigID := make(map[int32]int32)
	for _, mapObj := range mapState.ObjMap {
		if mapObj.ConfigID > 0 && mapObj.X >= baseX && mapObj.X < baseX+model.DefaultRegionSize && mapObj.Y >= baseY && mapObj.Y < baseY+model.DefaultRegionSize {
			countByConfigID[mapObj.ConfigID]++
		}
	}

	// 2. 遍历野外配置表，按区配额缺口随机抽点校验生态带与空地占地后补刷入图
	for _, mapObjConfig := range config.Tables().TbSlgMapObjConfig.GetDataList() {
		if mapObjConfig.SpawnQuotaPerRegion <= 0 {
			continue
		}
		if !maputil.IsWildSpawnObjType(int32(mapObjConfig.ObjType)) {
			continue
		}
		quota := mapObjConfig.SpawnQuotaPerRegion
		if quota > 3 {
			quota = 3
		}
		missingCount := quota - countByConfigID[mapObjConfig.ConfigId]
		for i := int32(0); i < missingCount; i++ {
			for attempt := 0; attempt < 12; attempt++ {
				x := baseX + int32(rng.IntN(int(model.DefaultRegionSize-4))) + 2
				y := baseY + int32(rng.IntN(int(model.DefaultRegionSize-4))) + 2
				zone := terrainMap.ZoneOf(x, y)
				if zone < mapObjConfig.ZoneMin || zone > mapObjConfig.ZoneMax {
					continue
				}
				footprint := mapObjConfig.Footprint
				if footprint <= 0 {
					footprint = 1
				}
				if !slgMapManager.CanPlaceFootprint(mapState, x, y, footprint) {
					continue
				}
				objID, err := slgMapManager.idService.NextMapObjID()
				if err != nil {
					break
				}
				wildObj := &db.DbSlgMapObj{
					ObjID:                objID,
					ObjType:              int32(mapObjConfig.ObjType),
					ConfigID:             mapObjConfig.ConfigId,
					RegionX:              zoneRegionX,
					RegionY:              zoneRegionY,
					X:                    x,
					Y:                    y,
					Footprint:            footprint,
					Level:                mapObjConfig.Level,
					Name:                 mapObjConfig.Name,
					RemainResource:       mapObjConfig.ResourceAmount,
					TotalResource:        mapObjConfig.ResourceAmount,
					ResourceItemID:       mapObjConfig.ResourceItemId,
					BaseGatherRatePerMin: mapObjConfig.GatherRatePerMin,
					MonsterTroops:        mapObjConfig.MonsterTroops,
					MonsterMaxTroops:     mapObjConfig.MonsterTroops,
					MonsterAtk:           mapObjConfig.MonsterAtk,
					MonsterDef:           mapObjConfig.MonsterDef,
					UpdatedAt:            clock.NowMillis(),
				}
				slgMapManager.AddObjToState(mapState, wildObj, true)
				break
			}
		}
	}
}

/*
功能: CanPlaceFootprint 校验大地图全局坐标 (x, y) 及其占地矩形范围内是否可通行且未被占用
*/
func (slgMapManager *SlgMapManager) CanPlaceFootprint(mapState *mapactor.SlgMapActorState, x, y, footprint int32) bool {
	// 1. 校验目标矩形范围在静态地形图上全部可通行
	terrainMap := model.SharedTerrainMap()
	if !terrainMap.IsFootprintPassable(x, y, footprint) {
		return false
	}
	// 2. 逐格校验边界范围且未被任何已有静态地图实体占用
	for offsetY := int32(0); offsetY < footprint; offsetY++ {
		for offsetX := int32(0); offsetX < footprint; offsetX++ {
			tileX, tileY := x+offsetX, y+offsetY
			if tileX < 0 || tileY < 0 || tileX >= model.DefaultMapSize || tileY >= model.DefaultMapSize {
				return false
			}
			if _, occupied := mapState.Tile2ObjID[maputil.TileKey(tileX, tileY)]; occupied {
				return false
			}
		}
	}
	return true
}

/*
功能: AddObjToState 将静态地图实体加入全图权威索引表、瓦片占位表与 30×30 AOI 空间桶
*/
func (slgMapManager *SlgMapManager) AddObjToState(mapState *mapactor.SlgMapActorState, mapObj *db.DbSlgMapObj, markDirty bool) {
	// 1. 规范占地尺寸并登记实体总表、玩家主城索引及多格瓦片占位表
	footprint := mapObj.Footprint
	if footprint <= 0 {
		footprint = 1
	}
	mapObj.Footprint = footprint
	mapState.ObjMap[mapObj.ObjID] = mapObj
	if maputil.IsCityObjType(mapObj.ObjType) && mapObj.OwnerPlayerID > 0 {
		mapState.Player2CityObjID[mapObj.OwnerPlayerID] = mapObj.ObjID
	}
	for offsetY := int32(0); offsetY < footprint; offsetY++ {
		for offsetX := int32(0); offsetX < footprint; offsetX++ {
			mapState.Tile2ObjID[maputil.TileKey(mapObj.X+offsetX, mapObj.Y+offsetY)] = mapObj.ObjID
		}
	}
	// 2. 挂入对应 30×30 AOI 空间桶，并按需投递新增记录至异步持久化缓冲区
	cellX, cellY := slgMapManager.aoiCellOf(mapObj.X, mapObj.Y)
	mapState.AoiCells[cellX][cellY].ObjIDs[mapObj.ObjID] = true
	if markDirty {
		delete(mapState.DirtyObjIDs, mapObj.ObjID)
		delete(mapState.DeletedObjIDs, mapObj.ObjID)
		if slgMapManager.slgMapPersistManager != nil {
			slgMapManager.slgMapPersistManager.RecordObjInsert(mapState, mapObj, false)
		}
	}
}

/*
功能: RemoveObjFromState 从全图内存表、瓦片占位索引与 AOI 空间桶摘除静态地图实体并广播离开
*/
func (slgMapManager *SlgMapManager) RemoveObjFromState(mapState *mapactor.SlgMapActorState, objID int64) *db.DbSlgMapObj {
	// 1. 校验实体存在并清理其瓦片占位、AOI 桶、主城/采集/战局全部内存索引
	mapObj, ok := mapState.ObjMap[objID]
	if !ok {
		return nil
	}
	for offsetY := int32(0); offsetY < mapObj.Footprint; offsetY++ {
		for offsetX := int32(0); offsetX < mapObj.Footprint; offsetX++ {
			delete(mapState.Tile2ObjID, maputil.TileKey(mapObj.X+offsetX, mapObj.Y+offsetY))
		}
	}
	cellX, cellY := slgMapManager.aoiCellOf(mapObj.X, mapObj.Y)
	delete(mapState.AoiCells[cellX][cellY].ObjIDs, objID)
	delete(mapState.ObjMap, objID)
	if maputil.IsCityObjType(mapObj.ObjType) && mapState.Player2CityObjID[mapObj.OwnerPlayerID] == objID {
		delete(mapState.Player2CityObjID, mapObj.OwnerPlayerID)
	}
	delete(mapState.ObjGatherTroop, objID)
	delete(mapState.ObjBattleID, objID)
	// 2. 登记异步删除持久化并向所在 AOI 桶广播实体离开增量
	delete(mapState.DirtyObjIDs, objID)
	delete(mapState.DeletedObjIDs, objID)
	if slgMapManager.slgMapPersistManager != nil {
		slgMapManager.slgMapPersistManager.RecordObjDelete(mapState, objID, false)
	}
	slgMapManager.BroadcastObjLeave(mapState, cellX, cellY, objID)
	return mapObj
}

/*
功能: AddTroopToState 将在外部队加入全图权威索引表与对应 30×30 AOI 空间桶
*/
func (slgMapManager *SlgMapManager) AddTroopToState(mapState *mapactor.SlgMapActorState, troop *db.DbSlgTroop, markDirty bool) {
	mapState.TroopMap[troop.TroopID] = troop
	cellX, cellY := slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
	mapState.AoiCells[cellX][cellY].TroopIDs[troop.TroopID] = true
	if markDirty {
		delete(mapState.DirtyTroopIDs, troop.TroopID)
		delete(mapState.DeletedTroopIDs, troop.TroopID)
		if slgMapManager.slgMapPersistManager != nil {
			slgMapManager.slgMapPersistManager.RecordTroopInsert(mapState, troop)
		}
	}
}

/*
功能: RemoveTroopFromState 从全图权威索引表与 AOI 桶摘除指定部队并广播离开
*/
func (slgMapManager *SlgMapManager) RemoveTroopFromState(mapState *mapactor.SlgMapActorState, troopID int64, markDeleted bool) *db.DbSlgTroop {
	// 1. 校验部队存在、取消关联敌袭告警并清理 AOI 桶、部队表、战局与采集占位索引
	troop, ok := mapState.TroopMap[troopID]
	if !ok {
		return nil
	}
	slgMapManager.ClearTroopAttackWarning(mapState, troop)
	cellX, cellY := slgMapManager.aoiCellOf(troop.CurX100/100, troop.CurY100/100)
	delete(mapState.AoiCells[cellX][cellY].TroopIDs, troopID)
	delete(mapState.TroopMap, troopID)
	delete(mapState.TroopBattleID, troopID)
	if troop.TargetObjID > 0 && mapState.ObjGatherTroop[troop.TargetObjID] == troopID {
		delete(mapState.ObjGatherTroop, troop.TargetObjID)
	}
	// 2. 按需登记异步删除持久化并向所在 AOI 桶广播部队离开增量
	if markDeleted {
		delete(mapState.DirtyTroopIDs, troopID)
		delete(mapState.DeletedTroopIDs, troopID)
		if slgMapManager.slgMapPersistManager != nil {
			slgMapManager.slgMapPersistManager.RecordTroopDelete(mapState, troopID)
		}
	}
	slgMapManager.BroadcastTroopLeave(mapState, cellX, cellY, troopID)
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
	mapState *mapactor.SlgMapActorState,
	homeSectorID int32,
	seed int64,
	avoidX, avoidY int32,
	minDistTiles float64,
) (int32, int32, bool) {
	// 1. 获取候选外环安全区列表并根据种子确定轮巡起点与伪随机源
	candidates := slgMapManager.candidateSpawnZones(homeSectorID)
	startIndex := int((seed & 0x7fffffff) % int64(len(candidates)))
	rng := rand.New(rand.NewPCG(uint64(clock.NowMillis()+seed), 0xc1710f17))
	// 2. 逐区随机抽样坐标，满足最小避让距离且 2×2 空地可落位时立即返回
	for i := 0; i < len(candidates); i++ {
		candidateZone := candidates[(startIndex+i)%len(candidates)]
		baseX := candidateZone[0] * model.DefaultRegionSize
		baseY := candidateZone[1] * model.DefaultRegionSize
		for attempt := 0; attempt < 120; attempt++ {
			x := baseX + int32(rng.IntN(int(model.DefaultRegionSize-8))) + 4
			y := baseY + int32(rng.IntN(int(model.DefaultRegionSize-8))) + 4
			if minDistTiles > 0 && math.Hypot(float64(x-avoidX), float64(y-avoidY)) < minDistTiles {
				continue
			}
			if slgMapManager.CanPlaceFootprint(mapState, x, y, 2) {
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
	slgMapEnsureCityAsk *rpcpb.SlgMapEnsureCityAsk,
) (*rpcpb.SlgMapEnsureCityAnswer, error) {
	// 1. 幂等校验：若玩家已有主城则直接返回现有权威坐标
	mapState := slgMapManager.ensureMapInitialized(slgMapActor)
	if existingCityObjID, ok := mapState.Player2CityObjID[slgMapEnsureCityAsk.GetPlayerId()]; ok {
		if existingCityObj := mapState.ObjMap[existingCityObjID]; existingCityObj != nil {
			return &rpcpb.SlgMapEnsureCityAnswer{
				Ok:        true,
				CityObjId: existingCityObj.ObjID,
				X:         existingCityObj.X,
				Y:         existingCityObj.Y,
			}, nil
		}
	}

	// 2. 在候选外环安全区寻找合法 2×2 空地
	placeX, placeY, found := slgMapManager.findRandomCitySpot(mapState, slgMapEnsureCityAsk.GetHomeSectorId(), slgMapEnsureCityAsk.GetPlayerId(), 0, 0, 0)
	if !found {
		return &rpcpb.SlgMapEnsureCityAnswer{Ok: false}, nil
	}

	// 3. 构造主城实体文档、立即落库并向所在 AOI 桶广播建城事件
	objID := slgMapEnsureCityAsk.GetExistingObj()
	if objID <= 0 {
		var err error
		objID, err = slgMapManager.idService.NextMapObjID()
		if err != nil {
			return &rpcpb.SlgMapEnsureCityAnswer{Ok: false}, nil
		}
	}
	regionX, regionY := model.SharedTerrainMap().RegionOf(placeX, placeY)
	cityObj := &db.DbSlgMapObj{
		ObjID:         objID,
		ObjType:       int32(clientpb.SlgMapObjType_SLG_MAP_OBJ_CITY),
		ConfigID:      1,
		RegionX:       regionX,
		RegionY:       regionY,
		X:             placeX,
		Y:             placeY,
		Footprint:     maputil.CityDefaultFootprint,
		Level:         slgMapEnsureCityAsk.GetCastleLevel(),
		Name:          slgMapEnsureCityAsk.GetNickname() + "的城堡",
		OwnerPlayerID: slgMapEnsureCityAsk.GetPlayerId(),
		OwnerName:     slgMapEnsureCityAsk.GetNickname(),
		AllianceID:    slgMapEnsureCityAsk.GetAllianceId(),
		AllianceTag:   slgMapEnsureCityAsk.GetAllianceTag(),
		HomeSectorID:  slgMapEnsureCityAsk.GetHomeSectorId(),
		WallHP:        maputil.CityDefaultMaxWallHP,
		MaxWallHP:     maputil.CityDefaultMaxWallHP,
		Power:         slgMapEnsureCityAsk.GetPower(),
		UpdatedAt:     clock.NowMillis(),
	}
	slgMapManager.AddObjToState(mapState, cityObj, false)
	if slgMapManager.slgMapPersistManager != nil {
		slgMapManager.slgMapPersistManager.RecordObjInsert(mapState, cityObj, true)
	}
	cellX, cellY := slgMapManager.aoiCellOf(placeX, placeY)
	slgMapManager.BroadcastObjEnter(mapState, cellX, cellY, cityObj)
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
	slgMapRemoveCityAsk *rpcpb.SlgMapRemoveCityAsk,
) (*rpcpb.SlgMapRemoveCityAnswer, error) {
	// 1. 按需二次校验全图无外出行军，再定位待摘除的主城实体 ID
	mapState := slgMapManager.ensureMapInitialized(slgMapActor)
	if slgMapRemoveCityAsk.GetCheckMarch() && slgMapManager.countPlayerTroops(mapState, slgMapRemoveCityAsk.GetPlayerId()) > 0 {
		return &rpcpb.SlgMapRemoveCityAnswer{
			Ok:        false,
			ErrorCode: int32(clientpb.ErrorCode_SLG_MIGRATE_HAS_ACTIVE_MARCH),
		}, nil
	}
	cityObjID := slgMapRemoveCityAsk.GetCityObjId()
	if cityObjID <= 0 {
		cityObjID = mapState.Player2CityObjID[slgMapRemoveCityAsk.GetPlayerId()]
	}
	if cityObjID <= 0 {
		return &rpcpb.SlgMapRemoveCityAnswer{Ok: true}, nil
	}
	// 2. 从全图状态与 AOI 桶摘除主城并触发异步删除立即落盘
	removedObj := slgMapManager.RemoveObjFromState(mapState, cityObjID)
	if removedObj != nil && slgMapManager.slgMapPersistManager != nil {
		slgMapManager.slgMapPersistManager.RecordObjDelete(mapState, cityObjID, true)
	}
	return &rpcpb.SlgMapRemoveCityAnswer{Ok: true}, nil
}

/*
功能: HandleSetMapCityShadow 设置或解除本服主城跨服免战虚影（CROSS_WAR_SHADOW）
*/
func (slgMapManager *SlgMapManager) HandleSetMapCityShadow(
	slgMapActor *mapactor.SlgMapActor,
	slgMapSetShadowAsk *rpcpb.SlgMapSetShadowAsk,
) (*rpcpb.SlgMapSetShadowAnswer, error) {
	// 1. 定位玩家主城实体并更新跨服虚影保护标记与时间戳
	mapState := slgMapManager.ensureMapInitialized(slgMapActor)
	cityObjID := mapState.Player2CityObjID[slgMapSetShadowAsk.GetPlayerId()]
	if cityObj := mapState.ObjMap[cityObjID]; cityObj != nil {
		cityObj.CrossShadow = slgMapSetShadowAsk.GetCrossShadow()
		cityObj.UpdatedAt = clock.NowMillis()
		// 2. 投递持久化更新并向所在 AOI 桶广播主城最新外观状态
		if slgMapManager.slgMapPersistManager != nil {
			slgMapManager.slgMapPersistManager.RecordObjUpdate(mapState, cityObj, true)
		}
		cellX, cellY := slgMapManager.aoiCellOf(cityObj.X, cityObj.Y)
		slgMapManager.BroadcastObjEnter(mapState, cellX, cellY, cityObj)
	}
	return &rpcpb.SlgMapSetShadowAnswer{Ok: true}, nil
}

/*
功能: HandleRelocateMapCity 随机/定点/新手主城迁城（单 SlgMapActor 内原子摘旧落新，完整保留城池外观属性）
*/
func (slgMapManager *SlgMapManager) HandleRelocateMapCity(
	slgMapActor *mapactor.SlgMapActor,
	slgMapRelocateCityAsk *rpcpb.SlgMapRelocateCityAsk,
) (*rpcpb.SlgMapRelocateCityAnswer, error) {
	// 1. 校验无在外部队并定位玩家当前主城
	mapState := slgMapManager.ensureMapInitialized(slgMapActor)
	if slgMapManager.countPlayerTroops(mapState, slgMapRelocateCityAsk.GetPlayerId()) > 0 {
		return &rpcpb.SlgMapRelocateCityAnswer{
			Ok:        false,
			ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_HAS_MARCH),
		}, nil
	}
	cityObj := mapState.ObjMap[mapState.Player2CityObjID[slgMapRelocateCityAsk.GetPlayerId()]]
	if cityObj == nil {
		return &rpcpb.SlgMapRelocateCityAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_INVALID)}, nil
	}

	// 2. 确定目标新坐标（随机模式保证远离原位置，定点模式校验目标空地）
	var targetX, targetY int32
	if slgMapRelocateCityAsk.GetRelocateMode() == 1 {
		var ok bool
		targetX, targetY, ok = slgMapManager.findRandomCitySpot(mapState, cityObj.HomeSectorID, clock.NowMillis()+slgMapRelocateCityAsk.GetPlayerId(), cityObj.X, cityObj.Y, 30)
		if !ok {
			return &rpcpb.SlgMapRelocateCityAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)}, nil
		}
	} else {
		targetX, targetY = slgMapRelocateCityAsk.GetTargetX(), slgMapRelocateCityAsk.GetTargetY()
		if !slgMapManager.CanPlaceFootprint(mapState, targetX, targetY, 2) {
			return &rpcpb.SlgMapRelocateCityAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)}, nil
		}
	}

	// 3. 单 Actor 内原子移动主城：旧位置广播 ObjLeave -> 新位置登记占位并广播 ObjEnter -> 立即落库
	slgMapManager.MoveCityObjAtomically(mapState, cityObj, targetX, targetY, false)
	return &rpcpb.SlgMapRelocateCityAnswer{Ok: true, NewX: targetX, NewY: targetY}, nil
}

/*
功能: ForceFlyAwayBrokenCity 城防耐久归零时将守方主城原地摘除并强制随机打飞至远离原地（≥80格）的安全区，同时异步通知 PlayerActor
*/
func (slgMapManager *SlgMapManager) ForceFlyAwayBrokenCity(mapState *mapactor.SlgMapActorState, cityObj *db.DbSlgMapObj) (int32, int32, bool) {
	// 1. 寻找远离当前坐标 ≥80 格的合法安全区落点（若外环较满则降级不限距离）
	oldX, oldY := cityObj.X, cityObj.Y
	targetX, targetY, ok := slgMapManager.findRandomCitySpot(mapState, cityObj.HomeSectorID, clock.NowMillis()+cityObj.OwnerPlayerID*17, oldX, oldY, 80)
	if !ok {
		targetX, targetY, ok = slgMapManager.findRandomCitySpot(mapState, cityObj.HomeSectorID, clock.NowMillis()+cityObj.OwnerPlayerID*31, oldX, oldY, 0)
	}
	if !ok {
		return oldX, oldY, false
	}

	// 2. 单 Actor 内原子摘旧城、重置满城防熄火并落位新坐标（旧位置立刻广播 ObjLeave 消失！）
	slgMapManager.MoveCityObjAtomically(mapState, cityObj, targetX, targetY, true)

	// 3. 异步单向通知守方 PlayerActor 更新坐标、重置满城防并投递被打飞系统邮件（严禁反向同步 Call）
	if cityObj.OwnerPlayerID > 0 {
		_ = actor.PostProto(
			playeractor.PlayerActorID{PlayerID: cityObj.OwnerPlayerID},
			&rpcpb.PlayerCityForcedRelocateAsk{
				OldX: oldX,
				OldY: oldY,
				NewX: targetX,
				NewY: targetY,
			},
		)
	}
	return targetX, targetY, true
}

/*
功能: MoveCityObjAtomically 在单 SlgMapActor 内原子完成主城旧位摘除、新位落点、满城防重置（可选）与实时广播落库
*/
func (slgMapManager *SlgMapManager) MoveCityObjAtomically(
	mapState *mapactor.SlgMapActorState,
	cityObj *db.DbSlgMapObj,
	targetX, targetY int32,
	resetWallAndFire bool,
) {
	// 1. 从旧占位索引与旧 AOI 桶移除并向旧视口观察者广播 ObjLeave
	for offsetY := int32(0); offsetY < cityObj.Footprint; offsetY++ {
		for offsetX := int32(0); offsetX < cityObj.Footprint; offsetX++ {
			delete(mapState.Tile2ObjID, maputil.TileKey(cityObj.X+offsetX, cityObj.Y+offsetY))
		}
	}
	oldCellX, oldCellY := slgMapManager.aoiCellOf(cityObj.X, cityObj.Y)
	delete(mapState.AoiCells[oldCellX][oldCellY].ObjIDs, cityObj.ObjID)
	slgMapManager.BroadcastObjLeave(mapState, oldCellX, oldCellY, cityObj.ObjID)

	// 2. 写入新坐标与状态（破城打飞时同步重置满城防与熄火）
	regionX, regionY := model.SharedTerrainMap().RegionOf(targetX, targetY)
	cityObj.X = targetX
	cityObj.Y = targetY
	cityObj.RegionX = regionX
	cityObj.RegionY = regionY
	if resetWallAndFire {
		if cityObj.MaxWallHP <= 0 {
			cityObj.MaxWallHP = maputil.CityDefaultMaxWallHP
		}
		cityObj.WallHP = cityObj.MaxWallHP
		cityObj.BurnEndMs = 0
	}
	cityObj.UpdatedAt = clock.NowMillis()

	// 3. 登记新占位索引与新 AOI 桶，广播 ObjEnter 并非阻塞唤醒异步 BulkWrite 落库
	for offsetY := int32(0); offsetY < cityObj.Footprint; offsetY++ {
		for offsetX := int32(0); offsetX < cityObj.Footprint; offsetX++ {
			mapState.Tile2ObjID[maputil.TileKey(targetX+offsetX, targetY+offsetY)] = cityObj.ObjID
		}
	}
	newCellX, newCellY := slgMapManager.aoiCellOf(targetX, targetY)
	mapState.AoiCells[newCellX][newCellY].ObjIDs[cityObj.ObjID] = true
	delete(mapState.DirtyObjIDs, cityObj.ObjID)
	delete(mapState.DeletedObjIDs, cityObj.ObjID)
	if slgMapManager.slgMapPersistManager != nil {
		slgMapManager.slgMapPersistManager.RecordObjUpdate(mapState, cityObj, true)
	}
	slgMapManager.BroadcastObjEnter(mapState, newCellX, newCellY, cityObj)

	// 4. 主城迁离旧坐标后，消除指向旧坐标的敌袭告警并遣返扑空的在途/驻防部队
	slgMapManager.handleCityMovedTroops(mapState, cityObj)
}

/*
功能: ClearAttackWarning 向指定守城玩家推送取消敌袭告警通知
*/
func (slgMapManager *SlgMapManager) ClearAttackWarning(mapState *mapactor.SlgMapActorState, defenderPlayerID int64, attackerTroopID int64) {
	if defenderPlayerID <= 0 || attackerTroopID <= 0 || slgMapManager.playerService == nil {
		return
	}
	slgMapManager.playerService.PostPlayerActorPushProto(defenderPlayerID, clientpb.MsgId_SLG_ATTACK_WARN_PUSH, &clientpb.SlgAttackWarnPush{
		ServerId:        mapState.ServerID,
		AttackerTroopId: attackerTroopID,
		Active:          false,
	})
}

/*
功能: ClearTroopAttackWarning 若部队当前指向某玩家主城且属于敌袭类型，立即取消该守方的红光告警
*/
func (slgMapManager *SlgMapManager) ClearTroopAttackWarning(mapState *mapactor.SlgMapActorState, troop *db.DbSlgTroop) {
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
	targetObj := mapState.ObjMap[troop.TargetObjID]
	if targetObj == nil || !maputil.IsCityObjType(targetObj.ObjType) || targetObj.OwnerPlayerID <= 0 {
		return
	}
	slgMapManager.ClearAttackWarning(mapState, targetObj.OwnerPlayerID, troop.TroopID)
}

/*
功能: handleCityMovedTroops 主城迁城或被打飞后，取消全部指向旧坐标的敌袭告警并让扑空在途或旧城驻防部队返城
*/
func (slgMapManager *SlgMapManager) handleCityMovedTroops(mapState *mapactor.SlgMapActorState, cityObj *db.DbSlgMapObj) {
	// 1. 扫描全图指向该主城的在途与驻防部队并逐一消除守方敌袭告警
	if cityObj == nil {
		return
	}
	terrainMap := model.SharedTerrainMap()
	nowMillis := clock.NowMillis()
	for _, troop := range mapState.TroopMap {
		if troop.TargetObjID != cityObj.ObjID {
			continue
		}
		if troop.State != int32(clientpb.SlgTroopState_SLG_TROOP_MARCHING) &&
			troop.State != int32(clientpb.SlgTroopState_SLG_TROOP_GARRISONED) {
			continue
		}
		slgMapManager.ClearAttackWarning(mapState, cityObj.OwnerPlayerID, troop.TroopID)

		// 2. 兽潮攻城扑空后直接消散，玩家部队则重算 A* 返城路径并广播最新光轨与状态
		if clientpb.SlgMarchType(troop.MarchType) == clientpb.SlgMarchType_SLG_MARCH_MONSTER_SIEGE {
			slgMapManager.RemoveTroopFromState(mapState, troop.TroopID, true)
			continue
		}
		if ownerCity := mapState.ObjMap[mapState.Player2CityObjID[troop.OwnerPlayerID]]; ownerCity != nil {
			troop.HomeCityX = ownerCity.X
			troop.HomeCityY = ownerCity.Y
		}
		startX, startY := troop.CurX100/100, troop.CurY100/100
		waypoints := model.FindPath(terrainMap, startX, startY, troop.HomeCityX, troop.HomeCityY, troop.MarchType == int32(clientpb.SlgMarchType_SLG_MARCH_SCOUT))
		speed := troop.MoveSpeedTilesPerSec
		if speed < 2.0 {
			speed = 3.0
		}
		pathDist := model.PathLengthTiles(waypoints)
		troop.State = int32(clientpb.SlgTroopState_SLG_TROOP_RETURNING)
		troop.TargetX = troop.HomeCityX
		troop.TargetY = troop.HomeCityY
		troop.TargetObjID = 0
		troop.TargetTroopID = 0
		troop.Waypoints = waypoints
		troop.WaypointIdx = 0
		troop.DepartTimeMs = nowMillis
		troop.ArriveTimeMs = nowMillis + int64(math.Max(400, pathDist/speed*1000))
		troop.LastTickMs = nowMillis
		mapState.DirtyTroopIDs[troop.TroopID] = true
		slgMapManager.SyncMarchLine(mapState, troop, false)
		cellX, cellY := slgMapManager.aoiCellOf(startX, startY)
		slgMapManager.BroadcastTroopEnter(mapState, cellX, cellY, troop)
	}
}

/*
功能: HandleSyncMapCityMeta 同步主城等级、战力、联盟标签、护盾与城墙燃烧状态并广播视口刷新
*/
func (slgMapManager *SlgMapManager) HandleSyncMapCityMeta(
	slgMapActor *mapactor.SlgMapActor,
	slgMapSyncCityMetaAsk *rpcpb.SlgMapSyncCityMetaAsk,
) (*rpcpb.SlgMapSyncCityMetaAnswer, error) {
	// 1. 定位玩家主城实体并更新昵称、联盟标签、主城等级、战力、护盾与城墙燃烧字段
	mapState := slgMapManager.ensureMapInitialized(slgMapActor)
	cityObj := mapState.ObjMap[mapState.Player2CityObjID[slgMapSyncCityMetaAsk.GetPlayerId()]]
	if cityObj == nil {
		return &rpcpb.SlgMapSyncCityMetaAnswer{Ok: true}, nil
	}
	if slgMapSyncCityMetaAsk.GetNickname() != "" {
		cityObj.OwnerName = slgMapSyncCityMetaAsk.GetNickname()
		cityObj.Name = slgMapSyncCityMetaAsk.GetNickname() + "的城堡"
	}
	cityObj.AllianceID = slgMapSyncCityMetaAsk.GetAllianceId()
	cityObj.AllianceTag = slgMapSyncCityMetaAsk.GetAllianceTag()
	if slgMapSyncCityMetaAsk.GetCastleLevel() > 0 {
		cityObj.Level = slgMapSyncCityMetaAsk.GetCastleLevel()
	}
	if slgMapSyncCityMetaAsk.GetPower() > 0 {
		cityObj.Power = slgMapSyncCityMetaAsk.GetPower()
	}
	cityObj.ShieldEndMs = slgMapSyncCityMetaAsk.GetShieldEndMs()
	if slgMapSyncCityMetaAsk.GetMaxWallHp() > 0 {
		cityObj.MaxWallHP = slgMapSyncCityMetaAsk.GetMaxWallHp()
		cityObj.WallHP = slgMapSyncCityMetaAsk.GetWallHp()
	}
	cityObj.BurnEndMs = slgMapSyncCityMetaAsk.GetBurnEndMs()
	cityObj.UpdatedAt = clock.NowMillis()
	// 2. 标记实体脏态并向所在 AOI 桶广播最新主城外观
	mapState.DirtyObjIDs[cityObj.ObjID] = true
	cellX, cellY := slgMapManager.aoiCellOf(cityObj.X, cityObj.Y)
	slgMapManager.BroadcastObjEnter(mapState, cellX, cellY, cityObj)
	return &rpcpb.SlgMapSyncCityMetaAnswer{Ok: true}, nil
}

/*
功能: HandleSubscribeMapViewport 更新玩家 30×30 纯内存 AOI 视口订阅，LOD3 下发宏观沙盘，LOD0~2 下发可见对象/部队/光轨全量快照
*/
func (slgMapManager *SlgMapManager) HandleSubscribeMapViewport(
	slgMapActor *mapactor.SlgMapActor,
	slgMapViewportSubscribeAsk *rpcpb.SlgMapViewportSubscribeAsk,
) (*rpcpb.SlgMapViewportSubscribeAnswer, error) {
	mapState := slgMapManager.ensureMapInitialized(slgMapActor)
	playerID := slgMapViewportSubscribeAsk.GetPlayerId()

	// 1. 宏观缩放层（LOD2 远景战略沙盘）：退订微观桶，加入宏观沙盘观察者集合并立刻推送宏观快照
	if slgMapViewportSubscribeAsk.GetZoomLod() >= maputil.ZoomLodMacro {
		slgMapManager.unsubscribePlayerCells(mapState, playerID)
		mapState.MacroWatchers[playerID] = true
		slgMapManager.pushMacroSnapshotToPlayers(mapState, []int64{playerID})
		return &rpcpb.SlgMapViewportSubscribeAnswer{Ok: true}, nil
	}
	delete(mapState.MacroWatchers, playerID)

	// 2. 计算视口覆盖的 30×30 AOI 桶矩形范围并差量更新订阅集合
	minCellX, minCellY := slgMapManager.aoiCellOf(slgMapViewportSubscribeAsk.GetMinX(), slgMapViewportSubscribeAsk.GetMinY())
	maxCellX, maxCellY := slgMapManager.aoiCellOf(slgMapViewportSubscribeAsk.GetMaxX(), slgMapViewportSubscribeAsk.GetMaxY())
	if maxCellX < minCellX {
		maxCellX = minCellX
	}
	if maxCellY < minCellY {
		maxCellY = minCellY
	}
	newCells := make(map[[2]int32]bool)
	for cellX := minCellX; cellX <= maxCellX; cellX++ {
		for cellY := minCellY; cellY <= maxCellY; cellY++ {
			newCells[[2]int32{cellX, cellY}] = true
		}
	}
	oldCells := mapState.WatcherCells[playerID]
	for oldCellCoord := range oldCells {
		if !newCells[oldCellCoord] {
			delete(mapState.AoiCells[oldCellCoord[0]][oldCellCoord[1]].Watchers, playerID)
		}
	}
	for newCellCoord := range newCells {
		mapState.AoiCells[newCellCoord[0]][newCellCoord[1]].Watchers[playerID] = true
	}
	mapState.WatcherCells[playerID] = newCells

	// 3. 收集所有命中桶内的静态实体、在外部队与行军光轨（纯内存 O(k) 去重汇总，零 RPC！）
	snapshot := &clientpb.SlgViewportSnapshotPush{
		ServerId:     mapState.ServerID,
		MapSize:      model.DefaultMapSize,
		ServerTimeMs: clock.NowMillis(),
	}
	seenObjs := make(map[int64]bool)
	seenTroops := make(map[int64]bool)
	seenLines := make(map[int64]bool)
	for cellCoord := range newCells {
		cell := mapState.AoiCells[cellCoord[0]][cellCoord[1]]
		for objID := range cell.ObjIDs {
			if seenObjs[objID] {
				continue
			}
			if mapObj := mapState.ObjMap[objID]; mapObj != nil {
				seenObjs[objID] = true
				snapshot.Objs = append(snapshot.Objs, slgMapManager.slgMapProtoManager.ToObjBriefProto(mapState, mapObj))
			}
		}
		for troopID := range cell.TroopIDs {
			if seenTroops[troopID] {
				continue
			}
			if troop := mapState.TroopMap[troopID]; troop != nil {
				seenTroops[troopID] = true
				snapshot.Troops = append(snapshot.Troops, slgMapManager.slgMapProtoManager.ToTroopBriefProto(mapState, troop))
			}
		}
		for troopID := range cell.PassingLineIDs {
			if seenLines[troopID] {
				continue
			}
			if lineProto := mapState.PassingLines[troopID]; lineProto != nil {
				seenLines[troopID] = true
				snapshot.Lines = append(snapshot.Lines, lineProto)
			}
		}
	}
	slgMapManager.playerService.PostPlayerActorPushProto(playerID, clientpb.MsgId_SLG_VIEWPORT_SNAPSHOT_PUSH, snapshot)
	return &rpcpb.SlgMapViewportSubscribeAnswer{Ok: true}, nil
}

/*
功能: unsubscribePlayerCells 将指定玩家从所有已订阅的微观 AOI 空间桶移除
*/
func (slgMapManager *SlgMapManager) unsubscribePlayerCells(mapState *mapactor.SlgMapActorState, playerID int64) {
	if oldCells, ok := mapState.WatcherCells[playerID]; ok {
		for cellCoord := range oldCells {
			delete(mapState.AoiCells[cellCoord[0]][cellCoord[1]].Watchers, playerID)
		}
		delete(mapState.WatcherCells, playerID)
	}
}

/*
功能: HandleQueryMapObjDetail O(1) 查询全图任意静态实体的实时详情视图
*/
func (slgMapManager *SlgMapManager) HandleQueryMapObjDetail(
	slgMapActor *mapactor.SlgMapActor,
	slgMapObjDetailAsk *rpcpb.SlgMapObjDetailAsk,
) (*rpcpb.SlgMapObjDetailAnswer, error) {
	mapState := slgMapManager.ensureMapInitialized(slgMapActor)
	mapObj := mapState.ObjMap[slgMapObjDetailAsk.GetObjId()]
	if mapObj == nil {
		return &rpcpb.SlgMapObjDetailAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_INVALID)}, nil
	}
	detailBytes, _ := proto.Marshal(slgMapManager.slgMapProtoManager.BuildObjDetailProto(mapState, mapObj))
	return &rpcpb.SlgMapObjDetailAnswer{Ok: true, PayloadRaw: detailBytes}, nil
}

/*
功能: HandleSearchNearestMapObj 全图搜索距离起点最近的指定类型与等级实体
*/
func (slgMapManager *SlgMapManager) HandleSearchNearestMapObj(
	slgMapActor *mapactor.SlgMapActor,
	slgMapSearchNearestAsk *rpcpb.SlgMapSearchNearestAsk,
) (*rpcpb.SlgMapSearchNearestAnswer, error) {
	// 1. 确定搜索原点坐标（未指定时回退为玩家当前主城坐标）
	mapState := slgMapManager.ensureMapInitialized(slgMapActor)
	originX, originY := slgMapSearchNearestAsk.GetOriginX(), slgMapSearchNearestAsk.GetOriginY()
	if originX == 0 && originY == 0 {
		if cityObj := mapState.ObjMap[mapState.Player2CityObjID[slgMapSearchNearestAsk.GetPlayerId()]]; cityObj != nil {
			originX, originY = cityObj.X, cityObj.Y
		}
	}
	// 2. 遍历全图静态实体筛选匹配类型与等级且欧氏距离最近的目标并序列化返回
	var bestObj *db.DbSlgMapObj
	bestDist := math.MaxFloat64
	for _, mapObj := range mapState.ObjMap {
		if mapObj.ObjType != slgMapSearchNearestAsk.GetObjType() {
			continue
		}
		if slgMapSearchNearestAsk.GetLevel() > 0 && mapObj.Level != slgMapSearchNearestAsk.GetLevel() {
			continue
		}
		distance := math.Hypot(float64(mapObj.X-originX), float64(mapObj.Y-originY))
		if distance < bestDist {
			bestDist = distance
			bestObj = mapObj
		}
	}
	if bestObj == nil {
		return &rpcpb.SlgMapSearchNearestAnswer{Ok: false}, nil
	}
	briefBytes, _ := proto.Marshal(slgMapManager.slgMapProtoManager.ToObjBriefProto(mapState, bestObj))
	return &rpcpb.SlgMapSearchNearestAnswer{Ok: true, PayloadRaw: briefBytes}, nil
}

/*
功能: HandleQueryMapWonderInfo 汇总全服王座、关隘与圣坛占领归属信息
*/
func (slgMapManager *SlgMapManager) HandleQueryMapWonderInfo(
	slgMapActor *mapactor.SlgMapActor,
	_ *rpcpb.SlgMapWonderInfoAsk,
) (*rpcpb.SlgMapWonderInfoAnswer, error) {
	// 1. 遍历全图静态实体筛选战略节点并提取王座占领者信息
	mapState := slgMapManager.ensureMapInitialized(slgMapActor)
	slgWonderInfoResp := &clientpb.SlgWonderInfoResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		ServerId: mapState.ServerID,
	}
	for _, mapObj := range mapState.ObjMap {
		if mapObj.ObjType < 8 || mapObj.ObjType > 12 {
			continue
		}
		strategicNode := &clientpb.SlgStrategicNode{
			ObjId:             mapObj.ObjID,
			ObjType:           clientpb.SlgMapObjType(mapObj.ObjType),
			Name:              mapObj.Name,
			X:                 mapObj.X,
			Y:                 mapObj.Y,
			OwnerAllianceId:   mapObj.AllianceID,
			OwnerAllianceName: mapObj.AllianceName,
		}
		slgWonderInfoResp.Nodes = append(slgWonderInfoResp.Nodes, strategicNode)
		if mapObj.ObjType == int32(clientpb.SlgMapObjType_SLG_MAP_OBJ_WONDER) && mapObj.AllianceID > 0 {
			slgWonderInfoResp.KingPlayerId = mapObj.OwnerPlayerID
			slgWonderInfoResp.KingNickname = mapObj.OwnerName
			slgWonderInfoResp.KingAllianceId = mapObj.AllianceID
			slgWonderInfoResp.KingAllianceName = mapObj.AllianceName
			slgWonderInfoResp.OccupyStartMs = mapObj.OccupyStartMs
		}
	}
	// 2. 序列化奇观与战略节点响应载荷并返回
	wonderInfoBytes, _ := proto.Marshal(slgWonderInfoResp)
	return &rpcpb.SlgMapWonderInfoAnswer{Ok: true, PayloadRaw: wonderInfoBytes}, nil
}

/*
功能: HandlePlaceMapAllianceFlag 校验占地并在大地图放置联盟领地旗帜或联盟要塞
*/
func (slgMapManager *SlgMapManager) HandlePlaceMapAllianceFlag(
	slgMapActor *mapactor.SlgMapActor,
	slgMapPlaceFlagAsk *rpcpb.SlgMapPlaceFlagAsk,
) (*rpcpb.SlgMapPlaceFlagAnswer, error) {
	// 1. 按建筑类型确定占地尺寸与名称并校验目标坐标可落位
	mapState := slgMapManager.ensureMapInitialized(slgMapActor)
	footprint := int32(1)
	name := "[" + slgMapPlaceFlagAsk.GetAllianceTag() + "]联盟旗帜"
	if slgMapPlaceFlagAsk.GetObjType() == 9 {
		footprint = 2
		name = "[" + slgMapPlaceFlagAsk.GetAllianceTag() + "]联盟要塞"
	}
	if !slgMapManager.CanPlaceFootprint(mapState, slgMapPlaceFlagAsk.GetX(), slgMapPlaceFlagAsk.GetY(), footprint) {
		return &rpcpb.SlgMapPlaceFlagAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)}, nil
	}
	// 2. 分配实体 ID、构造联盟旗帜/要塞实体并落位入图、异步落盘与广播出现
	objID, err := slgMapManager.idService.NextMapObjID()
	if err != nil {
		return &rpcpb.SlgMapPlaceFlagAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	regionX, regionY := model.SharedTerrainMap().RegionOf(slgMapPlaceFlagAsk.GetX(), slgMapPlaceFlagAsk.GetY())
	flagObj := &db.DbSlgMapObj{
		ObjID:                 objID,
		ObjType:               slgMapPlaceFlagAsk.GetObjType(),
		ConfigID:              slgMapPlaceFlagAsk.GetObjType(),
		RegionX:               regionX,
		RegionY:               regionY,
		X:                     slgMapPlaceFlagAsk.GetX(),
		Y:                     slgMapPlaceFlagAsk.GetY(),
		Footprint:             footprint,
		Level:                 1,
		Name:                  name,
		OwnerPlayerID:         slgMapPlaceFlagAsk.GetPlayerId(),
		OwnerName:             slgMapPlaceFlagAsk.GetNickname(),
		AllianceID:            slgMapPlaceFlagAsk.GetAllianceId(),
		AllianceTag:           slgMapPlaceFlagAsk.GetAllianceTag(),
		AllianceName:          slgMapPlaceFlagAsk.GetAllianceTag(),
		HomeSectorID:          slgMapPlaceFlagAsk.GetHomeSectorId(),
		BuildProgressPermille: 100,
		MonsterTroops:         1500,
		MonsterMaxTroops:      1500,
		MonsterAtk:            150,
		MonsterDef:            140,
		UpdatedAt:             clock.NowMillis(),
	}
	slgMapManager.AddObjToState(mapState, flagObj, true)
	cellX, cellY := slgMapManager.aoiCellOf(flagObj.X, flagObj.Y)
	slgMapManager.BroadcastObjEnter(mapState, cellX, cellY, flagObj)
	return &rpcpb.SlgMapPlaceFlagAnswer{Ok: true, ObjId: objID}, nil
}

/*
功能: HandleCountMapPlayerTroops O(n) 统计指定玩家当前在大地图全部在外部队数量
*/
func (slgMapManager *SlgMapManager) HandleCountMapPlayerTroops(
	slgMapActor *mapactor.SlgMapActor,
	slgMapCountPlayerTroopsAsk *rpcpb.SlgMapCountPlayerTroopsAsk,
) (*rpcpb.SlgMapCountPlayerTroopsAnswer, error) {
	mapState := slgMapManager.ensureMapInitialized(slgMapActor)
	return &rpcpb.SlgMapCountPlayerTroopsAnswer{Ok: true, Count: slgMapManager.countPlayerTroops(mapState, slgMapCountPlayerTroopsAsk.GetPlayerId())}, nil
}

/*
功能: countPlayerTroops 统计玩家在当前大地图中的在外部队总数
*/
func (slgMapManager *SlgMapManager) countPlayerTroops(mapState *mapactor.SlgMapActorState, playerID int64) int32 {
	var count int32
	for _, troop := range mapState.TroopMap {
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
	mapState := slgMapManager.ensureMapInitialized(slgMapActor)
	if len(mapState.MacroWatchers) == 0 {
		return &rpcpb.SlgMapMacroTickAnswer{Ok: true}, nil
	}
	// 2. 收集全部宏观观察者 ID 并批量推送最新战略沙盘快照
	playerIDs := make([]int64, 0, len(mapState.MacroWatchers))
	for playerID := range mapState.MacroWatchers {
		playerIDs = append(playerIDs, playerID)
	}
	slgMapManager.pushMacroSnapshotToPlayers(mapState, playerIDs)
	return &rpcpb.SlgMapMacroTickAnswer{Ok: true}, nil
}

/*
功能: pushMacroSnapshotToPlayers 构造宏观沙盘快照并附带各自己方主城定位点推送至目标在线玩家列表
*/
func (slgMapManager *SlgMapManager) pushMacroSnapshotToPlayers(mapState *mapactor.SlgMapActorState, playerIDs []int64) {
	if len(playerIDs) == 0 || slgMapManager.playerService == nil {
		return
	}
	baseSnapshot := slgMapManager.slgMapProtoManager.BuildMacroSnapshotProto(mapState)
	baseBytes, err := proto.Marshal(baseSnapshot)
	if err != nil {
		return
	}
	for _, playerID := range playerIDs {
		cityObjID := mapState.Player2CityObjID[playerID]
		cityObj := mapState.ObjMap[cityObjID]
		if cityObj == nil {
			slgMapManager.playerService.PostPlayerActorPushRaw(playerID, int32(clientpb.MsgId_SLG_MACRO_MAP_PUSH), baseBytes)
			continue
		}
		// 附带玩家己方主城定位热点（hotspot_type=5）便于远景沙盘快速识别自己所在位置
		personalHotspots := make([]*clientpb.SlgMacroHotspot, 0, len(baseSnapshot.Hotspots)+1)
		personalHotspots = append(personalHotspots, baseSnapshot.Hotspots...)
		personalHotspots = append(personalHotspots, &clientpb.SlgMacroHotspot{
			HotspotType:     maputil.MacroHotspotMyCity,
			X:               cityObj.X,
			Y:               cityObj.Y,
			Label:           "我的主城",
			OwnerAllianceId: cityObj.AllianceID,
		})
		personalBytes, marshalErr := proto.Marshal(&clientpb.SlgMacroMapPush{
			ServerId:     baseSnapshot.ServerId,
			Territories:  baseSnapshot.Territories,
			Hotspots:     personalHotspots,
			ServerTimeMs: baseSnapshot.ServerTimeMs,
		})
		if marshalErr != nil {
			continue
		}
		slgMapManager.playerService.PostPlayerActorPushRaw(playerID, int32(clientpb.MsgId_SLG_MACRO_MAP_PUSH), personalBytes)
	}
}

/*
功能: FlushDirtyToMongo 在 SlgMapActor 内微秒级深拷贝高频脏实体与脏部队快照至异步缓冲区（零阻塞大地图主循环）
*/
func (slgMapManager *SlgMapManager) FlushDirtyToMongo(mapState *mapactor.SlgMapActorState) {
	if slgMapManager.slgMapPersistManager == nil {
		mapState.DirtyObjIDs = make(map[int64]bool)
		mapState.DeletedObjIDs = make(map[int64]bool)
		mapState.DirtyTroopIDs = make(map[int64]bool)
		mapState.DeletedTroopIDs = make(map[int64]bool)
		return
	}
	slgMapManager.slgMapPersistManager.SyncDirtyStateToBuffers(mapState, false)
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
		slgMapManager.slgMapPersistManager.StopAndDrain(slgMapActor.State)
	}
	slgMapActor.Close()
	return &rpcpb.SlgMapShutdownAnswer{Ok: true}, nil
}

/*
功能: SyncMarchLine 纯内存 DDA 光栅化同步或移除行军光轨至途径的 30×30 AOI 桶并广播给观察者
*/
func (slgMapManager *SlgMapManager) SyncMarchLine(mapState *mapactor.SlgMapActorState, troop *db.DbSlgTroop, remove bool) {
	// 1. 清理该部队旧光轨占用的 AOI 桶，记录受影响观察者
	affectedWatchers := make(map[int64]bool)
	if oldCells, exists := mapState.LineCells[troop.TroopID]; exists {
		for _, cellCoord := range oldCells {
			cell := mapState.AoiCells[cellCoord[0]][cellCoord[1]]
			delete(cell.PassingLineIDs, troop.TroopID)
			for watcherID := range cell.Watchers {
				affectedWatchers[watcherID] = true
			}
		}
		delete(mapState.LineCells, troop.TroopID)
	}
	if remove {
		delete(mapState.PassingLines, troop.TroopID)
		slgMapManager.pushDeltaToWatchers(affectedWatchers, &clientpb.SlgMapDeltaPush{
			ServerId:     mapState.ServerID,
			LeaveLineIds: []int64{troop.TroopID},
			ServerTimeMs: clock.NowMillis(),
		})
		return
	}

	// 2. 光栅化最新行军折线并登记至对应 30×30 AOI 桶，增量广播行军光轨
	newCells := model.RasterizeGlobalAoiCells(troop.Waypoints, model.DefaultMapSize, model.DefaultAoiCell)
	lineProto := slgMapManager.slgMapProtoManager.ToMarchLineProto(troop)
	mapState.PassingLines[troop.TroopID] = lineProto
	mapState.LineCells[troop.TroopID] = newCells
	for _, cellCoord := range newCells {
		cell := mapState.AoiCells[cellCoord[0]][cellCoord[1]]
		cell.PassingLineIDs[troop.TroopID] = true
		for watcherID := range cell.Watchers {
			affectedWatchers[watcherID] = true
		}
	}
	slgMapManager.pushDeltaToWatchers(affectedWatchers, &clientpb.SlgMapDeltaPush{
		ServerId:     mapState.ServerID,
		EnterLines:   []*clientpb.SlgMarchLine{lineProto},
		ServerTimeMs: clock.NowMillis(),
	})
}

/*
功能: pushDeltaToWatchers 向去重后的在线观察者集合批量推送大地图增量 Delta
*/
func (slgMapManager *SlgMapManager) pushDeltaToWatchers(watchers map[int64]bool, slgMapDeltaPush *clientpb.SlgMapDeltaPush) {
	if len(watchers) == 0 || slgMapManager.playerService == nil {
		return
	}
	deltaBytes, err := proto.Marshal(slgMapDeltaPush)
	if err != nil {
		return
	}
	for playerID := range watchers {
		slgMapManager.playerService.PostPlayerActorPushRaw(playerID, int32(clientpb.MsgId_SLG_MAP_DELTA_PUSH), deltaBytes)
	}
}

/*
功能: BroadcastObjEnter 向实体所在 AOI 桶在线观察者广播实体出现或状态更新增量
*/
func (slgMapManager *SlgMapManager) BroadcastObjEnter(mapState *mapactor.SlgMapActorState, cellX, cellY int32, mapObj *db.DbSlgMapObj) {
	slgMapManager.pushDeltaToWatchers(mapState.AoiCells[cellX][cellY].Watchers, &clientpb.SlgMapDeltaPush{
		ServerId:     mapState.ServerID,
		EnterObjs:    []*clientpb.SlgMapObjBrief{slgMapManager.slgMapProtoManager.ToObjBriefProto(mapState, mapObj)},
		ServerTimeMs: clock.NowMillis(),
	})
}

/*
功能: BroadcastObjLeave 向实体所在 AOI 桶在线观察者广播实体消失增量
*/
func (slgMapManager *SlgMapManager) BroadcastObjLeave(mapState *mapactor.SlgMapActorState, cellX, cellY int32, objID int64) {
	slgMapManager.pushDeltaToWatchers(mapState.AoiCells[cellX][cellY].Watchers, &clientpb.SlgMapDeltaPush{
		ServerId:     mapState.ServerID,
		LeaveObjIds:  []int64{objID},
		ServerTimeMs: clock.NowMillis(),
	})
}

/*
功能: BroadcastTroopEnter 向部队所在 AOI 桶在线观察者广播部队出现或移动增量
*/
func (slgMapManager *SlgMapManager) BroadcastTroopEnter(mapState *mapactor.SlgMapActorState, cellX, cellY int32, troop *db.DbSlgTroop) {
	slgMapManager.pushDeltaToWatchers(mapState.AoiCells[cellX][cellY].Watchers, &clientpb.SlgMapDeltaPush{
		ServerId:     mapState.ServerID,
		EnterTroops:  []*clientpb.SlgTroopBrief{slgMapManager.slgMapProtoManager.ToTroopBriefProto(mapState, troop)},
		ServerTimeMs: clock.NowMillis(),
	})
}

/*
功能: BroadcastTroopLeave 向部队所在 AOI 桶在线观察者广播部队消失增量
*/
func (slgMapManager *SlgMapManager) BroadcastTroopLeave(mapState *mapactor.SlgMapActorState, cellX, cellY int32, troopID int64) {
	slgMapManager.pushDeltaToWatchers(mapState.AoiCells[cellX][cellY].Watchers, &clientpb.SlgMapDeltaPush{
		ServerId:      mapState.ServerID,
		LeaveTroopIds: []int64{troopID},
		ServerTimeMs:  clock.NowMillis(),
	})
}

/*
功能: CollectNineGridWatchers 收集中心 AOI 桶及周边九宫格内全部在线观察者（纯内存 O(9)，零跨块边界！）
*/
func (slgMapManager *SlgMapManager) CollectNineGridWatchers(mapState *mapactor.SlgMapActorState, x, y int32) map[int64]bool {
	// 1. 定位中心坐标所属的 AOI 空间桶索引
	cellX, cellY := slgMapManager.aoiCellOf(x, y)
	watchers := make(map[int64]bool)
	// 2. 遍历中心桶及周边 8 个相邻桶，合并去重全部在线观察者
	for offsetX := int32(-1); offsetX <= 1; offsetX++ {
		for offsetY := int32(-1); offsetY <= 1; offsetY++ {
			neighborCellX, neighborCellY := cellX+offsetX, cellY+offsetY
			if neighborCellX >= 0 && neighborCellX < model.DefaultAoiGrid && neighborCellY >= 0 && neighborCellY < model.DefaultAoiGrid {
				for playerID := range mapState.AoiCells[neighborCellX][neighborCellY].Watchers {
					watchers[playerID] = true
				}
			}
		}
	}
	return watchers
}
