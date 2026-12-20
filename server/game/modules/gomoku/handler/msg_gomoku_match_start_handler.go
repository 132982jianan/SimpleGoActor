package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/gomoku"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

// MsgGomokuMatchStartHandler 五子棋开始匹配请求处理器
type MsgGomokuMatchStartHandler struct {
	gomokuService *gomoku.GomokuService `inject:""`
}

// 功能：（Client -> PlayerActor）处理五子棋开始匹配请求
func (msgGomokuMatchStartHandler *MsgGomokuMatchStartHandler) Handle(playerActor *playeractor.PlayerActor, _ *clientpb.GomokuMatchStartReq) {
	msgGomokuMatchStartHandler.gomokuService.HandleMatchStart(playerActor)
}
