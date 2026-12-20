package model

import (
	"testing"

	"simplegoactor/server/common/proto/clientpb"
)

func TestGomokuBoardWinDetectionAllDirections(t *testing.T) {
	// 1. 横向五连（黑棋胜）
	board := NewGomokuBoard()
	for i := int32(0); i < 4; i++ {
		if code := board.PlaceStone(7, 3+i, clientpb.GomokuColor_GOMOKU_COLOR_BLACK); code != clientpb.ErrorCode_ERROR_CODE_OK {
			t.Fatalf("black move %d failed: %v", i, code)
		}
		if code := board.PlaceStone(8, 3+i, clientpb.GomokuColor_GOMOKU_COLOR_WHITE); code != clientpb.ErrorCode_ERROR_CODE_OK {
			t.Fatalf("white move %d failed: %v", i, code)
		}
	}
	if code := board.PlaceStone(7, 7, clientpb.GomokuColor_GOMOKU_COLOR_BLACK); code != clientpb.ErrorCode_ERROR_CODE_OK {
		t.Fatalf("winning black move failed: %v", code)
	}
	if !board.Finished || board.WinnerColor != clientpb.GomokuColor_GOMOKU_COLOR_BLACK || board.EndReason != clientpb.GomokuEndReason_GOMOKU_END_FIVE_IN_ROW {
		t.Fatalf("expected black horizontal win, got finished=%v winner=%v reason=%v", board.Finished, board.WinnerColor, board.EndReason)
	}
	if len(board.WinningLine) != 5 {
		t.Fatalf("expected 5 winning stones, got %d", len(board.WinningLine))
	}

	// 2. 斜向六连（无禁手同样判胜）
	diagBoard := NewGomokuBoard()
	blackSeq := [][2]int32{{0, 0}, {1, 1}, {2, 2}, {4, 4}, {5, 5}, {3, 3}}
	whiteSeq := [][2]int32{{0, 14}, {1, 14}, {2, 14}, {3, 14}, {5, 14}}
	for i := 0; i < 5; i++ {
		if code := diagBoard.PlaceStone(blackSeq[i][0], blackSeq[i][1], clientpb.GomokuColor_GOMOKU_COLOR_BLACK); code != clientpb.ErrorCode_ERROR_CODE_OK {
			t.Fatalf("diag black %d failed: %v", i, code)
		}
		if code := diagBoard.PlaceStone(whiteSeq[i][0], whiteSeq[i][1], clientpb.GomokuColor_GOMOKU_COLOR_WHITE); code != clientpb.ErrorCode_ERROR_CODE_OK {
			t.Fatalf("diag white %d failed: %v", i, code)
		}
	}
	if code := diagBoard.PlaceStone(blackSeq[5][0], blackSeq[5][1], clientpb.GomokuColor_GOMOKU_COLOR_BLACK); code != clientpb.ErrorCode_ERROR_CODE_OK {
		t.Fatalf("diag black 6-in-a-row failed: %v", code)
	}
	if !diagBoard.Finished || len(diagBoard.WinningLine) != 6 {
		t.Fatalf("expected 6-in-a-row win without renju forbidden rules, got finished=%v line=%d", diagBoard.Finished, len(diagBoard.WinningLine))
	}

	// 3. 终局后禁止继续落子
	if code := diagBoard.PlaceStone(10, 10, clientpb.GomokuColor_GOMOKU_COLOR_WHITE); code != clientpb.ErrorCode_GOMOKU_GAME_ALREADY_OVER {
		t.Fatalf("expected GAME_ALREADY_OVER, got %v", code)
	}
}

func TestGomokuBoardValidationErrors(t *testing.T) {
	board := NewGomokuBoard()

	// 白棋抢先落子
	if code := board.PlaceStone(7, 7, clientpb.GomokuColor_GOMOKU_COLOR_WHITE); code != clientpb.ErrorCode_GOMOKU_NOT_YOUR_TURN {
		t.Fatalf("expected NOT_YOUR_TURN, got %v", code)
	}
	// 越界
	if code := board.PlaceStone(-1, 0, clientpb.GomokuColor_GOMOKU_COLOR_BLACK); code != clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM {
		t.Fatalf("expected INVALID_PARAM, got %v", code)
	}
	// 正常落黑子
	if code := board.PlaceStone(7, 7, clientpb.GomokuColor_GOMOKU_COLOR_BLACK); code != clientpb.ErrorCode_ERROR_CODE_OK {
		t.Fatalf("expected OK, got %v", code)
	}
	// 重复位置
	if code := board.PlaceStone(7, 7, clientpb.GomokuColor_GOMOKU_COLOR_WHITE); code != clientpb.ErrorCode_GOMOKU_CELL_OCCUPIED {
		t.Fatalf("expected CELL_OCCUPIED, got %v", code)
	}
}
