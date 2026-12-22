package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/alliance"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
联盟科技捐献处理器
*/
type MsgAllianceTechDonateHandler struct {
	allianceService *alliance.AllianceService `inject:""` //代理路由联盟请求至独立联盟服并同步玩家本地状态
}

/*
功能: Handle 消耗资源捐献联盟科技经验并同步全盟升级加成
*/
func (msgAllianceTechDonateHandler *MsgAllianceTechDonateHandler) Handle(playerActor *playeractor.PlayerActor, allianceTechDonateReq *clientpb.AllianceTechDonateReq) {
	msgAllianceTechDonateHandler.allianceService.HandleTechDonate(playerActor, allianceTechDonateReq)
}
