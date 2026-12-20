package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/session"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

// MsgHeartHandler 客户端心跳请求处理器
type MsgHeartHandler struct {
	sessionService *session.SessionService `inject:""`
}

// 功能：（Client -> SessionActor）处理客户端心跳请求
func (msgHeartHandler *MsgHeartHandler) Handle(sessionActor *sessionactor.SessionActor, _ *clientpb.HeartReq) {
	msgHeartHandler.sessionService.HandleHeartBeat(sessionActor)
}
