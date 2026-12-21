package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgtransfer"
)

/*
进入 KvK 战场处理器
*/
type MsgSlgKvkEnterHandler struct {
	slgTransferService *slgtransfer.SlgTransferService `inject:""` //执行永久迁服预检、跨服快照搬迁与 KvK 进出流程
}

/*
功能: Handle 设置本服主城虚影并将玩家快照切入 KvK 战场服
*/
func (msgSlgKvkEnterHandler *MsgSlgKvkEnterHandler) Handle(playerActor *playeractor.PlayerActor, _ *clientpb.SlgKvkEnterReq) {
	msgSlgKvkEnterHandler.slgTransferService.HandleKvkEnter(playerActor)
}
