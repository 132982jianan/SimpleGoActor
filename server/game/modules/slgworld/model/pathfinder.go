package model

import (
	"container/heap"
	"math"

	worldsub "simplegoactor/server/common/db/subdoc/world"
)

/*
功能: FindPath 三段式零外部依赖纯 Go 寻路： Step 1: Bresenham LOS 直线快速检测（无阻挡 0ms 返回 2 点） Step 2: 遇山河阻挡走 8 方向网格 A*（自动绕石桥关隘，步数受控上限防卡顿） Step 3: String-Pulling 折点抽稀为 2~8 个平滑拐点 若 ignoreTerrain == true（高速斥候侦查），直接返回起终直线 2 点。
*/
func FindPath(tm *SlgTerrainMap, startX, startY, endX, endY int32, ignoreTerrain bool) []worldsub.SlgTilePos {
	if startX == endX && startY == endY {
		return []worldsub.SlgTilePos{{X: startX, Y: startY}}
	}
	if ignoreTerrain || HasLineOfSight(tm, startX, startY, endX, endY) {
		return []worldsub.SlgTilePos{
			{X: startX, Y: startY},
			{X: endX, Y: endY},
		}
	}

	raw := astar8Dir(tm, startX, startY, endX, endY, 18000)
	if len(raw) < 2 {
		// 极端情况下（例如目标点本身位于不可通行边界内），兜底返回近似折线
		return []worldsub.SlgTilePos{
			{X: startX, Y: startY},
			{X: endX, Y: endY},
		}
	}
	return stringPull(tm, raw)
}

/*
功能: HasLineOfSight Bresenham 网格直线可视检测
*/
func HasLineOfSight(tm *SlgTerrainMap, x0, y0, x1, y1 int32) bool {
	dx := abs32(x1 - x0)
	dy := abs32(y1 - y0)
	sx := int32(-1)
	if x0 < x1 {
		sx = 1
	}
	sy := int32(-1)
	if y0 < y1 {
		sy = 1
	}
	err := dx - dy
	cx, cy := x0, y0
	for {
		if (cx != x0 || cy != y0) && (cx != x1 || cy != y1) && tm.IsBlocked(cx, cy) {
			return false
		}
		if cx == x1 && cy == y1 {
			return true
		}
		e2 := err * 2
		if e2 > -dy {
			err -= dy
			cx += sx
		}
		if e2 < dx {
			err += dx
			cy += sy
		}
	}
}

/*
大地图 8 方向 A* 寻路算法优先队列节点
*/
type astarNode struct {
	x, y int32   //网格节点 X 坐标与 Y 坐标
	g, f float64 //A* 寻路已走代价 g 与估价总代价 f
}

type astarHeap []astarNode

/*
功能: Len 返回集合或堆中当前元素数量
*/
func (astarHeapRef astarHeap) Len() int { return len(astarHeapRef) }

/*
功能: Less 比较堆或排序结构中两个索引元素的优先级顺序
*/
func (astarHeapRef astarHeap) Less(i, j int) bool { return astarHeapRef[i].f < astarHeapRef[j].f }

/*
功能: Swap 交换堆或排序结构中两个索引位置的元素
*/
func (astarHeapRef astarHeap) Swap(i, j int) {
	astarHeapRef[i], astarHeapRef[j] = astarHeapRef[j], astarHeapRef[i]
}

/*
功能: Push 向优先队列或容器追加新元素
*/
func (astarHeapRef *astarHeap) Push(x any) { *astarHeapRef = append(*astarHeapRef, x.(astarNode)) }

/*
功能: Pop 从优先队列或容器弹出末尾元素
*/
func (astarHeapRef *astarHeap) Pop() any {
	old := *astarHeapRef
	n := len(old)
	item := old[n-1]
	*astarHeapRef = old[:n-1]
	return item
}

var dirs8 = [8][2]int32{
	{1, 0}, {-1, 0}, {0, 1}, {0, -1},
	{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
}

/*
功能: tileFlatKey 将二维地图瓦片坐标映射为一维扁平索引键
*/
func tileFlatKey(x, y int32, size int) int {
	return int(y)*size + int(x)
}

/*
功能: octileHeuristic 计算 8 方向 A* 寻路的精确 Octile 启发式距离
*/
func octileHeuristic(x, y, ex, ey int32) float64 {
	dx := math.Abs(float64(x - ex))
	dy := math.Abs(float64(y - ey))
	return math.Max(dx, dy) + (math.Sqrt2-1)*math.Min(dx, dy)
}

/*
功能: astar8Dir 在地形网格上执行 8 方向 A* 寻路并避开不可通行障碍物
*/
func astar8Dir(tm *SlgTerrainMap, sx, sy, ex, ey int32, maxExpand int) []worldsub.SlgTilePos {
	size := int(tm.Size)
	gScore := make(map[int]float64, 1024)
	cameFrom := make(map[int]int, 1024)
	closed := make(map[int]bool, 1024)

	startKey := tileFlatKey(sx, sy, size)
	endKey := tileFlatKey(ex, ey, size)
	gScore[startKey] = 0

	open := &astarHeap{{x: sx, y: sy, g: 0, f: octileHeuristic(sx, sy, ex, ey)}}
	heap.Init(open)

	expanded := 0
	for open.Len() > 0 && expanded < maxExpand {
		curr := heap.Pop(open).(astarNode)
		currKey := tileFlatKey(curr.x, curr.y, size)
		if closed[currKey] {
			continue
		}
		if currKey == endKey {
			return reconstructPath(cameFrom, startKey, endKey, size)
		}
		closed[currKey] = true
		expanded++

		for idx, d := range dirs8 {
			nx, ny := curr.x+d[0], curr.y+d[1]
			if !tm.InBounds(nx, ny) {
				continue
			}
			nKey := tileFlatKey(nx, ny, size)
			if closed[nKey] {
				continue
			}
			if nKey != endKey && tm.IsBlocked(nx, ny) {
				continue
			}
			stepCost := 1.0
			if idx >= 4 {
				if tm.IsBlocked(curr.x+d[0], curr.y) || tm.IsBlocked(curr.x, curr.y+d[1]) {
					continue
				}
				stepCost = math.Sqrt2
			}
			tentativeG := curr.g + stepCost
			if oldG, ok := gScore[nKey]; !ok || tentativeG < oldG {
				gScore[nKey] = tentativeG
				cameFrom[nKey] = currKey
				heap.Push(open, astarNode{x: nx, y: ny, g: tentativeG, f: tentativeG + octileHeuristic(nx, ny, ex, ey)})
			}
		}
	}
	return nil
}

/*
功能: reconstructPath 从 A* 寻路终点节点反向回溯并简化生成完整路径点列表
*/
func reconstructPath(cameFrom map[int]int, startKey, endKey, size int) []worldsub.SlgTilePos {
	rev := make([]worldsub.SlgTilePos, 0, 64)
	cur := endKey
	for cur != startKey {
		rev = append(rev, worldsub.SlgTilePos{X: int32(cur % size), Y: int32(cur / size)})
		prev, ok := cameFrom[cur]
		if !ok {
			break
		}
		cur = prev
	}
	rev = append(rev, worldsub.SlgTilePos{X: int32(startKey % size), Y: int32(startKey / size)})
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

/*
功能: stringPull 贪心折点抽稀，将稠密网格路径精简为最少可视拐点
*/
func stringPull(tm *SlgTerrainMap, path []worldsub.SlgTilePos) []worldsub.SlgTilePos {
	if len(path) <= 2 {
		return path
	}
	out := []worldsub.SlgTilePos{path[0]}
	anchor := 0
	for anchor < len(path)-1 {
		furthest := anchor + 1
		for probe := len(path) - 1; probe > anchor+1; probe-- {
			if HasLineOfSight(tm, path[anchor].X, path[anchor].Y, path[probe].X, path[probe].Y) {
				furthest = probe
				break
			}
		}
		out = append(out, path[furthest])
		anchor = furthest
	}
	return out
}

/*
功能: abs32 计算 32 位有符号整数的绝对值
*/
func abs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}
