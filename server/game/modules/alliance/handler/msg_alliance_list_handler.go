package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/alliance"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
联盟列表查询处理器
*/
type MsgAllianceListHandler struct {
	allianceService *alliance.AllianceService `inject:""` //代理路由联盟请求至独立联盟服并同步玩家本地状态
}

/*
功能: Handle 按区服查询本服联盟列表
*/
func (msgAllianceListHandler *MsgAllianceListHandler) Handle(playerActor *playeractor.PlayerActor, allianceListReq *clientpb.AllianceListReq) {
	msgAllianceListHandler.allianceService.HandleList(playerActor, allianceListReq)
}
