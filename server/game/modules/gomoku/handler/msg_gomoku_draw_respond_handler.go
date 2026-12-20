package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/gomoku"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

// MsgGomokuDrawRespondHandler 五子棋回应求和请求处理器
type MsgGomokuDrawRespondHandler struct {
	gomokuService *gomoku.GomokuService `inject:""`
}

// 功能：（Client -> PlayerActor）处理五子棋回应求和请求
func (msgGomokuDrawRespondHandler *MsgGomokuDrawRespondHandler) Handle(playerActor *playeractor.PlayerActor, gomokuDrawRespondReq *clientpb.GomokuDrawRespondReq) {
	msgGomokuDrawRespondHandler.gomokuService.HandleDrawRespond(playerActor, gomokuDrawRespondReq)
}
