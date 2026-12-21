package util

import (
	"math"
	"strconv"
	"strings"

	"simplegoactor/server/common/xls"
	battlemodel "simplegoactor/server/game/modules/slgbattle/model"
)

/*
功能: EffectiveAttr 计算参战单位在叠加有效属性 Buff 后的实时生效属性值
*/
func EffectiveAttr(participant *battlemodel.BattleParticipant, attrType int32) int64 {
	var base int64
	switch xls.ESlgAttrType(attrType) {
	case xls.ESlgAttrType_atk:
		base = participant.Attr.Atk
	case xls.ESlgAttrType_def:
		base = participant.Attr.Def
	case xls.ESlgAttrType_hp:
		base = participant.Attr.HP
	case xls.ESlgAttrType_dmg_up:
		base = participant.Attr.DmgUpBps
	case xls.ESlgAttrType_dmg_down:
		base = participant.Attr.DmgDownBps
	case xls.ESlgAttrType_rage_gain:
		base = participant.Attr.RageGainBps
	case xls.ESlgAttrType_crit_rate:
		base = participant.Attr.CritRateBps
	case xls.ESlgAttrType_crit_dmg:
		base = participant.Attr.CritDmgBps
	}
	for _, buff := range participant.Buffs {
		if xls.ESlgBuffType(buff.BuffType) == xls.ESlgBuffType_extra_attr && buff.AttrType == attrType && buff.RemainRounds > 0 {
			base += buff.AttrValue * int64(buff.Stacks)
		}
	}
	return base
}

/*
功能: HasControlBuff 判断参战单位当前是否带有指定类型的未过期控制状态 Buff（沉默/缴械/眩晕）
*/
func HasControlBuff(participant *battlemodel.BattleParticipant, buffType int32) bool {
	for _, buff := range participant.Buffs {
		if buff.BuffType == buffType && buff.RemainRounds > 0 {
			return true
		}
	}
	return false
}

/*
功能: AddRage 增减参战单位当前怒气值并钳制在 [0, 1000] 区间内
*/
func AddRage(participant *battlemodel.BattleParticipant, delta int32) {
	participant.Rage += delta
	if participant.Rage < 0 {
		participant.Rage = 0
	}
	if participant.Rage > 1000 {
		participant.Rage = 1000
	}
}

/*
功能: IsCounter 判定攻守双方兵种是否存在克制关系（步克骑、骑克弓法、弓法克步）
*/
func IsCounter(atkClass, defClass int32) bool {
	atk := xls.ESlgUnitClass(atkClass)
	def := xls.ESlgUnitClass(defClass)
	return (atk == xls.ESlgUnitClass_infantry && def == xls.ESlgUnitClass_cavalry) ||
		(atk == xls.ESlgUnitClass_cavalry && (def == xls.ESlgUnitClass_archer || def == xls.ESlgUnitClass_mage)) ||
		((atk == xls.ESlgUnitClass_archer || atk == xls.ESlgUnitClass_mage) && def == xls.ESlgUnitClass_infantry)
}

/*
功能: DistX100 计算两个百分制地图坐标点之间的欧几里得距离
*/
func DistX100(x1, y1, x2, y2 int32) float64 {
	return math.Hypot(float64(x2-x1), float64(y2-y1))
}

/*
功能: MoveToward 按最大单步步长将百分制坐标向目标点平滑推进
*/
func MoveToward(curX, curY *int32, dstX, dstY int32, maxStep float64) {
	dx := float64(dstX - *curX)
	dy := float64(dstY - *curY)
	dist := math.Hypot(dx, dy)
	if dist <= maxStep || dist < 1e-6 {
		*curX = dstX
		*curY = dstY
		return
	}
	*curX += int32(math.Round(dx / dist * maxStep))
	*curY += int32(math.Round(dy / dist * maxStep))
}

/*
功能: CasualtyRatio 根据战局类型与受击方阵营返回轻伤与重伤比例（剩余为阵亡比例）
*/
func CasualtyRatio(battleKind string, victimSide int32) (lightPct float64, heavyPct float64) {
	switch battleKind {
	case "pve":
		return 0.80, 0.20
	case "city_siege", "building_siege":
		if victimSide == 1 {
			return 0.35, 0.45
		}
		return 0.40, 0.55
	default: // pvp_field
		return 0.50, 0.45
	}
}

/*
功能: ParseCSVInt32 将逗号分隔的正整数配置字符串解析为 int32 切片
*/
func ParseCSVInt32(raw string) []int32 {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]int32, 0, len(parts))
	for _, part := range parts {
		if val, err := strconv.Atoi(strings.TrimSpace(part)); err == nil && val > 0 {
			out = append(out, int32(val))
		}
	}
	return out
}

/*
功能: SplitByRatio 按初始各兵种数量占比将指定总数拆分为兵种数量映射
*/
func SplitByRatio(initial map[int32]int32, total int32) map[int32]int32 {
	out := make(map[int32]int32)
	if total <= 0 || len(initial) == 0 {
		return out
	}
	var sum int32
	for _, count := range initial {
		if count > 0 {
			sum += count
		}
	}
	if sum <= 0 {
		return out
	}
	assigned := int32(0)
	var lastUID int32
	for uid, count := range initial {
		if count <= 0 {
			continue
		}
		lastUID = uid
		part := int32(math.Floor(float64(total) * float64(count) / float64(sum)))
		if part > 0 {
			out[uid] = part
			assigned += part
		}
	}
	if assigned < total && lastUID > 0 {
		out[lastUID] += total - assigned
	}
	return out
}
