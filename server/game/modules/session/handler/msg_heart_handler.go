package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/session"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

/*
客户端心跳消息处理器
*/
type MsgHeartHandler struct {
	sessionService *session.SessionService `inject:""` //处理客户端心跳并回传服务端逻辑时间戳
}

/*
功能: Handle 响应客户端心跳并同步服务端当前逻辑时间戳
*/
func (msgHeartHandler *MsgHeartHandler) Handle(sessionActor *sessionactor.SessionActor, _ *clientpb.HeartReq) {
	msgHeartHandler.sessionService.HandleHeartBeat(sessionActor)
}
