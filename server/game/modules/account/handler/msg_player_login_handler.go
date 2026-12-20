package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/account"
	accountactor "simplegoactor/server/game/modules/account/actor"
	"simplegoactor/server/game/modules/network"
)

func init() {
	network.RegisterClientRequest(clientpb.MsgId_PLAYER_LOGIN_REQ, handlePlayerLoginReq)
}

// 功能：（Client -> AccountActor）处理 1 服角色登录请求
func handlePlayerLoginReq(accountActor *accountactor.AccountActor, request *clientpb.PlayerLoginReq) {
	singleton.Get[*account.AccountService]().HandlePlayerLogin(accountActor, request)
}
