package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/account"
	accountactor "simplegoactor/server/game/modules/account/actor"
	"simplegoactor/server/game/modules/network"
)

func init() {
	network.RegisterClientRequest(clientpb.MsgId_SECTOR_LIST_REQ, handleSectorListReq)
}

// 功能：（Client -> AccountActor）处理固定 1 服区服列表请求
func handleSectorListReq(accountActor *accountactor.AccountActor, request *clientpb.SectorListReq) {
	singleton.Get[*account.AccountService]().HandleSectorList(accountActor, request)
}
