package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgtransfer"
)

/*
KvK 赛季信息查询处理器
*/
type MsgSlgKvkInfoHandler struct {
	slgTransferService *slgtransfer.SlgTransferService `inject:""` //执行永久迁服预检、跨服快照搬迁与 KvK 进出流程
}

/*
功能: Handle 查询当前 KvK 赛程阶段与各区服阵营积分
*/
func (msgSlgKvkInfoHandler *MsgSlgKvkInfoHandler) Handle(playerActor *playeractor.PlayerActor, _ *clientpb.SlgKvkInfoReq) {
	msgSlgKvkInfoHandler.slgTransferService.HandleKvkInfo(playerActor)
}
