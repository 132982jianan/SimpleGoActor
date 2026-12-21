package util

import (
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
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
	if troopA.OwnerPlayerID == troopB.OwnerPlayerID {
		return true
	}
	return troopA.AllianceID > 0 && troopA.AllianceID == troopB.AllianceID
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
功能: CloneInt32Map 深拷贝 int32->int32 映射表避免并发或跨结构共享修改
*/
func CloneInt32Map(src map[int32]int32) map[int32]int32 {
	out := make(map[int32]int32, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

/*
功能: Min32 返回两个 int32 数值中的较小值
*/
func Min32(a, b int32) int32 {
	if a < b {
		return a
	}
	return b
}

/*
功能: Max32 返回两个 int32 数值中的较大值
*/
func Max32(a, b int32) int32 {
	if a > b {
		return a
	}
	return b
}

/*
功能: Min64 返回两个 int64 数值中的较小值
*/
func Min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

/*
功能: LookupUnitStats 根据 Luban 兵种配置表计算部队的主导兵种、攻击射程、最慢行军速度与总负重上限
*/
func LookupUnitStats(units map[int32]int32) (primaryClass int32, rangeX100 int32, baseSpeed float64, baseLoad int64) {
	primaryClass = 1
	rangeX100 = 150
	baseSpeed = 2.2
	var maxCnt int32
	var minSpeed float64 = 999
	for uid, cnt := range units {
		if cnt <= 0 {
			continue
		}
		uCfg := config.Tables().TbSlgUnitConfig.Get(uid)
		if uCfg == nil {
			continue
		}
		baseLoad += int64(uCfg.LoadCap) * int64(cnt)
		spd := float64(uCfg.MoveSpeedX10) / 4.0 // 每秒约 2.5~3.8 格，节奏畅快
		if spd < minSpeed {
			minSpeed = spd
		}
		if cnt > maxCnt {
			maxCnt = cnt
			primaryClass = int32(uCfg.UnitClass)
			rangeX100 = uCfg.AttackRangeX100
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
