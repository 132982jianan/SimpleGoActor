package model

import "simplegoactor/server/common/proto/clientpb"

const (
	// BoardSize 五子棋标准棋盘边长（15x15）
	BoardSize = 15
	// BoardCellCount 棋盘总交叉点数（225）
	BoardCellCount = BoardSize * BoardSize
)

// GomokuBoard 五子棋纯内存对局引擎（15x15 无禁手，横/竖/斜 >= 5 子判胜，225 格满盘判和）
type GomokuBoard struct {
	Cells             [BoardCellCount]clientpb.GomokuColor
	CurrentTurn       clientpb.GomokuColor
	MoveCount         int32
	LastMoveRow       int32
	LastMoveCol       int32
	LastMoveColor     clientpb.GomokuColor
	PendingDrawFromID int64
	Finished          bool
	WinnerColor       clientpb.GomokuColor
	EndReason         clientpb.GomokuEndReason
	WinningLine       []*clientpb.GomokuMovePoint
}

// NewGomokuBoard 创建开局初始棋盘（黑棋先手）
func NewGomokuBoard() *GomokuBoard {
	return &GomokuBoard{
		CurrentTurn: clientpb.GomokuColor_GOMOKU_COLOR_BLACK,
		LastMoveRow: -1,
		LastMoveCol: -1,
	}
}

// PlaceStone 执行一次落子并判定胜负或满盘和棋
func (gomokuBoard *GomokuBoard) PlaceStone(row int32, col int32, stoneColor clientpb.GomokuColor) clientpb.ErrorCode {
	if gomokuBoard.Finished {
		return clientpb.ErrorCode_GOMOKU_GAME_ALREADY_OVER
	}
	if row < 0 || row >= BoardSize || col < 0 || col >= BoardSize {
		return clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM
	}
	if stoneColor != gomokuBoard.CurrentTurn {
		return clientpb.ErrorCode_GOMOKU_NOT_YOUR_TURN
	}
	cellIndex := int(row)*BoardSize + int(col)
	if gomokuBoard.Cells[cellIndex] != clientpb.GomokuColor_GOMOKU_COLOR_NONE {
		return clientpb.ErrorCode_GOMOKU_CELL_OCCUPIED
	}

	gomokuBoard.Cells[cellIndex] = stoneColor
	gomokuBoard.MoveCount++
	gomokuBoard.LastMoveRow = row
	gomokuBoard.LastMoveCol = col
	gomokuBoard.LastMoveColor = stoneColor
	gomokuBoard.PendingDrawFromID = 0

	if winningLine := gomokuBoard.detectWinningLine(row, col, stoneColor); len(winningLine) >= 5 {
		gomokuBoard.Finished = true
		gomokuBoard.WinnerColor = stoneColor
		gomokuBoard.EndReason = clientpb.GomokuEndReason_GOMOKU_END_FIVE_IN_ROW
		gomokuBoard.WinningLine = winningLine
		return clientpb.ErrorCode_ERROR_CODE_OK
	}

	if gomokuBoard.MoveCount >= BoardCellCount {
		gomokuBoard.Finished = true
		gomokuBoard.WinnerColor = clientpb.GomokuColor_GOMOKU_COLOR_NONE
		gomokuBoard.EndReason = clientpb.GomokuEndReason_GOMOKU_END_BOARD_FULL
		return clientpb.ErrorCode_ERROR_CODE_OK
	}

	if stoneColor == clientpb.GomokuColor_GOMOKU_COLOR_BLACK {
		gomokuBoard.CurrentTurn = clientpb.GomokuColor_GOMOKU_COLOR_WHITE
	} else {
		gomokuBoard.CurrentTurn = clientpb.GomokuColor_GOMOKU_COLOR_BLACK
	}
	return clientpb.ErrorCode_ERROR_CODE_OK
}

// SnapshotCells 返回长度为 225 的棋盘格快照切片
func (gomokuBoard *GomokuBoard) SnapshotCells() []int32 {
	cells := make([]int32, BoardCellCount)
	for i, stoneColor := range gomokuBoard.Cells {
		cells[i] = int32(stoneColor)
	}
	return cells
}

// LastMovePoint 返回最后一手落子坐标点
func (gomokuBoard *GomokuBoard) LastMovePoint() *clientpb.GomokuMovePoint {
	return &clientpb.GomokuMovePoint{
		Row:   gomokuBoard.LastMoveRow,
		Col:   gomokuBoard.LastMoveCol,
		Color: gomokuBoard.LastMoveColor,
	}
}

func (gomokuBoard *GomokuBoard) detectWinningLine(row int32, col int32, stoneColor clientpb.GomokuColor) []*clientpb.GomokuMovePoint {
	directions := [][2]int32{
		{0, 1},  // 横向
		{1, 0},  // 纵向
		{1, 1},  // 主对角线
		{1, -1}, // 副对角线
	}

	for _, direction := range directions {
		deltaRow, deltaCol := direction[0], direction[1]
		connectedPoints := make([]*clientpb.GomokuMovePoint, 0, 5)

		// 沿负方向回溯到同色起点
		startRow, startCol := row, col
		for {
			prevRow, prevCol := startRow-deltaRow, startCol-deltaCol
			if !gomokuBoard.isSameColor(prevRow, prevCol, stoneColor) {
				break
			}
			startRow, startCol = prevRow, prevCol
		}

		// 从起点沿正方向收集所有连续同色棋子
		currRow, currCol := startRow, startCol
		for gomokuBoard.isSameColor(currRow, currCol, stoneColor) {
			connectedPoints = append(connectedPoints, &clientpb.GomokuMovePoint{
				Row:   currRow,
				Col:   currCol,
				Color: stoneColor,
			})
			currRow += deltaRow
			currCol += deltaCol
		}

		if len(connectedPoints) >= 5 {
			return connectedPoints
		}
	}
	return nil
}

func (gomokuBoard *GomokuBoard) isSameColor(row int32, col int32, stoneColor clientpb.GomokuColor) bool {
	if row < 0 || row >= BoardSize || col < 0 || col >= BoardSize {
		return false
	}
	return gomokuBoard.Cells[int(row)*BoardSize+int(col)] == stoneColor
}
