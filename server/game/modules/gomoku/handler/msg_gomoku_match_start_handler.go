package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/gomoku"
	"simplegoactor/server/game/modules/network"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

func init() {
	network.RegisterClientRequest(clientpb.MsgId_GOMOKU_MATCH_START_REQ, handleGomokuMatchStartReq)
}

// 功能：（Client -> PlayerActor）处理五子棋开始匹配请求
func handleGomokuMatchStartReq(playerActor *playeractor.PlayerActor, request *clientpb.GomokuMatchStartReq) {
	singleton.Get[*gomoku.GomokuService]().HandleMatchStart(playerActor, request)
}
