package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/alliance"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
入盟审批处理器
*/
type MsgAllianceApproveHandler struct {
	allianceService *alliance.AllianceService `inject:""` //代理路由联盟请求至独立联盟服并同步玩家本地状态
}

/*
功能: Handle 由 R4/R5 管理员同意或拒绝入盟申请
*/
func (msgAllianceApproveHandler *MsgAllianceApproveHandler) Handle(playerActor *playeractor.PlayerActor, allianceApproveReq *clientpb.AllianceApproveReq) {
	msgAllianceApproveHandler.allianceService.HandleApprove(playerActor, allianceApproveReq)
}
