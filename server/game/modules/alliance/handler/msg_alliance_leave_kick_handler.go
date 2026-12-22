package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/alliance"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
退盟与踢人处理器
*/
type MsgAllianceLeaveKickHandler struct {
	allianceService *alliance.AllianceService `inject:""` //代理路由联盟请求至独立联盟服并同步玩家本地状态
}

/*
功能: Handle 处理玩家主动退盟或管理员踢出成员
*/
func (msgAllianceLeaveKickHandler *MsgAllianceLeaveKickHandler) Handle(playerActor *playeractor.PlayerActor, allianceLeaveOrKickReq *clientpb.AllianceLeaveOrKickReq) {
	msgAllianceLeaveKickHandler.allianceService.HandleLeaveOrKick(playerActor, allianceLeaveOrKickReq)
}
