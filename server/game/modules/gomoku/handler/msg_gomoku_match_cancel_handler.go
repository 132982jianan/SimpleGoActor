package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/gomoku"
	"simplegoactor/server/game/modules/network"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

func init() {
	network.RegisterClientRequest(clientpb.MsgId_GOMOKU_MATCH_CANCEL_REQ, handleGomokuMatchCancelReq)
}

// 功能：（Client -> PlayerActor）处理五子棋取消匹配请求
func handleGomokuMatchCancelReq(playerActor *playeractor.PlayerActor, request *clientpb.GomokuMatchCancelReq) {
	singleton.Get[*gomoku.GomokuService]().HandleMatchCancel(playerActor, request)
}
