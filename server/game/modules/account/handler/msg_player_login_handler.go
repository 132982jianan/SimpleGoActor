package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/account"
	sessionactor "simplegoactor/server/game/modules/session/actor"
)

/*
角色直连与切服登录处理器
*/
type MsgPlayerLoginHandler struct {
	accountService *account.AccountService `inject:""` //执行直连角色登录、创角与一次性切服票据校验
}

/*
功能: Handle 处理一服一进程直连角色登录、创角或切服票据登录请求
*/
func (msgPlayerLoginHandler *MsgPlayerLoginHandler) Handle(sessionActor *sessionactor.SessionActor, playerLoginReq *clientpb.PlayerLoginReq) {
	msgPlayerLoginHandler.accountService.HandlePlayerLoginRequest(sessionActor, playerLoginReq)
}
