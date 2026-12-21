package manager

import (
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/proto/clientpb"
	regionactor "simplegoactor/server/game/modules/slgregion/actor"
	regionutil "simplegoactor/server/game/modules/slgregion/util"
)

/*
大地图 Region 地块实体与行军部队的客户端 Protobuf 视图组装管理器
*/
type SlgRegionProtoManager struct{}

/*
功能: ToObjBriefProto 将大地图静态对象持久化实体与当前交战状态组装为客户端简报视图
*/
func (slgRegionProtoManager *SlgRegionProtoManager) ToObjBriefProto(state *regionactor.SlgRegionActorState, mapObj *db.DbSlgMapObj) *clientpb.SlgMapObjBrief {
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
func (slgRegionProtoManager *SlgRegionProtoManager) ToTroopBriefProto(state *regionactor.SlgRegionActorState, troop *db.DbSlgTroop) *clientpb.SlgTroopBrief {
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
		CurrentTroops:         regionutil.SumUnits(troop.Units),
		MaxTroops:             regionutil.SumUnits(troop.InitialUnits),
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
