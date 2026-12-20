package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/gomoku"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

// MsgGomokuResignHandler 五子棋主动认输请求处理器
type MsgGomokuResignHandler struct {
	gomokuService *gomoku.GomokuService `inject:""`
}

// 功能：（Client -> PlayerActor）处理五子棋主动认输请求
func (msgGomokuResignHandler *MsgGomokuResignHandler) Handle(playerActor *playeractor.PlayerActor, gomokuResignReq *clientpb.GomokuResignReq) {
	msgGomokuResignHandler.gomokuService.HandleResign(playerActor, gomokuResignReq)
}
