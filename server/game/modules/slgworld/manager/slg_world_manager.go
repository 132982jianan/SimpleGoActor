package manager

import (
	"encoding/json"
	"math"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/player"
	regionactor "simplegoactor/server/game/modules/slgregion/actor"
	regionmodel "simplegoactor/server/game/modules/slgregion/model"
	worldactor "simplegoactor/server/game/modules/slgworld/actor"
	"simplegoactor/server/game/modules/slgworld/model"
)

/*
在 SlgWorldCoordActor 邮箱内协调全图 36 个 Region（严格遵守单向 DAG：Coord -> Region）
*/
type SlgWorldManager struct {
	appConfig     *config.AppConfig     `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	actorManager  *actor.ActorManager   `inject:""` //直接向 36 块 SlgRegionActor 发起显式同步/异步邮箱调用
	idService     *id.IDService         `inject:""` //生成全局唯一的玩家、联盟、邮件、部队、战局等雪花 ID
	playerService *player.PlayerService `inject:""` //向在线玩家下发大地图视口与宏观沙盘推送消息
}

/*
功能: ensureCoordState 确保大地图全局协调者内存索引表已初始化
*/
func ensureCoordState(state *worldactor.SlgWorldCoordActorState) {
	if state.Player2CityMap == nil {
		state.Player2CityMap = make(map[int64]*model.CityRoute)
	}
	if state.ObjID2RegionMap == nil {
		state.ObjID2RegionMap = make(map[int64][2]int32)
	}
	if state.PlayerSubRegions == nil {
		state.PlayerSubRegions = make(map[int64][][2]int32)
	}
	if state.MacroWatchers == nil {
		state.MacroWatchers = make(map[int64]bool)
	}
}

/*
功能: regionActorID 构造本服指定坐标块 (rx, ry) 的 SlgRegionActorID
*/
func (slgWorldManager *SlgWorldManager) regionActorID(rx, ry int32) regionactor.SlgRegionActorID {
	return regionactor.SlgRegionActorID{
		ServerID: slgWorldManager.appConfig.Node.EffectiveServerID(),
		RX:       rx,
		RY:       ry,
	}
}

/*
功能: candidateSpawnRegions 按区服模式与归属本服ID分配候选落城 Region（KvK 5阵营均匀分布于战场外环）
*/
func (slgWorldManager *SlgWorldManager) candidateSpawnRegions(homeSectorID int32) [][2]int32 {
	if slgWorldManager.appConfig != nil && slgWorldManager.appConfig.Node.IsKvkMode() {
		switch homeSectorID {
		case 1:
			return [][2]int32{{0, 2}, {0, 3}, {0, 1}, {1, 2}}
		case 2:
			return [][2]int32{{5, 2}, {5, 3}, {5, 1}, {4, 2}}
		case 3:
			return [][2]int32{{2, 0}, {3, 0}, {1, 0}, {2, 1}}
		case 4:
			return [][2]int32{{2, 5}, {3, 5}, {4, 5}, {3, 4}}
		default:
			return [][2]int32{{0, 0}, {5, 0}, {0, 5}, {5, 5}}
		}
	}
	return [][2]int32{
		{0, 0}, {5, 0}, {0, 5}, {5, 5},
		{1, 0}, {4, 0}, {0, 1}, {5, 1},
		{0, 4}, {5, 4}, {1, 5}, {4, 5},
	}
}

/*
功能: HandleEnsureWorldCity 幂等确保玩家在当前服拥有唯一主城（防孤儿无城、防双城）
*/
func (slgWorldManager *SlgWorldManager) HandleEnsureWorldCity(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldEnsureCityAsk,
) (*rpcpb.SlgWorldEnsureCityAnswer, error) {
	// 1. 若已有主城索引则幂等直接返回
	ensureCoordState(slgWorldCoordActor.State)
	if existing, ok := slgWorldCoordActor.State.Player2CityMap[ask.GetPlayerId()]; ok {
		return &rpcpb.SlgWorldEnsureCityAnswer{
			Ok:        true,
			CityObjId: existing.ObjID,
			X:         existing.X,
			Y:         existing.Y,
		}, nil
	}

	// 2. 依次尝试候选安全区 Region 落城并记录主城路由索引
	candidates := slgWorldManager.candidateSpawnRegions(ask.GetHomeSectorId())
	startIdx := int(ask.GetPlayerId() % int64(len(candidates)))
	if startIdx < 0 {
		startIdx = 0
	}
	for i := 0; i < len(candidates); i++ {
		reg := candidates[(startIdx+i)%len(candidates)]
		ans, err := actor.CallProtoWith[*rpcpb.SlgRegionPlaceCityAnswer](
			slgWorldManager.actorManager,
			slgWorldManager.regionActorID(reg[0], reg[1]),
			&rpcpb.SlgRegionPlaceCityAsk{
				ObjId:        ask.GetExistingObj(),
				PlayerId:     ask.GetPlayerId(),
				Nickname:     ask.GetNickname(),
				AllianceId:   ask.GetAllianceId(),
				AllianceTag:  ask.GetAllianceTag(),
				HomeSectorId: ask.GetHomeSectorId(),
				CastleLevel:  ask.GetCastleLevel(),
				Power:        ask.GetPower(),
			},
		)
		if err == nil && ans != nil && ans.GetOk() {
			slgWorldCoordActor.State.Player2CityMap[ask.GetPlayerId()] = &model.CityRoute{
				PlayerID: ask.GetPlayerId(),
				ObjID:    ans.GetObjId(),
				X:        ans.GetX(),
				Y:        ans.GetY(),
				RX:       reg[0],
				RY:       reg[1],
			}
			slgWorldCoordActor.State.ObjID2RegionMap[ans.GetObjId()] = reg
			return &rpcpb.SlgWorldEnsureCityAnswer{
				Ok:        true,
				CityObjId: ans.GetObjId(),
				X:         ans.GetX(),
				Y:         ans.GetY(),
			}, nil
		}
	}
	return &rpcpb.SlgWorldEnsureCityAnswer{Ok: false}, nil
}

/*
功能: HandleRemoveWorldCity 迁服或 KvK 返乡摘除主城（可选二次校验全图无外出行军）
*/
func (slgWorldManager *SlgWorldManager) HandleRemoveWorldCity(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldRemoveCityAsk,
) (*rpcpb.SlgWorldRemoveCityAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	if ask.GetCheckMarch() {
		if slgWorldManager.countPlayerTroopsAcrossRegions(ask.GetPlayerId()) > 0 {
			return &rpcpb.SlgWorldRemoveCityAnswer{
				Ok:        false,
				ErrorCode: int32(clientpb.ErrorCode_SLG_MIGRATE_HAS_ACTIVE_MARCH),
			}, nil
		}
	}
	route, ok := slgWorldCoordActor.State.Player2CityMap[ask.GetPlayerId()]
	if !ok {
		return &rpcpb.SlgWorldRemoveCityAnswer{Ok: true}, nil
	}
	_, _ = actor.CallProtoWith[*rpcpb.SlgRegionRemoveObjAnswer](
		slgWorldManager.actorManager,
		slgWorldManager.regionActorID(route.RX, route.RY),
		&rpcpb.SlgRegionRemoveObjAsk{ObjId: route.ObjID},
	)
	delete(slgWorldCoordActor.State.Player2CityMap, ask.GetPlayerId())
	delete(slgWorldCoordActor.State.ObjID2RegionMap, route.ObjID)
	return &rpcpb.SlgWorldRemoveCityAnswer{Ok: true}, nil
}

/*
功能: HandleSetWorldCityShadow 设置或解除本服主城跨服免战虚影（CROSS_WAR_SHADOW）
*/
func (slgWorldManager *SlgWorldManager) HandleSetWorldCityShadow(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldSetShadowAsk,
) (*rpcpb.SlgWorldSetShadowAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	route, ok := slgWorldCoordActor.State.Player2CityMap[ask.GetPlayerId()]
	if !ok {
		return &rpcpb.SlgWorldSetShadowAnswer{Ok: true}, nil
	}
	_, _ = actor.CallProtoWith[*rpcpb.SlgRegionSetShadowAnswer](
		slgWorldManager.actorManager,
		slgWorldManager.regionActorID(route.RX, route.RY),
		&rpcpb.SlgRegionSetShadowAsk{
			ObjId:       route.ObjID,
			CrossShadow: ask.GetCrossShadow(),
		},
	)
	return &rpcpb.SlgWorldSetShadowAnswer{Ok: true}, nil
}

/*
功能: HandleRelocateWorldCity 随机/定点/新手主城迁城（跨 Region 安全迁移，先新落城再摘旧城）
*/
func (slgWorldManager *SlgWorldManager) HandleRelocateWorldCity(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldRelocateCityAsk,
) (*rpcpb.SlgWorldRelocateCityAnswer, error) {
	// 1. 校验无在外部队并确定目标迁城坐标与目标 Region
	ensureCoordState(slgWorldCoordActor.State)
	if slgWorldManager.countPlayerTroopsAcrossRegions(ask.GetPlayerId()) > 0 {
		return &rpcpb.SlgWorldRelocateCityAnswer{
			Ok:        false,
			ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_HAS_MARCH),
		}, nil
	}
	route, ok := slgWorldCoordActor.State.Player2CityMap[ask.GetPlayerId()]
	if !ok {
		return &rpcpb.SlgWorldRelocateCityAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_INVALID)}, nil
	}
	tm := model.SharedTerrainMap()
	var dstRX, dstRY, dstX, dstY int32
	if ask.GetRelocateMode() == 1 {
		cands := slgWorldManager.candidateSpawnRegions(1)
		pick := cands[int(clock.NowMillis()%int64(len(cands)))]
		dstRX, dstRY = pick[0], pick[1]
	} else {
		dstX, dstY = ask.GetTargetX(), ask.GetTargetY()
		if !tm.IsFootprintPassable(dstX, dstY, 2) {
			return &rpcpb.SlgWorldRelocateCityAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)}, nil
		}
		dstRX, dstRY = tm.RegionOf(dstX, dstY)
	}

	// 2. 同 Region 先摘旧再落新，跨 Region 先落新再摘旧，失败回滚
	oldObjID := route.ObjID
	oldRX, oldRY := route.RX, route.RY
	if dstRX == oldRX && dstRY == oldRY {
		_, _ = actor.CallProtoWith[*rpcpb.SlgRegionRemoveObjAnswer](
			slgWorldManager.actorManager,
			slgWorldManager.regionActorID(oldRX, oldRY),
			&rpcpb.SlgRegionRemoveObjAsk{ObjId: oldObjID},
		)
	}
	placeAns, err := actor.CallProtoWith[*rpcpb.SlgRegionPlaceCityAnswer](
		slgWorldManager.actorManager,
		slgWorldManager.regionActorID(dstRX, dstRY),
		&rpcpb.SlgRegionPlaceCityAsk{
			ObjId:       oldObjID,
			PlayerId:    ask.GetPlayerId(),
			TargetX:     dstX,
			TargetY:     dstY,
			CastleLevel: 1,
		},
	)
	if err != nil || placeAns == nil || !placeAns.GetOk() {
		if dstRX == oldRX && dstRY == oldRY {
			_, _ = actor.CallProtoWith[*rpcpb.SlgRegionPlaceCityAnswer](
				slgWorldManager.actorManager,
				slgWorldManager.regionActorID(oldRX, oldRY),
				&rpcpb.SlgRegionPlaceCityAsk{
					ObjId:    oldObjID,
					PlayerId: ask.GetPlayerId(),
					TargetX:  route.X,
					TargetY:  route.Y,
				},
			)
		}
		return &rpcpb.SlgWorldRelocateCityAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)}, nil
	}
	if dstRX != oldRX || dstRY != oldRY {
		_, _ = actor.CallProtoWith[*rpcpb.SlgRegionRemoveObjAnswer](
			slgWorldManager.actorManager,
			slgWorldManager.regionActorID(oldRX, oldRY),
			&rpcpb.SlgRegionRemoveObjAsk{ObjId: oldObjID},
		)
	}

	// 3. 更新全服主城路由索引并返回新坐标
	route.ObjID = placeAns.GetObjId()
	route.X = placeAns.GetX()
	route.Y = placeAns.GetY()
	route.RX = dstRX
	route.RY = dstRY
	slgWorldCoordActor.State.ObjID2RegionMap[placeAns.GetObjId()] = [2]int32{dstRX, dstRY}
	return &rpcpb.SlgWorldRelocateCityAnswer{Ok: true, NewX: placeAns.GetX(), NewY: placeAns.GetY()}, nil
}

/*
功能: HandleSyncWorldCityMeta 同步主城外观元数据（等级/战力/联盟/护盾/燃烧）至所属 Region
*/
func (slgWorldManager *SlgWorldManager) HandleSyncWorldCityMeta(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldSyncCityMetaAsk,
) (*rpcpb.SlgWorldSyncCityMetaAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	route, ok := slgWorldCoordActor.State.Player2CityMap[ask.GetPlayerId()]
	if !ok {
		return &rpcpb.SlgWorldSyncCityMetaAnswer{Ok: true}, nil
	}
	_ = slgWorldManager.actorManager.PostProto(
		slgWorldManager.regionActorID(route.RX, route.RY),
		&rpcpb.SlgRegionSyncCityMetaAsk{
			ObjId:       route.ObjID,
			Nickname:    ask.GetNickname(),
			AllianceId:  ask.GetAllianceId(),
			AllianceTag: ask.GetAllianceTag(),
			CastleLevel: ask.GetCastleLevel(),
			Power:       ask.GetPower(),
			ShieldEndMs: ask.GetShieldEndMs(),
			WallHp:      ask.GetWallHp(),
			MaxWallHp:   ask.GetMaxWallHp(),
			BurnEndMs:   ask.GetBurnEndMs(),
		},
	)
	return &rpcpb.SlgWorldSyncCityMetaAnswer{Ok: true}, nil
}

/*
功能: HandleSubscribeWorldViewport 协调玩家大地图视口订阅与 AOI 初始快照聚合（支持穿云宏观层自动切换）
*/
func (slgWorldManager *SlgWorldManager) HandleSubscribeWorldViewport(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldViewportSubscribeAsk,
) (*rpcpb.SlgWorldViewportSubscribeAnswer, error) {
	// 1. 远景穿云战略沙盘层 (zoomLod >= 2)：退订高频 Region 桶并下发宏观态势快照
	ensureCoordState(slgWorldCoordActor.State)
	playerID := ask.GetPlayerId()
	if ask.GetZoomLod() >= 2 {
		for _, oldReg := range slgWorldCoordActor.State.PlayerSubRegions[playerID] {
			_ = slgWorldManager.actorManager.PostProto(
				slgWorldManager.regionActorID(oldReg[0], oldReg[1]),
				&rpcpb.SlgRegionSubscribeViewportAsk{PlayerId: playerID, Unsub: true},
			)
		}
		delete(slgWorldCoordActor.State.PlayerSubRegions, playerID)
		slgWorldCoordActor.State.MacroWatchers[playerID] = true
		slgWorldManager.pushMacroSnapshotToPlayers(slgWorldCoordActor.State, []int64{playerID})
		return &rpcpb.SlgWorldViewportSubscribeAnswer{Ok: true}, nil
	}

	// 2. 计算视口覆盖的 Region 集合并退订已离开视口的旧 Region
	delete(slgWorldCoordActor.State.MacroWatchers, playerID)
	tm := model.SharedTerrainMap()
	minRX, minRY := tm.RegionOf(ask.GetMinX()-10, ask.GetMinY()-10)
	maxRX, maxRY := tm.RegionOf(ask.GetMaxX()+10, ask.GetMaxY()+10)
	newRegSet := make(map[[2]int32]bool)
	newRegs := make([][2]int32, 0, 4)
	for rx := minRX; rx <= maxRX; rx++ {
		for ry := minRY; ry <= maxRY; ry++ {
			rk := [2]int32{rx, ry}
			newRegSet[rk] = true
			newRegs = append(newRegs, rk)
		}
	}
	for _, oldReg := range slgWorldCoordActor.State.PlayerSubRegions[playerID] {
		if !newRegSet[oldReg] {
			_ = slgWorldManager.actorManager.PostProto(
				slgWorldManager.regionActorID(oldReg[0], oldReg[1]),
				&rpcpb.SlgRegionSubscribeViewportAsk{PlayerId: playerID, Unsub: true},
			)
		}
	}
	slgWorldCoordActor.State.PlayerSubRegions[playerID] = newRegs

	// 3. 并行聚合各命中 Region 的视口快照并一次性推送给客户端
	merged := &clientpb.SlgViewportSnapshotPush{
		ServerId:     slgWorldManager.appConfig.Node.EffectiveServerID(),
		MapSize:      worldmodelSize(),
		ServerTimeMs: clock.NowMillis(),
	}
	seenLine := make(map[int64]bool)
	for _, rk := range newRegs {
		ans, err := actor.CallProtoWith[*rpcpb.SlgRegionSubscribeViewportAnswer](
			slgWorldManager.actorManager,
			slgWorldManager.regionActorID(rk[0], rk[1]),
			&rpcpb.SlgRegionSubscribeViewportAsk{
				PlayerId: playerID,
				MinX:     ask.GetMinX(),
				MinY:     ask.GetMinY(),
				MaxX:     ask.GetMaxX(),
				MaxY:     ask.GetMaxY(),
			},
		)
		if err == nil && ans != nil && ans.GetOk() {
			var part clientpb.SlgViewportSnapshotPush
			if proto.Unmarshal(ans.GetPayloadRaw(), &part) == nil {
				merged.Objs = append(merged.Objs, part.GetObjs()...)
				merged.Troops = append(merged.Troops, part.GetTroops()...)
				for _, lineProto := range part.GetLines() {
					if !seenLine[lineProto.GetTroopId()] {
						seenLine[lineProto.GetTroopId()] = true
						merged.Lines = append(merged.Lines, lineProto)
					}
				}
			}
		}
	}
	slgWorldManager.playerService.PushProtoToPlayer(playerID, clientpb.MsgId_SLG_VIEWPORT_SNAPSHOT_PUSH, merged)
	return &rpcpb.SlgWorldViewportSubscribeAnswer{Ok: true}, nil
}

/*
功能: HandleQueryWorldObjDetail 跨 Region 定位并查询单个大地图静态对象详情
*/
func (slgWorldManager *SlgWorldManager) HandleQueryWorldObjDetail(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldObjDetailAsk,
) (*rpcpb.SlgWorldObjDetailAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	if rk, ok := slgWorldCoordActor.State.ObjID2RegionMap[ask.GetObjId()]; ok {
		ans, err := actor.CallProtoWith[*rpcpb.SlgRegionObjDetailAnswer](
			slgWorldManager.actorManager,
			slgWorldManager.regionActorID(rk[0], rk[1]),
			&rpcpb.SlgRegionObjDetailAsk{ObjId: ask.GetObjId()},
		)
		if err == nil && ans != nil && ans.GetOk() {
			return &rpcpb.SlgWorldObjDetailAnswer{Ok: true, PayloadRaw: ans.GetPayloadRaw()}, nil
		}
	}
	for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
		for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
			ans, err := actor.CallProtoWith[*rpcpb.SlgRegionObjDetailAnswer](
				slgWorldManager.actorManager,
				slgWorldManager.regionActorID(rx, ry),
				&rpcpb.SlgRegionObjDetailAsk{ObjId: ask.GetObjId()},
			)
			if err == nil && ans != nil && ans.GetOk() {
				slgWorldCoordActor.State.ObjID2RegionMap[ask.GetObjId()] = [2]int32{rx, ry}
				return &rpcpb.SlgWorldObjDetailAnswer{Ok: true, PayloadRaw: ans.GetPayloadRaw()}, nil
			}
		}
	}
	return &rpcpb.SlgWorldObjDetailAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_INVALID)}, nil
}

/*
功能: HandleSearchNearestWorldObj 全图 36 块 Region 搜索指定类型与等级的最近大地图目标
*/
func (slgWorldManager *SlgWorldManager) HandleSearchNearestWorldObj(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldMapSearchAsk,
) (*rpcpb.SlgWorldMapSearchAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	originX, originY := ask.GetOriginX(), ask.GetOriginY()
	if originX == 0 && originY == 0 {
		if route := slgWorldCoordActor.State.Player2CityMap[ask.GetPlayerId()]; route != nil {
			originX, originY = route.X, route.Y
		}
	}
	var best *clientpb.SlgMapObjBrief
	bestDist := math.MaxFloat64
	for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
		for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
			ans, err := actor.CallProtoWith[*rpcpb.SlgRegionSearchNearestAnswer](
				slgWorldManager.actorManager,
				slgWorldManager.regionActorID(rx, ry),
				&rpcpb.SlgRegionSearchNearestAsk{
					ObjType: ask.GetObjType(),
					Level:   ask.GetLevel(),
					OriginX: originX,
					OriginY: originY,
				},
			)
			if err != nil || ans == nil || !ans.GetOk() {
				continue
			}
			var cand clientpb.SlgMapObjBrief
			if proto.Unmarshal(ans.GetPayloadRaw(), &cand) == nil {
				dist := math.Hypot(float64(cand.GetX()-originX), float64(cand.GetY()-originY))
				if dist < bestDist {
					bestDist = dist
					best = proto.Clone(&cand).(*clientpb.SlgMapObjBrief)
				}
			}
		}
	}
	if best == nil {
		return &rpcpb.SlgWorldMapSearchAnswer{Ok: false}, nil
	}
	raw, _ := proto.Marshal(best)
	return &rpcpb.SlgWorldMapSearchAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleSpawnWorldTroop 按出征起点坐标路由并落位部队至对应 SlgRegionActor
*/
func (slgWorldManager *SlgWorldManager) HandleSpawnWorldTroop(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldSpawnTroopAsk,
) (*rpcpb.SlgWorldSpawnTroopAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	var troopDoc db.DbSlgTroop
	_ = json.Unmarshal(ask.GetTroopJson(), &troopDoc)
	rx, ry := model.SharedTerrainMap().RegionOf(troopDoc.CurX100/100, troopDoc.CurY100/100)
	troopDoc.RegionX, troopDoc.RegionY = rx, ry
	troopJSON, _ := json.Marshal(&troopDoc)
	ans, err := actor.CallProtoWith[*rpcpb.SlgRegionSpawnTroopAnswer](
		slgWorldManager.actorManager,
		slgWorldManager.regionActorID(rx, ry),
		&rpcpb.SlgRegionSpawnTroopAsk{TroopJson: troopJSON},
	)
	if err != nil || ans == nil || !ans.GetOk() {
		return &rpcpb.SlgWorldSpawnTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
	}
	return &rpcpb.SlgWorldSpawnTroopAnswer{Ok: true, PayloadRaw: ans.GetPayloadRaw()}, nil
}

/*
功能: HandleRedirectWorldTroop 向部队所在 Region 转发自由行军改道或战中换目标指令
*/
func (slgWorldManager *SlgWorldManager) HandleRedirectWorldTroop(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldRedirectTroopAsk,
) (*rpcpb.SlgWorldRedirectTroopAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
		for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
			ans, err := actor.CallProtoWith[*rpcpb.SlgRegionRedirectTroopAnswer](
				slgWorldManager.actorManager,
				slgWorldManager.regionActorID(rx, ry),
				&rpcpb.SlgRegionRedirectTroopAsk{
					PlayerId:      ask.GetPlayerId(),
					TroopId:       ask.GetTroopId(),
					TargetX:       ask.GetTargetX(),
					TargetY:       ask.GetTargetY(),
					TargetObjId:   ask.GetTargetObjId(),
					TargetTroopId: ask.GetTargetTroopId(),
				},
			)
			if err == nil && ans != nil && ans.GetOk() {
				return &rpcpb.SlgWorldRedirectTroopAnswer{Ok: true, PayloadRaw: ans.GetPayloadRaw()}, nil
			}
		}
	}
	return &rpcpb.SlgWorldRedirectTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TROOP_NOT_FOUND)}, nil
}

/*
功能: HandleSpeedupWorldTroop 向部队所在 Region 转发部队行军加速指令
*/
func (slgWorldManager *SlgWorldManager) HandleSpeedupWorldTroop(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldSpeedupTroopAsk,
) (*rpcpb.SlgWorldSpeedupTroopAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
		for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
			ans, err := actor.CallProtoWith[*rpcpb.SlgRegionSpeedupTroopAnswer](
				slgWorldManager.actorManager,
				slgWorldManager.regionActorID(rx, ry),
				&rpcpb.SlgRegionSpeedupTroopAsk{
					PlayerId: ask.GetPlayerId(),
					TroopId:  ask.GetTroopId(),
					RatioPct: ask.GetRatioPct(),
				},
			)
			if err == nil && ans != nil && ans.GetOk() {
				return &rpcpb.SlgWorldSpeedupTroopAnswer{Ok: true, PayloadRaw: ans.GetPayloadRaw()}, nil
			}
		}
	}
	return &rpcpb.SlgWorldSpeedupTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TROOP_NOT_FOUND)}, nil
}

/*
功能: HandleRecallWorldTroop 向部队所在 Region 转发单个部队中途召回返城指令
*/
func (slgWorldManager *SlgWorldManager) HandleRecallWorldTroop(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldRecallTroopAsk,
) (*rpcpb.SlgWorldRecallTroopAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
		for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
			ans, err := actor.CallProtoWith[*rpcpb.SlgRegionRecallTroopAnswer](
				slgWorldManager.actorManager,
				slgWorldManager.regionActorID(rx, ry),
				&rpcpb.SlgRegionRecallTroopAsk{
					PlayerId: ask.GetPlayerId(),
					TroopId:  ask.GetTroopId(),
				},
			)
			if err == nil && ans != nil && ans.GetOk() {
				return &rpcpb.SlgWorldRecallTroopAnswer{Ok: true, PayloadRaw: ans.GetPayloadRaw()}, nil
			}
		}
	}
	return &rpcpb.SlgWorldRecallTroopAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TROOP_NOT_FOUND)}, nil
}

/*
功能: HandleQueryWorldWonderInfo 汇总全服 36 块 Region 的王座、关隘与圣坛占领归属信息
*/
func (slgWorldManager *SlgWorldManager) HandleQueryWorldWonderInfo(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	_ *rpcpb.SlgWorldWonderInfoAsk,
) (*rpcpb.SlgWorldWonderInfoAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	resp := &clientpb.SlgWonderInfoResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		ServerId: slgWorldManager.appConfig.Node.EffectiveServerID(),
	}
	for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
		for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
			ans, err := actor.CallProtoWith[*rpcpb.SlgRegionQueryStrategicsAnswer](
				slgWorldManager.actorManager,
				slgWorldManager.regionActorID(rx, ry),
				&rpcpb.SlgRegionQueryStrategicsAsk{},
			)
			if err != nil || ans == nil || !ans.GetOk() {
				continue
			}
			var summary regionmodel.RegionStrategicSummary
			_ = json.Unmarshal(ans.GetPayloadRaw(), &summary)
			for _, node := range summary.Nodes {
				resp.Nodes = append(resp.Nodes, node)
				if node.GetObjType() == clientpb.SlgMapObjType_SLG_MAP_OBJ_WONDER && node.GetOwnerAllianceId() > 0 {
					resp.KingAllianceId = node.GetOwnerAllianceId()
					resp.KingAllianceName = node.GetOwnerAllianceName()
				}
			}
		}
	}
	raw, _ := proto.Marshal(resp)
	return &rpcpb.SlgWorldWonderInfoAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandlePlaceWorldAllianceFlag 在目标坐标所属 Region 校验占地并放置联盟领地旗帜或要塞
*/
func (slgWorldManager *SlgWorldManager) HandlePlaceWorldAllianceFlag(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldPlaceFlagAsk,
) (*rpcpb.SlgWorldPlaceFlagAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	rx, ry := model.SharedTerrainMap().RegionOf(ask.GetX(), ask.GetY())
	ans, err := actor.CallProtoWith[*rpcpb.SlgRegionPlaceFlagAnswer](
		slgWorldManager.actorManager,
		slgWorldManager.regionActorID(rx, ry),
		&rpcpb.SlgRegionPlaceFlagAsk{
			ObjType:      ask.GetObjType(),
			X:            ask.GetX(),
			Y:            ask.GetY(),
			PlayerId:     ask.GetPlayerId(),
			Nickname:     ask.GetNickname(),
			AllianceId:   ask.GetAllianceId(),
			AllianceTag:  ask.GetAllianceTag(),
			HomeSectorId: ask.GetHomeSectorId(),
		},
	)
	if err != nil || ans == nil || !ans.GetOk() {
		code := int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)
		if ans != nil && ans.GetErrorCode() > 0 {
			code = ans.GetErrorCode()
		}
		return &rpcpb.SlgWorldPlaceFlagAnswer{Ok: false, ErrorCode: code}, nil
	}
	return &rpcpb.SlgWorldPlaceFlagAnswer{Ok: true, ObjId: ans.GetObjId()}, nil
}

/*
功能: HandleCountPlayerWorldTroops 汇总统计指定玩家在全图 36 块 Region 中的在外部队总数
*/
func (slgWorldManager *SlgWorldManager) HandleCountPlayerWorldTroops(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldCountTroopsAsk,
) (*rpcpb.SlgWorldCountTroopsAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	return &rpcpb.SlgWorldCountTroopsAnswer{
		Ok:    true,
		Count: slgWorldManager.countPlayerTroopsAcrossRegions(ask.GetPlayerId()),
	}, nil
}

/*
功能: HandleRecallAllPlayerTroops 强制召回指定玩家在全图 36 块 Region 中的全部在外部队
*/
func (slgWorldManager *SlgWorldManager) HandleRecallAllPlayerTroops(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldRecallAllTroopsAsk,
) (*rpcpb.SlgWorldRecallAllTroopsAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
		for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
			_, _ = actor.CallProtoWith[*rpcpb.SlgRegionRecallAllOfPlayerAnswer](
				slgWorldManager.actorManager,
				slgWorldManager.regionActorID(rx, ry),
				&rpcpb.SlgRegionRecallAllOfPlayerAsk{PlayerId: ask.GetPlayerId()},
			)
		}
	}
	return &rpcpb.SlgWorldRecallAllTroopsAnswer{Ok: true}, nil
}

/*
功能: countPlayerTroopsAcrossRegions 汇总统计指定玩家在全部 36 块大地图中的在外部队数量
*/
func (slgWorldManager *SlgWorldManager) countPlayerTroopsAcrossRegions(playerID int64) int32 {
	var total int32
	for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
		for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
			ans, err := actor.CallProtoWith[*rpcpb.SlgRegionCountPlayerTroopsAnswer](
				slgWorldManager.actorManager,
				slgWorldManager.regionActorID(rx, ry),
				&rpcpb.SlgRegionCountPlayerTroopsAsk{PlayerId: playerID},
			)
			if err == nil && ans != nil && ans.GetOk() {
				total += ans.GetCount()
			}
		}
	}
	return total
}

/*
功能: pushMacroSnapshotToPlayers 向处于远景沙盘层的在线玩家推送大地图宏观态势与战略地标
*/
func (slgWorldManager *SlgWorldManager) pushMacroSnapshotToPlayers(state *worldactor.SlgWorldCoordActorState, playerIDs []int64) {
	if len(playerIDs) == 0 {
		return
	}
	push := &clientpb.SlgMacroMapPush{
		ServerId:     slgWorldManager.appConfig.Node.EffectiveServerID(),
		ServerTimeMs: clock.NowMillis(),
	}
	for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
		for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
			ans, err := actor.CallProtoWith[*rpcpb.SlgRegionQueryStrategicsAnswer](
				slgWorldManager.actorManager,
				slgWorldManager.regionActorID(rx, ry),
				&rpcpb.SlgRegionQueryStrategicsAsk{},
			)
			if err != nil || ans == nil || !ans.GetOk() {
				continue
			}
			var summary regionmodel.RegionStrategicSummary
			_ = json.Unmarshal(ans.GetPayloadRaw(), &summary)
			push.Territories = append(push.Territories, summary.Territories...)
			push.Hotspots = append(push.Hotspots, summary.Hotspots...)
		}
	}
	for _, playerID := range playerIDs {
		personal := proto.Clone(push).(*clientpb.SlgMacroMapPush)
		if route := state.Player2CityMap[playerID]; route != nil {
			personal.Hotspots = append(personal.Hotspots, &clientpb.SlgMacroHotspot{
				HotspotType: 5,
				X:           route.X,
				Y:           route.Y,
				Label:       "我的主城",
			})
		}
		slgWorldManager.playerService.PushProtoToPlayer(playerID, clientpb.MsgId_SLG_MACRO_MAP_PUSH, personal)
	}
}

/*
功能: HandleTickWorldMacroMap 每 3 秒向所有处于远景战略沙盘层 (zoom < 0.38) 的玩家下发 SlgMacroMapPush
*/
func (slgWorldManager *SlgWorldManager) HandleTickWorldMacroMap(slgWorldCoordActor *worldactor.SlgWorldCoordActor) (*rpcpb.SlgWorldMacroTickAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	if len(slgWorldCoordActor.State.MacroWatchers) == 0 {
		return &rpcpb.SlgWorldMacroTickAnswer{Ok: true}, nil
	}
	playerIDs := make([]int64, 0, len(slgWorldCoordActor.State.MacroWatchers))
	for playerID := range slgWorldCoordActor.State.MacroWatchers {
		playerIDs = append(playerIDs, playerID)
	}
	slgWorldManager.pushMacroSnapshotToPlayers(slgWorldCoordActor.State, playerIDs)
	return &rpcpb.SlgWorldMacroTickAnswer{Ok: true}, nil
}

/*
功能: HandleShutdownWorldCoord 优雅停服时关闭全局大地图协调者 SlgWorldCoordActor
*/
func (slgWorldManager *SlgWorldManager) HandleShutdownWorldCoord(slgWorldCoordActor *worldactor.SlgWorldCoordActor) (*rpcpb.SlgWorldShutdownAnswer, error) {
	slgWorldCoordActor.Close()
	return &rpcpb.SlgWorldShutdownAnswer{Ok: true}, nil
}

/*
功能: worldmodelSize 返回大地图全局边长瓦片尺寸（默认 600）
*/
func worldmodelSize() int32 {
	if cfg := config.Global(); cfg != nil && cfg.SlgMapSize > 0 {
		return cfg.SlgMapSize
	}
	return model.DefaultMapSize
}
