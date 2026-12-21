package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/alliance"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
我的联盟详情处理器
*/
type MsgAllianceInfoHandler struct {
	allianceService *alliance.AllianceService `inject:""` //代理路由联盟请求至独立联盟服并同步玩家本地状态
}

/*
功能: Handle 查询当前玩家所属联盟完整详情
*/
func (msgAllianceInfoHandler *MsgAllianceInfoHandler) Handle(playerActor *playeractor.PlayerActor, _ *clientpb.AllianceInfoReq) {
	msgAllianceInfoHandler.allianceService.HandleInfo(playerActor)
}
