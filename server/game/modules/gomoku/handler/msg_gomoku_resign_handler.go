package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/gomoku"
	"simplegoactor/server/game/modules/network"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

func init() {
	network.RegisterClientRequest(clientpb.MsgId_GOMOKU_RESIGN_REQ, handleGomokuResignReq)
}

// 功能：（Client -> PlayerActor）处理五子棋主动认输请求
func handleGomokuResignReq(playerActor *playeractor.PlayerActor, request *clientpb.GomokuResignReq) {
	singleton.Get[*gomoku.GomokuService]().HandleResign(playerActor, request)
}
