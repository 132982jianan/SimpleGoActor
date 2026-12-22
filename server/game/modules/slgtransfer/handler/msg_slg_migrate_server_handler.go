package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgtransfer"
)

/*
永久迁服执行处理器
*/
type MsgSlgMigrateServerHandler struct {
	slgTransferService *slgtransfer.SlgTransferService `inject:""` //执行永久迁服预检、跨服快照搬迁与 KvK 进出流程
}

/*
功能: Handle 执行玩家永久迁服（冻结原服、快照搬迁并下发切服票据）
*/
func (msgSlgMigrateServerHandler *MsgSlgMigrateServerHandler) Handle(playerActor *playeractor.PlayerActor, slgMigrateServerReq *clientpb.SlgMigrateServerReq) {
	msgSlgMigrateServerHandler.slgTransferService.HandleMigrateServer(playerActor, slgMigrateServerReq)
}
