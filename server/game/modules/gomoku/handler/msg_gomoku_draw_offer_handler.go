package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/gomoku"
	"simplegoactor/server/game/modules/network"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

func init() {
	network.RegisterClientRequest(clientpb.MsgId_GOMOKU_DRAW_OFFER_REQ, handleGomokuDrawOfferReq)
}

// 功能：（Client -> PlayerActor）处理五子棋发起求和请求
func handleGomokuDrawOfferReq(playerActor *playeractor.PlayerActor, request *clientpb.GomokuDrawOfferReq) {
	singleton.Get[*gomoku.GomokuService]().HandleDrawOffer(playerActor, request)
}
