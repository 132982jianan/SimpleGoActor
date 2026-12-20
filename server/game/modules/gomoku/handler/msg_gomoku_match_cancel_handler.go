package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/gomoku"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

// MsgGomokuMatchCancelHandler 五子棋取消匹配请求处理器
type MsgGomokuMatchCancelHandler struct {
	gomokuService *gomoku.GomokuService `inject:""`
}

// 功能：（Client -> PlayerActor）处理五子棋取消匹配请求
func (msgGomokuMatchCancelHandler *MsgGomokuMatchCancelHandler) Handle(playerActor *playeractor.PlayerActor, _ *clientpb.GomokuMatchCancelReq) {
	msgGomokuMatchCancelHandler.gomokuService.HandleMatchCancel(playerActor)
}
