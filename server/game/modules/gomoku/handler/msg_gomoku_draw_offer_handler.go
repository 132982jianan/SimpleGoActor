package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/gomoku"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

// MsgGomokuDrawOfferHandler 五子棋发起求和请求处理器
type MsgGomokuDrawOfferHandler struct {
	gomokuService *gomoku.GomokuService `inject:""`
}

// 功能：（Client -> PlayerActor）处理五子棋发起求和请求
func (msgGomokuDrawOfferHandler *MsgGomokuDrawOfferHandler) Handle(playerActor *playeractor.PlayerActor, gomokuDrawOfferReq *clientpb.GomokuDrawOfferReq) {
	msgGomokuDrawOfferHandler.gomokuService.HandleDrawOffer(playerActor, gomokuDrawOfferReq)
}
