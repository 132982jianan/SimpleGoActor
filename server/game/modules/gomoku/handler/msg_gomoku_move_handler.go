package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/gomoku"
	"simplegoactor/server/game/modules/network"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

func init() {
	network.RegisterClientRequest(clientpb.MsgId_GOMOKU_MOVE_REQ, handleGomokuMoveReq)
}

// 功能：（Client -> PlayerActor）处理五子棋落子请求
func handleGomokuMoveReq(playerActor *playeractor.PlayerActor, request *clientpb.GomokuMoveReq) {
	singleton.Get[*gomoku.GomokuService]().HandleMove(playerActor, request)
}
