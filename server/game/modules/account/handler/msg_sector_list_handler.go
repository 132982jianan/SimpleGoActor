package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/account"
	accountactor "simplegoactor/server/game/modules/account/actor"
)

// MsgSectorListHandler 固定 1 服区服列表请求处理器
type MsgSectorListHandler struct {
	accountService *account.AccountService `inject:""`
}

// 功能：（Client -> AccountActor）处理固定 1 服区服列表请求
func (msgSectorListHandler *MsgSectorListHandler) Handle(accountActor *accountactor.AccountActor, _ *clientpb.SectorListReq) {
	msgSectorListHandler.accountService.HandleSectorList(accountActor)
}
