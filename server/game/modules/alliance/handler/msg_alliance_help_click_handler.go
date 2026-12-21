package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/alliance"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
一键帮助盟友处理器
*/
type MsgAllianceHelpClickHandler struct {
	allianceService *alliance.AllianceService `inject:""` //代理路由联盟请求至独立联盟服并同步玩家本地状态
}

/*
功能: Handle 一键帮助全部盟友队列并触发跨服减时推送
*/
func (msgAllianceHelpClickHandler *MsgAllianceHelpClickHandler) Handle(playerActor *playeractor.PlayerActor, _ *clientpb.AllianceHelpClickReq) {
	msgAllianceHelpClickHandler.allianceService.HandleHelpClick(playerActor)
}
