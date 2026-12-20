package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/account"
	accountactor "simplegoactor/server/game/modules/account/actor"
)

// MsgPlayerLoginHandler 1 服角色登录请求处理器
type MsgPlayerLoginHandler struct {
	accountService *account.AccountService `inject:""`
}

// 功能：（Client -> AccountActor）处理 1 服角色登录请求
func (msgPlayerLoginHandler *MsgPlayerLoginHandler) Handle(accountActor *accountactor.AccountActor, playerLoginReq *clientpb.PlayerLoginReq) {
	msgPlayerLoginHandler.accountService.HandlePlayerLogin(accountActor, playerLoginReq)
}
