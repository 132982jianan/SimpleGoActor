package manager

import (
	"encoding/json"
	"math"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/player"
	"simplegoactor/server/game/modules/slgregion"
	regionmgr "simplegoactor/server/game/modules/slgregion/manager"
	worldactor "simplegoactor/server/game/modules/slgworld/actor"
	"simplegoactor/server/game/modules/slgworld/model"
)

const (
	WorldCmdViewportSubscribe int32 = 1  //分发玩家大地图视口订阅与 AOI 初始快照拉取
	WorldCmdObjDetail         int32 = 2  //跨 Region 定位并查询单个大地图静态对象详情
	WorldCmdMapSearch         int32 = 3  //全图 36 块 Region 搜索指定类型与等级的最近目标
	WorldCmdSpawnTroop        int32 = 4  //按起始坐标将新出征部队落位至对应 RegionActor
	WorldCmdRedirectTroop     int32 = 5  //向所在 Region 转发自由行军改道或战中换目标指令
	WorldCmdSpeedupTroop      int32 = 6  //向所在 Region 转发部队行军加速道具效果
	WorldCmdRecallTroop       int32 = 7  //向所在 Region 转发单个部队中途召回返城指令
	WorldCmdWonderInfo        int32 = 8  //汇总全服王座、关隘与圣坛等战略奇观占领信息
	WorldCmdPlaceFlag         int32 = 9  //在目标 Region 校验占地并放置联盟领地旗帜或要塞
	WorldCmdCountTroops       int32 = 10 //统计指定玩家在全部 36 块 Region 中的在外部队总数
	WorldCmdRecallAllTroops   int32 = 11 //强制召回指定玩家在全部 36 块 Region 中的在外部队
)

/*
在 SlgWorldCoordActor 邮箱内协调全图 36 个 Region（严格遵守单向 DAG：Coord -> Region）
*/
type SlgWorldManager struct {
	appConfig        *config.AppConfig           `inject:""` //读取当前节点配置、业务服号、监听端口与运行模式
	idService        *id.IDService               `inject:""` //生成全局唯一的玩家、联盟、邮件、部队、战局等雪花 ID
	playerService    *player.PlayerService       `inject:""` //调度 PlayerActor 回发客户端消息、更新数据与持久化主档
	slgRegionService *slgregion.SlgRegionService `inject:""` //调度 36 块大地图 Region 初始化、2Hz 移动、AOI 与战局回写
}

/*
功能: ensureCoordState 确保大地图全局协调者内存索引表已初始化
*/
func ensureCoordState(state *worldactor.SlgWorldCoordActorState) {
	if state.Player2CityMap == nil {
		state.Player2CityMap = make(map[int64]*worldactor.CityRoute)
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
		default: //5服及后续服
			return [][2]int32{{0, 0}, {5, 0}, {0, 5}, {5, 5}}
		}
	}
	//常规服外环安全发育区 Zone 1
	return [][2]int32{
		{0, 0}, {5, 0}, {0, 5}, {5, 5},
		{1, 0}, {4, 0}, {0, 1}, {5, 1},
		{0, 4}, {5, 4}, {1, 5}, {4, 5},
	}
}

/*
功能: HandleEnsureCity 幂等确保玩家在当前服拥有唯一主城（防孤儿无城、防双城）
*/
func (slgWorldManager *SlgWorldManager) HandleEnsureCity(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldEnsureCityAsk,
) (*rpcpb.SlgWorldEnsureCityAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	if existing, ok := slgWorldCoordActor.State.Player2CityMap[ask.GetPlayerId()]; ok {
		return &rpcpb.SlgWorldEnsureCityAnswer{
			Ok:        true,
			CityObjId: existing.ObjID,
			X:         existing.X,
			Y:         existing.Y,
		}, nil
	}

	candidates := slgWorldManager.candidateSpawnRegions(ask.GetHomeSectorId())
	startIdx := int(ask.GetPlayerId() % int64(len(candidates)))
	if startIdx < 0 {
		startIdx = 0
	}
	for i := 0; i < len(candidates); i++ {
		reg := candidates[(startIdx+i)%len(candidates)]
		ans, err := slgWorldManager.slgRegionService.CallRegion(reg[0], reg[1], regionmgr.RegionOpPlaceCity, map[string]any{
			"objId":        ask.GetExistingObj(),
			"playerId":     ask.GetPlayerId(),
			"nickname":     ask.GetNickname(),
			"allianceId":   ask.GetAllianceId(),
			"allianceTag":  ask.GetAllianceTag(),
			"homeSectorId": ask.GetHomeSectorId(),
			"castleLevel":  ask.GetCastleLevel(),
			"power":        ask.GetPower(),
		})
		if err == nil && ans != nil && ans.GetOk() {
			var out struct {
				ObjID int64 `json:"objId"`
				X     int32 `json:"x"`
				Y     int32 `json:"y"`
			}
			_ = json.Unmarshal(ans.GetPayload(), &out)
			slgWorldCoordActor.State.Player2CityMap[ask.GetPlayerId()] = &worldactor.CityRoute{
				PlayerID: ask.GetPlayerId(),
				ObjID:    out.ObjID,
				X:        out.X,
				Y:        out.Y,
				RX:       reg[0],
				RY:       reg[1],
			}
			slgWorldCoordActor.State.ObjID2RegionMap[out.ObjID] = reg
			return &rpcpb.SlgWorldEnsureCityAnswer{
				Ok:        true,
				CityObjId: out.ObjID,
				X:         out.X,
				Y:         out.Y,
			}, nil
		}
	}
	return &rpcpb.SlgWorldEnsureCityAnswer{Ok: false}, nil
}

/*
功能: HandleRemoveCity 迁服或 KvK 返乡摘除主城（可选二次校验全图无外出行军）
*/
func (slgWorldManager *SlgWorldManager) HandleRemoveCity(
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
	_, _ = slgWorldManager.slgRegionService.CallRegion(route.RX, route.RY, regionmgr.RegionOpRemoveObj, map[string]any{
		"objId": route.ObjID,
	})
	delete(slgWorldCoordActor.State.Player2CityMap, ask.GetPlayerId())
	delete(slgWorldCoordActor.State.ObjID2RegionMap, route.ObjID)
	return &rpcpb.SlgWorldRemoveCityAnswer{Ok: true}, nil
}

/*
功能: HandleSetShadow 设置或解除本服主城跨服免战虚影（CROSS_WAR_SHADOW）
*/
func (slgWorldManager *SlgWorldManager) HandleSetShadow(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldSetShadowAsk,
) (*rpcpb.SlgWorldSetShadowAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	route, ok := slgWorldCoordActor.State.Player2CityMap[ask.GetPlayerId()]
	if !ok {
		return &rpcpb.SlgWorldSetShadowAnswer{Ok: true}, nil
	}
	_, _ = slgWorldManager.slgRegionService.CallRegion(route.RX, route.RY, regionmgr.RegionOpSetShadow, map[string]any{
		"objId":       route.ObjID,
		"crossShadow": ask.GetCrossShadow(),
	})
	return &rpcpb.SlgWorldSetShadowAnswer{Ok: true}, nil
}

/*
功能: HandleRelocateCity 随机/定点/新手主城迁城（跨 Region 安全迁移，先新落城再摘旧城）
*/
func (slgWorldManager *SlgWorldManager) HandleRelocateCity(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldRelocateCityAsk,
) (*rpcpb.SlgWorldRelocateCityAnswer, error) {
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

	// 同 Region 需先摘旧城再落新格，跨 Region 先落新再摘旧
	oldObjID := route.ObjID
	oldRX, oldRY := route.RX, route.RY
	if dstRX == oldRX && dstRY == oldRY {
		_, _ = slgWorldManager.slgRegionService.CallRegion(oldRX, oldRY, regionmgr.RegionOpRemoveObj, map[string]any{"objId": oldObjID})
	}
	ans, err := slgWorldManager.slgRegionService.CallRegion(dstRX, dstRY, regionmgr.RegionOpPlaceCity, map[string]any{
		"objId":       oldObjID,
		"playerId":    ask.GetPlayerId(),
		"targetX":     dstX,
		"targetY":     dstY,
		"castleLevel": 1,
	})
	if err != nil || ans == nil || !ans.GetOk() {
		if dstRX == oldRX && dstRY == oldRY {
			// 失败回滚原坐标
			_, _ = slgWorldManager.slgRegionService.CallRegion(oldRX, oldRY, regionmgr.RegionOpPlaceCity, map[string]any{
				"objId": oldObjID, "playerId": ask.GetPlayerId(), "targetX": route.X, "targetY": route.Y,
			})
		}
		return &rpcpb.SlgWorldRelocateCityAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)}, nil
	}
	if dstRX != oldRX || dstRY != oldRY {
		_, _ = slgWorldManager.slgRegionService.CallRegion(oldRX, oldRY, regionmgr.RegionOpRemoveObj, map[string]any{"objId": oldObjID})
	}
	var out struct {
		ObjID int64 `json:"objId"`
		X     int32 `json:"x"`
		Y     int32 `json:"y"`
	}
	_ = json.Unmarshal(ans.GetPayload(), &out)
	route.ObjID = out.ObjID
	route.X = out.X
	route.Y = out.Y
	route.RX = dstRX
	route.RY = dstRY
	slgWorldCoordActor.State.ObjID2RegionMap[out.ObjID] = [2]int32{dstRX, dstRY}
	return &rpcpb.SlgWorldRelocateCityAnswer{Ok: true, NewX: out.X, NewY: out.Y}, nil
}

/*
功能: HandleSyncCityMeta 同步主城外观元数据（等级/战力/联盟/护盾/燃烧）
*/
func (slgWorldManager *SlgWorldManager) HandleSyncCityMeta(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldSyncCityMetaAsk,
) (*rpcpb.SlgWorldSyncCityMetaAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	route, ok := slgWorldCoordActor.State.Player2CityMap[ask.GetPlayerId()]
	if !ok {
		return &rpcpb.SlgWorldSyncCityMetaAnswer{Ok: true}, nil
	}
	slgWorldManager.slgRegionService.PostRegion(route.RX, route.RY, regionmgr.RegionOpSyncCityMeta, map[string]any{
		"objId":       route.ObjID,
		"nickname":    ask.GetNickname(),
		"allianceId":  ask.GetAllianceId(),
		"allianceTag": ask.GetAllianceTag(),
		"castleLevel": ask.GetCastleLevel(),
		"power":       ask.GetPower(),
		"shieldEndMs": ask.GetShieldEndMs(),
		"wallHp":      ask.GetWallHp(),
		"maxWallHp":   ask.GetMaxWallHp(),
		"burnEndMs":   ask.GetBurnEndMs(),
	})
	return &rpcpb.SlgWorldSyncCityMetaAnswer{Ok: true}, nil
}

/*
功能: HandleDispatchCmd 统一协调视口订阅、实体详情、雷达搜索、部队指令、建旗、王座归属与全图统计
*/
func (slgWorldManager *SlgWorldManager) HandleDispatchCmd(
	slgWorldCoordActor *worldactor.SlgWorldCoordActor,
	ask *rpcpb.SlgWorldDispatchCmdAsk,
) (*rpcpb.SlgWorldDispatchCmdAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	tm := model.SharedTerrainMap()
	serverID := slgWorldManager.appConfig.Node.EffectiveServerID()

	switch ask.GetCmdType() {
	case WorldCmdViewportSubscribe:
		var req struct {
			MinX    int32 `json:"minX"`
			MinY    int32 `json:"minY"`
			MaxX    int32 `json:"maxX"`
			MaxY    int32 `json:"maxY"`
			ZoomLod int32 `json:"zoomLod"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		pid := ask.GetPlayerId()

		// 远景穿云战略沙盘层 (zoom < 0.38 -> lod == 2)：自动退订全部高频 Region 桶，改由 MacroTick 3s 低频同步！
		if req.ZoomLod >= 2 {
			for _, oldReg := range slgWorldCoordActor.State.PlayerSubRegions[pid] {
				slgWorldManager.slgRegionService.PostRegion(oldReg[0], oldReg[1], regionmgr.RegionOpSubscribeViewport, map[string]any{
					"playerId": pid, "unsub": true,
				})
			}
			delete(slgWorldCoordActor.State.PlayerSubRegions, pid)
			slgWorldCoordActor.State.MacroWatchers[pid] = true
			slgWorldManager.pushMacroSnapshotToPlayers(slgWorldCoordActor.State, []int64{pid})
			return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: true}, nil
		}

		delete(slgWorldCoordActor.State.MacroWatchers, pid)
		minRX, minRY := tm.RegionOf(req.MinX-10, req.MinY-10)
		maxRX, maxRY := tm.RegionOf(req.MaxX+10, req.MaxY+10)

		newRegSet := make(map[[2]int32]bool)
		newRegs := make([][2]int32, 0, 4)
		for rx := minRX; rx <= maxRX; rx++ {
			for ry := minRY; ry <= maxRY; ry++ {
				rk := [2]int32{rx, ry}
				newRegSet[rk] = true
				newRegs = append(newRegs, rk)
			}
		}
		// 退订离开视口的旧 Region
		for _, oldReg := range slgWorldCoordActor.State.PlayerSubRegions[pid] {
			if !newRegSet[oldReg] {
				slgWorldManager.slgRegionService.PostRegion(oldReg[0], oldReg[1], regionmgr.RegionOpSubscribeViewport, map[string]any{
					"playerId": pid, "unsub": true,
				})
			}
		}
		slgWorldCoordActor.State.PlayerSubRegions[pid] = newRegs

		merged := &clientpb.SlgViewportSnapshotPush{
			ServerId:     serverID,
			MapSize:      worldmodelSize(),
			ServerTimeMs: clock.NowMillis(),
		}
		seenLine := make(map[int64]bool)
		for _, rk := range newRegs {
			ans, err := slgWorldManager.slgRegionService.CallRegion(rk[0], rk[1], regionmgr.RegionOpSubscribeViewport, map[string]any{
				"playerId": pid,
				"minX":     req.MinX,
				"minY":     req.MinY,
				"maxX":     req.MaxX,
				"maxY":     req.MaxY,
			})
			if err == nil && ans != nil && ans.GetOk() {
				var part clientpb.SlgViewportSnapshotPush
				if proto.Unmarshal(ans.GetPayload(), &part) == nil {
					merged.Objs = append(merged.Objs, part.GetObjs()...)
					merged.Troops = append(merged.Troops, part.GetTroops()...)
					for _, ln := range part.GetLines() {
						if !seenLine[ln.GetTroopId()] {
							seenLine[ln.GetTroopId()] = true
							merged.Lines = append(merged.Lines, ln)
						}
					}
				}
			}
		}
		slgWorldManager.playerService.PushProtoToPlayer(pid, clientpb.MsgId_SLG_VIEWPORT_SNAPSHOT_PUSH, merged)
		return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: true}, nil

	case WorldCmdObjDetail:
		var req struct {
			ObjID int64 `json:"objId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		if rk, ok := slgWorldCoordActor.State.ObjID2RegionMap[req.ObjID]; ok {
			if ans, err := slgWorldManager.slgRegionService.CallRegion(rk[0], rk[1], regionmgr.RegionOpObjDetail, req); err == nil && ans != nil && ans.GetOk() {
				return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: true, Payload: ans.GetPayload()}, nil
			}
		}
		// 若未命中索引则全图扫描
		for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
			for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
				if ans, err := slgWorldManager.slgRegionService.CallRegion(rx, ry, regionmgr.RegionOpObjDetail, req); err == nil && ans != nil && ans.GetOk() {
					slgWorldCoordActor.State.ObjID2RegionMap[req.ObjID] = [2]int32{rx, ry}
					return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: true, Payload: ans.GetPayload()}, nil
				}
			}
		}
		return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TARGET_INVALID)}, nil

	case WorldCmdMapSearch:
		var req struct {
			ObjType int32 `json:"objType"`
			Level   int32 `json:"level"`
			OriginX int32 `json:"originX"`
			OriginY int32 `json:"originY"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		if req.OriginX == 0 && req.OriginY == 0 {
			if route := slgWorldCoordActor.State.Player2CityMap[ask.GetPlayerId()]; route != nil {
				req.OriginX, req.OriginY = route.X, route.Y
			}
		}
		var best *clientpb.SlgMapObjBrief
		bestDist := math.MaxFloat64
		for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
			for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
				ans, err := slgWorldManager.slgRegionService.CallRegion(rx, ry, regionmgr.RegionOpSearchNearest, req)
				if err != nil || ans == nil || !ans.GetOk() {
					continue
				}
				var cand clientpb.SlgMapObjBrief
				if proto.Unmarshal(ans.GetPayload(), &cand) == nil {
					d := math.Hypot(float64(cand.GetX()-req.OriginX), float64(cand.GetY()-req.OriginY))
					if d < bestDist {
						bestDist = d
						best = proto.Clone(&cand).(*clientpb.SlgMapObjBrief)
					}
				}
			}
		}
		if best == nil {
			return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: false}, nil
		}
		raw, _ := proto.Marshal(best)
		return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: true, Payload: raw}, nil

	case WorldCmdSpawnTroop:
		var tr db.DbSlgTroop
		_ = json.Unmarshal(ask.GetPayload(), &tr)
		rx, ry := tm.RegionOf(tr.CurX100/100, tr.CurY100/100)
		tr.RegionX, tr.RegionY = rx, ry
		ans, err := slgWorldManager.slgRegionService.CallRegion(rx, ry, regionmgr.RegionOpSpawnTroop, &tr)
		if err != nil || ans == nil || !ans.GetOk() {
			return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_UNKNOWN)}, nil
		}
		return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: true, Payload: ans.GetPayload()}, nil

	case WorldCmdRedirectTroop, WorldCmdSpeedupTroop, WorldCmdRecallTroop:
		opType := regionmgr.RegionOpRedirectTroop
		if ask.GetCmdType() == WorldCmdSpeedupTroop {
			opType = regionmgr.RegionOpSpeedupTroop
		} else if ask.GetCmdType() == WorldCmdRecallTroop {
			opType = regionmgr.RegionOpRecallTroop
		}
		for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
			for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
				if ans, err := slgWorldManager.slgRegionService.CallRegion(rx, ry, opType, ask.GetPayload()); err == nil && ans != nil && ans.GetOk() {
					return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: true, Payload: ans.GetPayload()}, nil
				}
			}
		}
		return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_SLG_TROOP_NOT_FOUND)}, nil

	case WorldCmdWonderInfo:
		resp := &clientpb.SlgWonderInfoResp{
			Code:     clientpb.ErrorCode_ERROR_CODE_OK,
			ServerId: serverID,
		}
		for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
			for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
				ans, err := slgWorldManager.slgRegionService.CallRegion(rx, ry, regionmgr.RegionOpQueryStrategics, nil)
				if err != nil || ans == nil || !ans.GetOk() {
					continue
				}
				var part struct {
					Nodes []*clientpb.SlgStrategicNode `json:"nodes"`
				}
				_ = json.Unmarshal(ans.GetPayload(), &part)
				for _, n := range part.Nodes {
					resp.Nodes = append(resp.Nodes, n)
					if n.GetObjType() == clientpb.SlgMapObjType_SLG_MAP_OBJ_WONDER && n.GetOwnerAllianceId() > 0 {
						resp.KingAllianceId = n.GetOwnerAllianceId()
						resp.KingAllianceName = n.GetOwnerAllianceName()
					}
				}
			}
		}
		raw, _ := proto.Marshal(resp)
		return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: true, Payload: raw}, nil

	case WorldCmdPlaceFlag:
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
		rx, ry := tm.RegionOf(req.X, req.Y)
		ans, err := slgWorldManager.slgRegionService.CallRegion(rx, ry, regionmgr.RegionOpPlaceFlag, req)
		if err != nil || ans == nil || !ans.GetOk() {
			code := int32(clientpb.ErrorCode_SLG_RELOCATE_BLOCKED)
			if ans != nil && ans.GetErrorCode() > 0 {
				code = ans.GetErrorCode()
			}
			return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: false, ErrorCode: code}, nil
		}
		return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: true, Payload: ans.GetPayload()}, nil

	case WorldCmdCountTroops:
		cnt := slgWorldManager.countPlayerTroopsAcrossRegions(ask.GetPlayerId())
		out, _ := json.Marshal(map[string]any{"count": cnt})
		return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: true, Payload: out}, nil

	case WorldCmdRecallAllTroops:
		for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
			for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
				_, _ = slgWorldManager.slgRegionService.CallRegion(rx, ry, regionmgr.RegionOpRecallAllOfPlayer, map[string]any{
					"playerId": ask.GetPlayerId(),
				})
			}
		}
		return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: true}, nil
	}

	return &rpcpb.SlgWorldDispatchCmdAnswer{Ok: false}, nil
}

/*
功能: countPlayerTroopsAcrossRegions 汇总统计指定玩家在全部 36 块大地图中的在外部队数量
*/
func (slgWorldManager *SlgWorldManager) countPlayerTroopsAcrossRegions(playerID int64) int32 {
	var total int32
	for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
		for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
			ans, err := slgWorldManager.slgRegionService.CallRegion(rx, ry, regionmgr.RegionOpCountPlayerTroops, map[string]any{
				"playerId": playerID,
			})
			if err == nil && ans != nil && ans.GetOk() {
				var out struct {
					Count int32 `json:"count"`
				}
				_ = json.Unmarshal(ans.GetPayload(), &out)
				total += out.Count
			}
		}
	}
	return total
}

/*
功能: pushMacroSnapshotToPlayers 向本服全部在线玩家广播大地图宏观态势或战略建筑变更
*/
func (slgWorldManager *SlgWorldManager) pushMacroSnapshotToPlayers(state *worldactor.SlgWorldCoordActorState, playerIDs []int64) {
	if len(playerIDs) == 0 {
		return
	}
	serverID := slgWorldManager.appConfig.Node.EffectiveServerID()
	push := &clientpb.SlgMacroMapPush{
		ServerId:     serverID,
		ServerTimeMs: clock.NowMillis(),
	}
	for rx := int32(0); rx < model.DefaultRegionGrid; rx++ {
		for ry := int32(0); ry < model.DefaultRegionGrid; ry++ {
			ans, err := slgWorldManager.slgRegionService.CallRegion(rx, ry, regionmgr.RegionOpQueryStrategics, nil)
			if err != nil || ans == nil || !ans.GetOk() {
				continue
			}
			var part struct {
				Territories []*clientpb.SlgMacroTerritory `json:"territories"`
				Hotspots    []*clientpb.SlgMacroHotspot   `json:"hotspots"`
			}
			_ = json.Unmarshal(ans.GetPayload(), &part)
			push.Territories = append(push.Territories, part.Territories...)
			push.Hotspots = append(push.Hotspots, part.Hotspots...)
		}
	}
	for _, pid := range playerIDs {
		personal := proto.Clone(push).(*clientpb.SlgMacroMapPush)
		if route := state.Player2CityMap[pid]; route != nil {
			personal.Hotspots = append(personal.Hotspots, &clientpb.SlgMacroHotspot{
				HotspotType: 5,
				X:           route.X,
				Y:           route.Y,
				Label:       "我的主城",
			})
		}
		slgWorldManager.playerService.PushProtoToPlayer(pid, clientpb.MsgId_SLG_MACRO_MAP_PUSH, personal)
	}
}

/*
功能: HandleMacroTick 每 3 秒向所有处于远景战略沙盘层 (zoom < 0.38) 的玩家下发 SlgMacroMapPush
*/
func (slgWorldManager *SlgWorldManager) HandleMacroTick(slgWorldCoordActor *worldactor.SlgWorldCoordActor) (*rpcpb.SlgWorldMacroTickAnswer, error) {
	ensureCoordState(slgWorldCoordActor.State)
	if len(slgWorldCoordActor.State.MacroWatchers) == 0 {
		return &rpcpb.SlgWorldMacroTickAnswer{Ok: true}, nil
	}
	pids := make([]int64, 0, len(slgWorldCoordActor.State.MacroWatchers))
	for pid := range slgWorldCoordActor.State.MacroWatchers {
		pids = append(pids, pid)
	}
	slgWorldManager.pushMacroSnapshotToPlayers(slgWorldCoordActor.State, pids)
	return &rpcpb.SlgWorldMacroTickAnswer{Ok: true}, nil
}

/*
功能: HandleWorldShutdown 优雅停服时关闭全局大地图协调者 SlgWorldCoordActor
*/
func (slgWorldManager *SlgWorldManager) HandleWorldShutdown(slgWorldCoordActor *worldactor.SlgWorldCoordActor) (*rpcpb.SlgWorldShutdownAnswer, error) {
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
