package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/gomoku"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

// MsgGomokuMoveHandler 五子棋落子请求处理器
type MsgGomokuMoveHandler struct {
	gomokuService *gomoku.GomokuService `inject:""`
}

// 功能：（Client -> PlayerActor）处理五子棋落子请求
func (msgGomokuMoveHandler *MsgGomokuMoveHandler) Handle(playerActor *playeractor.PlayerActor, gomokuMoveReq *clientpb.GomokuMoveReq) {
	msgGomokuMoveHandler.gomokuService.HandleMove(playerActor, gomokuMoveReq)
}
