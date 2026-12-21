package manager

import (
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/proto/clientpb"
	mapactor "simplegoactor/server/game/modules/slgworld/actor"
	maputil "simplegoactor/server/game/modules/slgworld/util"
)

/*
大地图静态实体、在外部队、行军光轨与宏观沙盘的客户端 Protobuf 视图组装管理器
*/
type SlgMapProtoManager struct{}

/*
功能: ToObjBriefProto 将大地图静态实体与当前交战绑定状态组装为客户端简报视图
*/
func (slgMapProtoManager *SlgMapProtoManager) ToObjBriefProto(state *mapactor.SlgMapActorState, mapObj *db.DbSlgMapObj) *clientpb.SlgMapObjBrief {
	hpPermille := int32(1000)
	if mapObj.TotalResource > 0 {
		hpPermille = int32(mapObj.RemainResource * 1000 / mapObj.TotalResource)
	} else if mapObj.MonsterMaxTroops > 0 {
		hpPermille = int32(mapObj.MonsterTroops * 1000 / mapObj.MonsterMaxTroops)
	} else if mapObj.MaxWallHP > 0 {
		hpPermille = int32(mapObj.WallHP * 1000 / mapObj.MaxWallHP)
	}
	return &clientpb.SlgMapObjBrief{
		ObjId:           mapObj.ObjID,
		ObjType:         clientpb.SlgMapObjType(mapObj.ObjType),
		ConfigId:        mapObj.ConfigID,
		X:               mapObj.X,
		Y:               mapObj.Y,
		Footprint:       mapObj.Footprint,
		Level:           mapObj.Level,
		Name:            mapObj.Name,
		OwnerPlayerId:   mapObj.OwnerPlayerID,
		OwnerName:       mapObj.OwnerName,
		AllianceId:      mapObj.AllianceID,
		AllianceTag:     mapObj.AllianceTag,
		HomeSectorId:    mapObj.HomeSectorID,
		ShieldEndMs:     mapObj.ShieldEndMs,
		Burning:         mapObj.BurnEndMs > clock.NowMillis(),
		CrossShadow:     mapObj.CrossShadow,
		HpRatioPermille: hpPermille,
		BattleId:        state.ObjBattleID[mapObj.ObjID],
	}
}

/*
功能: ToTroopBriefProto 将大地图行军部队实体与当前交战绑定信息组装为客户端部队视图
*/
func (slgMapProtoManager *SlgMapProtoManager) ToTroopBriefProto(state *mapactor.SlgMapActorState, troop *db.DbSlgTroop) *clientpb.SlgTroopBrief {
	var leadHero int32
	if len(troop.HeroIDs) > 0 {
		leadHero = troop.HeroIDs[0]
	}
	waypoints := make([]*clientpb.TilePos, 0, len(troop.Waypoints))
	for _, waypoint := range troop.Waypoints {
		waypoints = append(waypoints, &clientpb.TilePos{X: waypoint.X, Y: waypoint.Y})
	}
	return &clientpb.SlgTroopBrief{
		TroopId:               troop.TroopID,
		OwnerPlayerId:         troop.OwnerPlayerID,
		OwnerName:             troop.OwnerName,
		AllianceId:            troop.AllianceID,
		HomeSectorId:          troop.HomeSectorID,
		MarchType:             clientpb.SlgMarchType(troop.MarchType),
		State:                 clientpb.SlgTroopState(troop.State),
		PrimaryUnitClass:      troop.PrimaryUnitClass,
		LeadHeroId:            leadHero,
		HeroIds:               append([]int32(nil), troop.HeroIDs...),
		CurX:                  troop.CurX100,
		CurY:                  troop.CurY100,
		TargetX:               troop.TargetX,
		TargetY:               troop.TargetY,
		CurrentTroops:         maputil.SumUnits(troop.Units),
		MaxTroops:             maputil.SumUnits(troop.InitialUnits),
		AttackRangeX100:       troop.AttackRangeX100,
		BattleId:              state.TroopBattleID[troop.TroopID],
		RallyId:               troop.RallyID,
		DepartTimeMs:          troop.DepartTimeMs,
		ArriveTimeMs:          troop.ArriveTimeMs,
		Waypoints:             waypoints,
		CarriedResourceItemId: troop.CarriedResourceItemID,
		CarriedAmount:         troop.CarriedAmount,
		LoadCap:               troop.LoadCap,
		GatherRatePm:          troop.GatherRatePerMin,
		TargetObjId:           troop.TargetObjID,
	}
}

/*
功能: ToMarchLineProto 将大地图行军部队转换为客户端二维光轨协议对象
*/
func (slgMapProtoManager *SlgMapProtoManager) ToMarchLineProto(troop *db.DbSlgTroop) *clientpb.SlgMarchLine {
	waypoints := make([]*clientpb.TilePos, 0, len(troop.Waypoints))
	for _, waypoint := range troop.Waypoints {
		waypoints = append(waypoints, &clientpb.TilePos{X: waypoint.X, Y: waypoint.Y})
	}
	lineStyle := maputil.MarchLineStyleDefault
	switch clientpb.SlgMarchType(troop.MarchType) {
	case clientpb.SlgMarchType_SLG_MARCH_RALLY_START, clientpb.SlgMarchType_SLG_MARCH_RALLY_JOIN:
		lineStyle = maputil.MarchLineStyleRally
	case clientpb.SlgMarchType_SLG_MARCH_ALLIANCE_TRADE:
		lineStyle = maputil.MarchLineStyleTrade
	case clientpb.SlgMarchType_SLG_MARCH_SCOUT:
		lineStyle = maputil.MarchLineStyleScout
	case clientpb.SlgMarchType_SLG_MARCH_MONSTER_SIEGE, clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY:
		lineStyle = maputil.MarchLineStyleAttack
	}
	return &clientpb.SlgMarchLine{
		TroopId:       troop.TroopID,
		OwnerPlayerId: troop.OwnerPlayerID,
		AllianceId:    troop.AllianceID,
		MarchType:     clientpb.SlgMarchType(troop.MarchType),
		LineStyle:     lineStyle,
		DepartTimeMs:  troop.DepartTimeMs,
		ArriveTimeMs:  troop.ArriveTimeMs,
		Waypoints:     waypoints,
	}
}

/*
功能: BuildObjDetailProto 组装单个地图静态实体的详情面板视图（含实时采集部队信息）
*/
func (slgMapProtoManager *SlgMapProtoManager) BuildObjDetailProto(state *mapactor.SlgMapActorState, mapObj *db.DbSlgMapObj) *clientpb.SlgMapObjDetail {
	detail := &clientpb.SlgMapObjDetail{
		Brief:                 slgMapProtoManager.ToObjBriefProto(state, mapObj),
		RemainResource:        mapObj.RemainResource,
		TotalResource:         mapObj.TotalResource,
		GarrisonTroopCount:    mapObj.MonsterTroops,
		BuildProgressPermille: mapObj.BuildProgressPermille,
		OccupyAllianceName:    mapObj.AllianceName,
		Power:                 mapObj.Power,
		ResourceItemId:        mapObj.ResourceItemID,
		BaseGatherRatePm:      mapObj.BaseGatherRatePerMin,
		WallHp:                mapObj.WallHP,
		MaxWallHp:             mapObj.MaxWallHP,
		BurnEndMs:             mapObj.BurnEndMs,
	}
	if gatherTroopID := state.ObjGatherTroop[mapObj.ObjID]; gatherTroopID > 0 {
		if gatherTroop := state.TroopMap[gatherTroopID]; gatherTroop != nil {
			detail.GatheringTroopId = gatherTroop.TroopID
			detail.GatheringPlayerId = gatherTroop.OwnerPlayerID
			detail.GatheringPlayerName = gatherTroop.OwnerName
			detail.GatheringTroopCount = maputil.SumUnits(gatherTroop.Units)
			detail.GatheredAmount = gatherTroop.CarriedAmount
			detail.GatherLoadCap = gatherTroop.LoadCap
		}
	}
	return detail
}

/*
功能: BuildMacroSnapshotProto 汇总全图战略节点、联盟疆域与实时交火热点供宏观缩放 LOD3 推送
*/
func (slgMapProtoManager *SlgMapProtoManager) BuildMacroSnapshotProto(state *mapactor.SlgMapActorState) *clientpb.SlgMacroMapPush {
	push := &clientpb.SlgMacroMapPush{
		ServerId:     state.ServerID,
		ServerTimeMs: clock.NowMillis(),
	}
	for _, mapObj := range state.ObjMap {
		objType := clientpb.SlgMapObjType(mapObj.ObjType)
		if maputil.IsAllianceTerritoryObjType(mapObj.ObjType) && mapObj.AllianceID > 0 {
			radius := maputil.AllianceFlagTerritoryRadius
			if objType == clientpb.SlgMapObjType_SLG_MAP_OBJ_ALLIANCE_FORT {
				radius = maputil.AllianceFortTerritoryRadius
			}
			push.Territories = append(push.Territories, &clientpb.SlgMacroTerritory{
				AllianceId:   mapObj.AllianceID,
				AllianceName: mapObj.AllianceName,
				CenterX:      mapObj.X,
				CenterY:      mapObj.Y,
				Radius:       radius,
				HomeSectorId: mapObj.HomeSectorID,
			})
		}
		if maputil.IsStrategicLandmarkObjType(mapObj.ObjType) {
			hotspotType := maputil.MacroHotspotAltar
			switch objType {
			case clientpb.SlgMapObjType_SLG_MAP_OBJ_WONDER:
				hotspotType = maputil.MacroHotspotWonder
			case clientpb.SlgMapObjType_SLG_MAP_OBJ_PASS_GATE:
				hotspotType = maputil.MacroHotspotPassGate
			}
			push.Hotspots = append(push.Hotspots, &clientpb.SlgMacroHotspot{
				HotspotType:     hotspotType,
				X:               mapObj.X,
				Y:               mapObj.Y,
				Label:           mapObj.Name,
				OwnerAllianceId: mapObj.AllianceID,
			})
		}
		if state.ObjBattleID[mapObj.ObjID] > 0 {
			push.Hotspots = append(push.Hotspots, &clientpb.SlgMacroHotspot{
				HotspotType:     maputil.MacroHotspotBattle,
				X:               mapObj.X,
				Y:               mapObj.Y,
				Label:           mapObj.Name,
				OwnerAllianceId: mapObj.AllianceID,
			})
		}
	}
	return push
}
