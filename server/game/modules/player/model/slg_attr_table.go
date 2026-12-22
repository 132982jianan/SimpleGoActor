package model

import (
	"sort"

	"simplegoactor/server/common/db/world"
	"simplegoactor/server/common/proto/clientpb"
)

// 属性来源类型常量（严格覆盖 6 大属性来源：建筑/学院科技/英雄/联盟科技/道具Buff/王国王座增益）
const (
	AttrSourceBuilding     int32 = 1 //属性来源槽位 1：内城建筑加成
	AttrSourceTech         int32 = 2 //属性来源槽位 2：学院科技加成
	AttrSourceHero         int32 = 3 //属性来源槽位 3：奇幻统帅加成
	AttrSourceAllianceTech int32 = 4 //属性来源槽位 4：联盟科技加成
	AttrSourceItemBuff     int32 = 5 //属性来源槽位 5：道具与临时增益加成
	AttrSourceKingdomBuff  int32 = 6 //属性来源槽位 6：王国奇观与圣坛全局加成
)

/*
三维分来源属性聚合表：attrType -> sourceType -> sourceKey -> value 支持按 (sourceType, sourceKey) 增量精准替换，彻底杜绝属性增删残留！
*/
type SlgAttrTable struct {
	data map[int32]map[int32]map[string]int64 //通用底层数据字节切片或值
}

/*
功能: NewSlgAttrTable 创建空的三维属性表
*/
func NewSlgAttrTable() *SlgAttrTable {
	return &SlgAttrTable{
		data: make(map[int32]map[int32]map[string]int64),
	}
}

/*
功能: SetSource 精准设置某个 (sourceType, sourceKey) 对应的全部属性（自动清除该 key 旧属性零残留）
*/
func (slgAttrTable *SlgAttrTable) SetSource(sourceType int32, sourceKey string, attributes map[int32]int64) {
	// 1. 先移除该 (sourceType, sourceKey) 在所有 attrType 中的旧值
	for _, sourceMap := range slgAttrTable.data {
		if keyMap, ok := sourceMap[sourceType]; ok {
			delete(keyMap, sourceKey)
		}
	}
	// 2. 写入新值
	for attrType, value := range attributes {
		if value == 0 {
			continue
		}
		if slgAttrTable.data[attrType] == nil {
			slgAttrTable.data[attrType] = make(map[int32]map[string]int64)
		}
		if slgAttrTable.data[attrType][sourceType] == nil {
			slgAttrTable.data[attrType][sourceType] = make(map[string]int64)
		}
		slgAttrTable.data[attrType][sourceType][sourceKey] = value
	}
}

/*
功能: ClearSourceType 整体清空某一来源类型（如退盟时瞬间清空全部 AllianceTech 来源零残留）
*/
func (slgAttrTable *SlgAttrTable) ClearSourceType(sourceType int32) {
	for _, sourceMap := range slgAttrTable.data {
		delete(sourceMap, sourceType)
	}
}

/*
功能: Sum 返回指定属性类型的全来源聚合总值
*/
func (slgAttrTable *SlgAttrTable) Sum(attrType int32) int64 {
	sourceMap := slgAttrTable.data[attrType]
	var total int64
	for _, keyMap := range sourceMap {
		for _, value := range keyMap {
			total += value
		}
	}
	return total
}

/*
功能: SumBySource 返回指定属性类型在特定来源下的分项值
*/
func (slgAttrTable *SlgAttrTable) SumBySource(attrType int32, sourceType int32) int64 {
	sourceMap := slgAttrTable.data[attrType]
	if sourceMap == nil {
		return 0
	}
	var total int64
	for _, value := range sourceMap[sourceType] {
		total += value
	}
	return total
}

/*
功能: ToBattleSnapshot 导出出征冻结的战斗属性快照
*/
func (slgAttrTable *SlgAttrTable) ToBattleSnapshot() world.SlgBattleAttrSnapshot {
	return world.SlgBattleAttrSnapshot{
		Atk:            slgAttrTable.Sum(1),
		Def:            slgAttrTable.Sum(2),
		HP:             slgAttrTable.Sum(3),
		MarchSpeedBps:  slgAttrTable.Sum(4),
		GatherSpeedBps: slgAttrTable.Sum(5),
		LoadCapBps:     slgAttrTable.Sum(6),
		DmgUpBps:       slgAttrTable.Sum(12),
		DmgDownBps:     slgAttrTable.Sum(13),
		RageGainBps:    slgAttrTable.Sum(14),
		CritRateBps:    slgAttrTable.Sum(17),
		CritDmgBps:     slgAttrTable.Sum(18),
	}
}

/*
功能: ToAttrPanelProto 导出客户端展示用的分来源属性面板
*/
func (slgAttrTable *SlgAttrTable) ToAttrPanelProto(totalPower int64, warehouseProtectCap int64) *clientpb.SlgAttrPanel {
	attrTypes := make([]int32, 0, len(slgAttrTable.data))
	for attrType := range slgAttrTable.data {
		attrTypes = append(attrTypes, attrType)
	}
	sort.Slice(attrTypes, func(i, j int) bool { return attrTypes[i] < attrTypes[j] })

	entries := make([]*clientpb.SlgAttrSourceEntry, 0, len(attrTypes))
	for _, attrType := range attrTypes {
		total := slgAttrTable.Sum(attrType)
		if total == 0 {
			continue
		}
		entries = append(entries, &clientpb.SlgAttrSourceEntry{
			AttrType:     attrType,
			TotalValue:   total,
			FromBuild:    slgAttrTable.SumBySource(attrType, AttrSourceBuilding),
			FromTech:     slgAttrTable.SumBySource(attrType, AttrSourceTech),
			FromHero:     slgAttrTable.SumBySource(attrType, AttrSourceHero),
			FromAlliance: slgAttrTable.SumBySource(attrType, AttrSourceAllianceTech),
			FromBuff:     slgAttrTable.SumBySource(attrType, AttrSourceItemBuff) + slgAttrTable.SumBySource(attrType, AttrSourceKingdomBuff),
		})
	}

	marchLimit := int32(slgAttrTable.Sum(15))
	if marchLimit < 1 {
		marchLimit = 2
	}
	if marchLimit > 5 {
		marchLimit = 5
	}
	hospitalCapacity := int32(slgAttrTable.Sum(7))
	if hospitalCapacity < 2000 {
		hospitalCapacity = 2000
	}
	return &clientpb.SlgAttrPanel{
		TotalPower:          totalPower,
		MarchQueueLimit:     marchLimit,
		HospitalCap:         hospitalCapacity,
		WarehouseProtectCap: warehouseProtectCap,
		Entries:             entries,
	}
}
