package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/network"
	"simplegoactor/server/game/modules/session"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

func init() {
	network.RegisterClientRequest(clientpb.MsgId_HEART_REQ, handleHeartReq)
}

// 功能：（Client -> SessionActor）处理客户端心跳请求
func handleHeartReq(sessionActor *sessionactor.SessionActor, request *clientpb.HeartReq) {
	singleton.Get[*session.SessionService]().HandleHeartBeat(sessionActor, request)
}
