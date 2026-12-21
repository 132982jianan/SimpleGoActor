package model

import (
	"math"
	"sync"

	"simplegoactor/server/common/proto/clientpb"
)

const (
	DefaultMapSize    = 600 //默认大地图总边长瓦片数（600×600）
	DefaultRegionGrid = 6   //默认大地图每边生态配额分块数（6×6 = 36 生态区）
	DefaultRegionSize = 100 //单个生态区边长瓦片数（600 / 6）
	DefaultAoiCell    = 20  //单个纯内存 AOI 九宫格分桶边长瓦片数（20×20）
	DefaultAoiGrid    = 30  //全图每边纯内存 AOI 分桶数量（600 / 20 = 30×30 = 900 桶）
)

/*
共享只读大地图山河障碍位图（600×600 仅占 45 KB 内存，全进程无锁只读共享） 包含三层同心生态带（Zone 1 外环安全区、Zone 2 中环争夺区、Zone 3 核心王座区）、 环形护城河、山脉阻挡与 4 座跨河石桥咽喉关隘。
*/
type SlgTerrainMap struct {
	Size       int32            //地图边长或容器大小
	RegionGrid int32            //大地图每边划分的 Region 网格数量（默认 6）
	RegionSize int32            //单个 Region 网格的瓦片边长（默认 100）
	blocked    []uint64         //大地图障碍物位图数组（true 表示不可通行）
	Strategics []StrategicPoint //战略建筑（王座/关隘/圣坛）摘要列表
}

var (
	sharedTerrainOnce sync.Once
	sharedTerrain     *SlgTerrainMap
)

/*
功能: SharedTerrainMap 返回全局共享只读 600×600 地形位图实例
*/
func SharedTerrainMap() *SlgTerrainMap {
	sharedTerrainOnce.Do(func() {
		sharedTerrain = NewTerrainMap(DefaultMapSize, DefaultRegionGrid)
	})
	return sharedTerrain
}

/*
功能: NewTerrainMap 构建确定性山河地形位图
*/
func NewTerrainMap(mapSize int32, regionGrid int32) *SlgTerrainMap {
	totalCells := int(mapSize) * int(mapSize)
	tm := &SlgTerrainMap{
		Size:       mapSize,
		RegionGrid: regionGrid,
		RegionSize: mapSize / regionGrid,
		blocked:    make([]uint64, (totalCells+63)/64),
	}

	cx := float64(mapSize) / 2.0
	cy := float64(mapSize) / 2.0

	// 1. 构建内外两圈天然水系与山脉带，并在四向正交方向留出宽阔石桥咽喉关隘（宽 12 格）
	for y := int32(0); y < mapSize; y++ {
		for x := int32(0); x < mapSize; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			dist := math.Hypot(dx, dy)

			// 地图边缘 3 格山脉边界
			if x < 3 || y < 3 || x >= mapSize-3 || y >= mapSize-3 {
				tm.setBlocked(x, y, true)
				continue
			}

			// 内河圈（半径 118~122，包裹 Zone 3 核心王座区）
			if dist >= 118 && dist <= 122 {
				if math.Abs(dx) > 8 && math.Abs(dy) > 8 {
					tm.setBlocked(x, y, true)
				}
				continue
			}

			// 外环山岭带（半径 210~214，分隔 Zone 1 安全区与 Zone 2 争夺区）
			if dist >= 210 && dist <= 214 {
				if math.Abs(dx) > 10 && math.Abs(dy) > 10 {
					tm.setBlocked(x, y, true)
				}
				continue
			}

			// 若干点缀性山丘障碍（确定性哈希分布，避开中心广场与道路）
			if dist > 45 && math.Abs(dx) > 16 && math.Abs(dy) > 16 {
				if ((x/18*31+y/18*17)%29 == 0) && (x%18 >= 7 && x%18 <= 9) && (y%18 >= 7 && y%18 <= 9) {
					tm.setBlocked(x, y, true)
				}
			}
		}
	}

	// 2. 确定中心 4×4 帝国王座 + 4 座跨河石桥关隘 + 4 座增益圣坛
	mid := mapSize / 2
	wonderType := int32(clientpb.SlgMapObjType_SLG_MAP_OBJ_WONDER)
	passGateType := int32(clientpb.SlgMapObjType_SLG_MAP_OBJ_PASS_GATE)
	altarType := int32(clientpb.SlgMapObjType_SLG_MAP_OBJ_ALTAR)
	tm.Strategics = []StrategicPoint{
		{ObjType: wonderType, ConfigID: 1201, Name: "帝国王座奇观", X: mid - 2, Y: mid - 2, Footprint: 4},
		{ObjType: passGateType, ConfigID: 1001, Name: "北境石桥关隘", X: mid - 1, Y: mid - 120, Footprint: 2},
		{ObjType: passGateType, ConfigID: 1001, Name: "南境石桥关隘", X: mid - 1, Y: mid + 118, Footprint: 2},
		{ObjType: passGateType, ConfigID: 1001, Name: "西境石桥关隘", X: mid - 120, Y: mid - 1, Footprint: 2},
		{ObjType: passGateType, ConfigID: 1001, Name: "东境石桥关隘", X: mid + 118, Y: mid - 1, Footprint: 2},
		{ObjType: altarType, ConfigID: 1101, Name: "烈焰圣坛", X: mid - 60, Y: mid - 60, Footprint: 2},
		{ObjType: altarType, ConfigID: 1101, Name: "风暴圣坛", X: mid + 58, Y: mid - 60, Footprint: 2},
		{ObjType: altarType, ConfigID: 1101, Name: "圣光圣坛", X: mid - 60, Y: mid + 58, Footprint: 2},
		{ObjType: altarType, ConfigID: 1101, Name: "大地圣坛", X: mid + 58, Y: mid + 58, Footprint: 2},
	}

	// 确保所有战略据点周边 3 格通畅
	for _, sp := range tm.Strategics {
		for dy := int32(-3); dy <= sp.Footprint+2; dy++ {
			for dx := int32(-3); dx <= sp.Footprint+2; dx++ {
				if tm.InBounds(sp.X+dx, sp.Y+dy) {
					tm.setBlocked(sp.X+dx, sp.Y+dy, false)
				}
			}
		}
	}
	return tm
}

/*
功能: setBlocked 将地形网格指定坐标标记为障碍物不可通行
*/
func (slgTerrainMap *SlgTerrainMap) setBlocked(x, y int32, val bool) {
	if !slgTerrainMap.InBounds(x, y) {
		return
	}
	idx := int(y)*int(slgTerrainMap.Size) + int(x)
	word := idx >> 6
	bit := uint64(1) << uint(idx&63)
	if val {
		slgTerrainMap.blocked[word] |= bit
	} else {
		slgTerrainMap.blocked[word] &^= bit
	}
}

/*
功能: InBounds 校验坐标是否在大地图合法边界内
*/
func (slgTerrainMap *SlgTerrainMap) InBounds(x, y int32) bool {
	return x >= 0 && y >= 0 && x < slgTerrainMap.Size && y < slgTerrainMap.Size
}

/*
功能: IsBlocked 判断单格是否为山河阻挡
*/
func (slgTerrainMap *SlgTerrainMap) IsBlocked(x, y int32) bool {
	if !slgTerrainMap.InBounds(x, y) {
		return true
	}
	idx := int(y)*int(slgTerrainMap.Size) + int(x)
	return (slgTerrainMap.blocked[idx>>6] & (uint64(1) << uint(idx&63))) != 0
}

/*
功能: IsFootprintPassable 检查 footprint×footprint 区域是否均无山河阻挡
*/
func (slgTerrainMap *SlgTerrainMap) IsFootprintPassable(x, y, footprint int32) bool {
	if footprint <= 0 {
		footprint = 1
	}
	for dy := int32(0); dy < footprint; dy++ {
		for dx := int32(0); dx < footprint; dx++ {
			if slgTerrainMap.IsBlocked(x+dx, y+dy) {
				return false
			}
		}
	}
	return true
}

/*
功能: ZoneOf 返回坐标所属三层同心生态带（1=外环安全区 2=中环争夺区 3=核心王座区）
*/
func (slgTerrainMap *SlgTerrainMap) ZoneOf(x, y int32) int32 {
	cx := float64(slgTerrainMap.Size) / 2.0
	cy := float64(slgTerrainMap.Size) / 2.0
	dist := math.Hypot(float64(x)-cx, float64(y)-cy)
	if dist <= 120 {
		return 3
	}
	if dist <= 212 {
		return 2
	}
	return 1
}

/*
功能: RegionOf 返回坐标所属 Region 分块坐标 (rx, ry)（0..5）
*/
func (slgTerrainMap *SlgTerrainMap) RegionOf(x, y int32) (int32, int32) {
	rx := x / slgTerrainMap.RegionSize
	ry := y / slgTerrainMap.RegionSize
	if rx < 0 {
		rx = 0
	}
	if rx >= slgTerrainMap.RegionGrid {
		rx = slgTerrainMap.RegionGrid - 1
	}
	if ry < 0 {
		ry = 0
	}
	if ry >= slgTerrainMap.RegionGrid {
		ry = slgTerrainMap.RegionGrid - 1
	}
	return rx, ry
}
