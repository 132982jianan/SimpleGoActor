package util

import (
	"math"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/proto/clientpb"
)

const (
	TroopBodyRadiusX100 int32 = 60 //大地图行军部队物理碰撞半径（百分制瓦片单位，0.60 格）
)

/*
功能: TileKey 将二维整型地图格坐标编码为单个 int64 唯一索引键
*/
func TileKey(x, y int32) int64 {
	return (int64(x) << 32) | int64(uint32(y))
}

/*
功能: IsSameSide 判断两支部队是否属于同一玩家或同一联盟友方阵营
*/
func IsSameSide(troopA, troopB *db.DbSlgTroop) bool {
	if troopA == nil || troopB == nil {
		return false
	}
	if troopA.OwnerPlayerID == troopB.OwnerPlayerID {
		return true
	}
	return troopA.AllianceID > 0 && troopA.AllianceID == troopB.AllianceID
}

/*
功能: IsSameSideObj 判断部队与目标大地图实体是否属于同一玩家或同一联盟友方阵营
*/
func IsSameSideObj(troop *db.DbSlgTroop, mapObj *db.DbSlgMapObj) bool {
	if troop == nil || mapObj == nil {
		return false
	}
	if mapObj.OwnerPlayerID > 0 && mapObj.OwnerPlayerID == troop.OwnerPlayerID {
		return true
	}
	return troop.AllianceID > 0 && mapObj.AllianceID > 0 && troop.AllianceID == mapObj.AllianceID
}

/*
功能: IsHostileMarchType 判断指定行军类型是否属于敌对攻击或侦查行为
*/
func IsHostileMarchType(marchType int32) bool {
	switch clientpb.SlgMarchType(marchType) {
	case clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY,
		clientpb.SlgMarchType_SLG_MARCH_ATTACK_BUILDING,
		clientpb.SlgMarchType_SLG_MARCH_ATTACK_TROOP,
		clientpb.SlgMarchType_SLG_MARCH_SCOUT,
		clientpb.SlgMarchType_SLG_MARCH_RALLY_START,
		clientpb.SlgMarchType_SLG_MARCH_RALLY_INTERCEPT:
		return true
	default:
		return false
	}
}

/*
功能: SumUnits 汇总兵种映射表中所有正数兵力总和
*/
func SumUnits(units map[int32]int32) int32 {
	var total int32
	for _, count := range units {
		if count > 0 {
			total += count
		}
	}
	return total
}

/*
功能: CloneInt32Map 深拷贝 int32->int32 映射表避免共享修改
*/
func CloneInt32Map(sourceMap map[int32]int32) map[int32]int32 {
	clonedMap := make(map[int32]int32, len(sourceMap))
	for key, value := range sourceMap {
		clonedMap[key] = value
	}
	return clonedMap
}

/*
功能: Min32 返回两个 int32 数值中的较小值
*/
func Min32(leftValue, rightValue int32) int32 {
	if leftValue < rightValue {
		return leftValue
	}
	return rightValue
}

/*
功能: Max32 返回两个 int32 数值中的较大值
*/
func Max32(leftValue, rightValue int32) int32 {
	if leftValue > rightValue {
		return leftValue
	}
	return rightValue
}

/*
功能: Min64 返回两个 int64 数值中的较小值
*/
func Min64(leftValue, rightValue int64) int64 {
	if leftValue < rightValue {
		return leftValue
	}
	return rightValue
}

/*
功能: LookupUnitStats 根据 Luban 兵种配置表计算部队的主导兵种、攻击射程、最慢行军速度与总负重上限
*/
func LookupUnitStats(units map[int32]int32) (primaryClass int32, rangeX100 int32, baseSpeed float64, baseLoad int64) {
	primaryClass = 1
	rangeX100 = 150
	baseSpeed = 2.2
	var maxUnitCount int32
	var minSpeed float64 = 999
	for unitID, count := range units {
		if count <= 0 {
			continue
		}
		unitConfig := config.Tables().TbSlgUnitConfig.Get(unitID)
		if unitConfig == nil {
			continue
		}
		baseLoad += int64(unitConfig.LoadCap) * int64(count)
		speed := float64(unitConfig.MoveSpeedX10) / 4.0 // 每秒约 2.5~3.8 格，节奏畅快
		if speed < minSpeed {
			minSpeed = speed
		}
		if count > maxUnitCount {
			maxUnitCount = count
			primaryClass = int32(unitConfig.UnitClass)
			rangeX100 = unitConfig.AttackRangeX100
		}
	}
	if minSpeed < 999 {
		baseSpeed = minSpeed
	}
	if baseLoad < 1000 {
		baseLoad = 1000
	}
	return
}

/*
功能: ObjBodyRadiusX100 根据地图静态实体占地格数返回物理碰撞半径（百分制瓦片单位）
*/
func ObjBodyRadiusX100(footprint int32) int32 {
	if footprint >= 3 {
		return 160
	}
	if footprint == 2 {
		return 115
	}
	return 75
}

/*
功能: ResolveMarchStopDistX100 计算部队抵达目标前的接战/停靠距离（含攻击射程与目标实体半径，杜绝与目标重叠）
*/
func ResolveMarchStopDistX100(marchType int32, attackRangeX100 int32, targetFootprint int32, isReturning bool) float64 {
	slgMarchType := clientpb.SlgMarchType(marchType)
	if isReturning || slgMarchType == clientpb.SlgMarchType_SLG_MARCH_MOVE_AND_CAMP {
		return 0
	}
	switch slgMarchType {
	case clientpb.SlgMarchType_SLG_MARCH_ATTACK_MONSTER,
		clientpb.SlgMarchType_SLG_MARCH_ATTACK_TROOP,
		clientpb.SlgMarchType_SLG_MARCH_ATTACK_CITY,
		clientpb.SlgMarchType_SLG_MARCH_ATTACK_BUILDING,
		clientpb.SlgMarchType_SLG_MARCH_RALLY_START,
		clientpb.SlgMarchType_SLG_MARCH_RALLY_INTERCEPT,
		clientpb.SlgMarchType_SLG_MARCH_MONSTER_SIEGE:
		if targetFootprint < 1 {
			targetFootprint = 1
		}
		bodyPadding := float64(targetFootprint-1) * 45.0
		if attackRangeX100 > 200 {
			//远程兵种（弓 450 / 法 500）：停在射程内缘外侧，直接远程起手不贴脸
			return math.Max(220.0, float64(attackRangeX100)-30.0+bodyPadding*0.5)
		}
		//近战兵种（步/骑 150）：停在攻守物理半径外缘（1×1 怪 1.80 格、2×2 主城 2.25 格、3×3 巨龙/王座 2.70 格）
		baseRange := float64(Max32(150, attackRangeX100))
		return baseRange + 30.0 + bodyPadding
	case clientpb.SlgMarchType_SLG_MARCH_GATHER_RESOURCE:
		return 60.0
	case clientpb.SlgMarchType_SLG_MARCH_EXPLORE_DISCOVERY,
		clientpb.SlgMarchType_SLG_MARCH_SCOUT:
		return 120.0
	default:
		return 0
	}
}
