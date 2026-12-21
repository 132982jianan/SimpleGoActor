package model

import (
	"math"

	worldsub "simplegoactor/server/common/db/subdoc/world"
)

/*
20×20 AOI 桶的全局与分块索引坐标
*/
type AoiCellCoord struct {
	RX    int32 // Region X (0..5)
	RY    int32 // Region Y (0..5)
	CellX int32 // Region 内桶 X (0..4)
	CellY int32 // Region 内桶 Y (0..4)
}

/*
功能: appendRasterizedCell 将单个地图瓦片坐标归一化后转换为去重的 AOI 桶坐标并追加至输出切片
*/
func appendRasterizedCell(
	tx, ty int32,
	mapSize, regionSize, cellSize int32,
	visited map[AoiCellCoord]struct{},
	out []AoiCellCoord,
) []AoiCellCoord {
	if tx < 0 {
		tx = 0
	}
	if ty < 0 {
		ty = 0
	}
	if tx >= mapSize {
		tx = mapSize - 1
	}
	if ty >= mapSize {
		ty = mapSize - 1
	}
	coord := AoiCellCoord{
		RX:    tx / regionSize,
		RY:    ty / regionSize,
		CellX: (tx % regionSize) / cellSize,
		CellY: (ty % regionSize) / cellSize,
	}
	if _, exists := visited[coord]; !exists {
		visited[coord] = struct{}{}
		out = append(out, coord)
	}
	return out
}

/*
功能: RasterizeLineCells 使用 DDA/超级覆盖光栅化算法计算整条行军折线途径的全部 20×20 AOI 桶，彻底解决跨格行军线可见性问题
*/
func RasterizeLineCells(waypoints []worldsub.SlgTilePos, mapSize int32, regionSize int32, cellSize int32) []AoiCellCoord {
	if len(waypoints) == 0 || cellSize <= 0 {
		return nil
	}
	visited := make(map[AoiCellCoord]struct{}, 16)
	out := make([]AoiCellCoord, 0, 16)

	if len(waypoints) == 1 {
		return appendRasterizedCell(waypoints[0].X, waypoints[0].Y, mapSize, regionSize, cellSize, visited, out)
	}

	for i := 0; i < len(waypoints)-1; i++ {
		x0 := float64(waypoints[i].X)
		y0 := float64(waypoints[i].Y)
		x1 := float64(waypoints[i+1].X)
		y1 := float64(waypoints[i+1].Y)

		dist := math.Hypot(x1-x0, y1-y0)
		steps := int(math.Ceil(dist / (float64(cellSize) * 0.45)))
		if steps < 1 {
			steps = 1
		}
		for s := 0; s <= steps; s++ {
			t := float64(s) / float64(steps)
			tx := int32(math.Round(x0 + (x1-x0)*t))
			ty := int32(math.Round(y0 + (y1-y0)*t))
			out = appendRasterizedCell(tx, ty, mapSize, regionSize, cellSize, visited, out)
		}
	}
	return out
}

/*
功能: RasterizeGlobalAoiCells 计算整条行军折线途径的全局 30×30 AOI 空间桶坐标列表（用于单 SlgMapActor 纯内存光轨索引）
*/
func RasterizeGlobalAoiCells(waypoints []worldsub.SlgTilePos, mapSize int32, cellSize int32) [][2]int32 {
	coords := RasterizeLineCells(waypoints, mapSize, mapSize, cellSize)
	out := make([][2]int32, 0, len(coords))
	for _, coord := range coords {
		out = append(out, [2]int32{coord.CellX, coord.CellY})
	}
	return out
}

/*
功能: PathLengthTiles 计算折线总长度（格数）
*/
func PathLengthTiles(waypoints []worldsub.SlgTilePos) float64 {
	var total float64
	for i := 0; i < len(waypoints)-1; i++ {
		total += math.Hypot(
			float64(waypoints[i+1].X-waypoints[i].X),
			float64(waypoints[i+1].Y-waypoints[i].Y),
		)
	}
	return total
}
