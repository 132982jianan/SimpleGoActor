package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/gomoku"
	"simplegoactor/server/game/modules/network"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

func init() {
	network.RegisterClientRequest(clientpb.MsgId_GOMOKU_DRAW_RESPOND_REQ, handleGomokuDrawRespondReq)
}

// 功能：（Client -> PlayerActor）处理五子棋回应求和请求
func handleGomokuDrawRespondReq(playerActor *playeractor.PlayerActor, request *clientpb.GomokuDrawRespondReq) {
	singleton.Get[*gomoku.GomokuService]().HandleDrawRespond(playerActor, request)
}
