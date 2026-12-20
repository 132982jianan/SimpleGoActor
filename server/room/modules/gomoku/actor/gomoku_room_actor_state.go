package actor

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/room/modules/gomoku/model"
)

// RoomPlayerSlot 房间内单个对弈玩家席位状态
type RoomPlayerSlot struct {
	PlayerID   int64
	GameNodeID int32
	Brief      *clientpb.PlayerBrief
	Color      clientpb.GomokuColor
	Online     bool
}

// GomokuRoomActorState 五子棋对局房间纯内存状态（不入 MongoDB）
type GomokuRoomActorState struct {
	RoomID      int64
	Board       *model.GomokuBoard
	BlackPlayer *RoomPlayerSlot
	WhitePlayer *RoomPlayerSlot
}

// FindPlayerSlot 根据 playerID 查找己方与对手席位
func (gomokuRoomActorState *GomokuRoomActorState) FindPlayerSlot(playerID int64) (selfSlot *RoomPlayerSlot, opponentSlot *RoomPlayerSlot) {
	if gomokuRoomActorState.BlackPlayer != nil && gomokuRoomActorState.BlackPlayer.PlayerID == playerID {
		return gomokuRoomActorState.BlackPlayer, gomokuRoomActorState.WhitePlayer
	}
	if gomokuRoomActorState.WhitePlayer != nil && gomokuRoomActorState.WhitePlayer.PlayerID == playerID {
		return gomokuRoomActorState.WhitePlayer, gomokuRoomActorState.BlackPlayer
	}
	return nil, nil
}
