package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/account"
	"simplegoactor/server/game/modules/network"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

func init() {
	network.RegisterClientRequest(clientpb.MsgId_ACCOUNT_LOGIN_REQ, handleAccountLoginReq)
}

// 功能：（Client -> SessionActor）处理调试账号登录请求，触发创建 AccountActor 占位
func handleAccountLoginReq(sessionActor *sessionactor.SessionActor, request *clientpb.AccountLoginReq) {
	singleton.Get[*account.AccountService]().HandleAccountLoginRequest(sessionActor, request)
}
