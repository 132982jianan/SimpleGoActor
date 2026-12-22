package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/alliance"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
入盟申请处理器
*/
type MsgAllianceApplyHandler struct {
	allianceService *alliance.AllianceService `inject:""` //代理路由联盟请求至独立联盟服并同步玩家本地状态
}

/*
功能: Handle 向本服目标联盟提交入盟申请
*/
func (msgAllianceApplyHandler *MsgAllianceApplyHandler) Handle(playerActor *playeractor.PlayerActor, allianceApplyReq *clientpb.AllianceApplyReq) {
	msgAllianceApplyHandler.allianceService.HandleApply(playerActor, allianceApplyReq)
}
