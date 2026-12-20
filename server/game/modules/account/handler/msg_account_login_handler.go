package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/account"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

// MsgAccountLoginHandler 调试账号登录请求处理器
type MsgAccountLoginHandler struct {
	accountService *account.AccountService `inject:""`
}

// 功能：（Client -> SessionActor）处理调试账号登录请求，触发创建 AccountActor 占位
func (msgAccountLoginHandler *MsgAccountLoginHandler) Handle(sessionActor *sessionactor.SessionActor, accountLoginReq *clientpb.AccountLoginReq) {
	msgAccountLoginHandler.accountService.HandleAccountLoginRequest(sessionActor, accountLoginReq)
}
