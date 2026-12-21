package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgtransfer"
)

/*
离开 KvK 战场返乡处理器
*/
type MsgSlgKvkExitHandler struct {
	slgTransferService *slgtransfer.SlgTransferService `inject:""` //执行永久迁服预检、跨服快照搬迁与 KvK 进出流程
}

/*
功能: Handle 召回战场部队并将最新快照回写本服恢复主城
*/
func (msgSlgKvkExitHandler *MsgSlgKvkExitHandler) Handle(playerActor *playeractor.PlayerActor, _ *clientpb.SlgKvkExitReq) {
	msgSlgKvkExitHandler.slgTransferService.HandleKvkExit(playerActor)
}
