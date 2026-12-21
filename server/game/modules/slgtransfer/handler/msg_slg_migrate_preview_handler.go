package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgtransfer"
)

/*
永久迁服前置预检处理器
*/
type MsgSlgMigratePreviewHandler struct {
	slgTransferService *slgtransfer.SlgTransferService `inject:""` //执行永久迁服预检、跨服快照搬迁与 KvK 进出流程
}

/*
功能: Handle 查询永久迁服前置条件与可选目标区服列表
*/
func (msgSlgMigratePreviewHandler *MsgSlgMigratePreviewHandler) Handle(playerActor *playeractor.PlayerActor, _ *clientpb.SlgMigratePreviewReq) {
	msgSlgMigratePreviewHandler.slgTransferService.HandleMigratePreview(playerActor)
}
