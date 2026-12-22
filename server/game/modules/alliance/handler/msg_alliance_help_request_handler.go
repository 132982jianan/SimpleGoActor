package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/alliance"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
发起联盟求助处理器
*/
type MsgAllianceHelpRequestHandler struct {
	allianceService *alliance.AllianceService `inject:""` //代理路由联盟请求至独立联盟服并同步玩家本地状态
}

/*
功能: Handle 将己方进行中内城队列发布到联盟互助列表
*/
func (msgAllianceHelpRequestHandler *MsgAllianceHelpRequestHandler) Handle(playerActor *playeractor.PlayerActor, allianceHelpRequestReq *clientpb.AllianceHelpRequestReq) {
	msgAllianceHelpRequestHandler.allianceService.HandleHelpRequest(playerActor, allianceHelpRequestReq)
}
