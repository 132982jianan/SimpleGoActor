package model

import (
	"math"

	"simplegoactor/server/common/db/world"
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
	tileX, tileY int32,
	mapSize, regionSize, cellSize int32,
	visited map[AoiCellCoord]struct{},
	cellCoords []AoiCellCoord,
) []AoiCellCoord {
	if tileX < 0 {
		tileX = 0
	}
	if tileY < 0 {
		tileY = 0
	}
	if tileX >= mapSize {
		tileX = mapSize - 1
	}
	if tileY >= mapSize {
		tileY = mapSize - 1
	}
	cellCoord := AoiCellCoord{
		RX:    tileX / regionSize,
		RY:    tileY / regionSize,
		CellX: (tileX % regionSize) / cellSize,
		CellY: (tileY % regionSize) / cellSize,
	}
	if _, exists := visited[cellCoord]; !exists {
		visited[cellCoord] = struct{}{}
		cellCoords = append(cellCoords, cellCoord)
	}
	return cellCoords
}

/*
功能: RasterizeLineCells 使用 DDA/超级覆盖光栅化算法计算整条行军折线途径的全部 20×20 AOI 桶，彻底解决跨格行军线可见性问题
*/
func RasterizeLineCells(waypoints []world.SlgTilePos, mapSize int32, regionSize int32, cellSize int32) []AoiCellCoord {
	if len(waypoints) == 0 || cellSize <= 0 {
		return nil
	}
	visited := make(map[AoiCellCoord]struct{}, 16)
	cellCoords := make([]AoiCellCoord, 0, 16)

	if len(waypoints) == 1 {
		return appendRasterizedCell(waypoints[0].X, waypoints[0].Y, mapSize, regionSize, cellSize, visited, cellCoords)
	}

	for i := 0; i < len(waypoints)-1; i++ {
		startX := float64(waypoints[i].X)
		startY := float64(waypoints[i].Y)
		endX := float64(waypoints[i+1].X)
		endY := float64(waypoints[i+1].Y)

		segmentDist := math.Hypot(endX-startX, endY-startY)
		steps := int(math.Ceil(segmentDist / (float64(cellSize) * 0.45)))
		if steps < 1 {
			steps = 1
		}
		for stepIndex := 0; stepIndex <= steps; stepIndex++ {
			ratio := float64(stepIndex) / float64(steps)
			tileX := int32(math.Round(startX + (endX-startX)*ratio))
			tileY := int32(math.Round(startY + (endY-startY)*ratio))
			cellCoords = appendRasterizedCell(tileX, tileY, mapSize, regionSize, cellSize, visited, cellCoords)
		}
	}
	return cellCoords
}

/*
功能: RasterizeGlobalAoiCells 计算整条行军折线途径的全局 30×30 AOI 空间桶坐标列表（用于单 SlgMapActor 纯内存光轨索引）
*/
func RasterizeGlobalAoiCells(waypoints []world.SlgTilePos, mapSize int32, cellSize int32) [][2]int32 {
	lineCellCoords := RasterizeLineCells(waypoints, mapSize, mapSize, cellSize)
	globalCellCoords := make([][2]int32, 0, len(lineCellCoords))
	for _, cellCoord := range lineCellCoords {
		globalCellCoords = append(globalCellCoords, [2]int32{cellCoord.CellX, cellCoord.CellY})
	}
	return globalCellCoords
}

/*
功能: PathLengthTiles 计算折线总长度（格数）
*/
func PathLengthTiles(waypoints []world.SlgTilePos) float64 {
	var total float64
	for i := 0; i < len(waypoints)-1; i++ {
		total += math.Hypot(
			float64(waypoints[i+1].X-waypoints[i].X),
			float64(waypoints[i+1].Y-waypoints[i].Y),
		)
	}
	return total
}
