package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/alliance"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
联盟领地建旗处理器
*/
type MsgAllianceFlagBuildHandler struct {
	allianceService *alliance.AllianceService `inject:""` //代理路由联盟请求至独立联盟服并同步玩家本地状态
}

/*
功能: Handle 预占配额后在大地图放置联盟领地旗帜或要塞
*/
func (msgAllianceFlagBuildHandler *MsgAllianceFlagBuildHandler) Handle(playerActor *playeractor.PlayerActor, allianceFlagBuildReq *clientpb.AllianceFlagBuildReq) {
	msgAllianceFlagBuildHandler.allianceService.HandleFlagBuild(playerActor, allianceFlagBuildReq)
}
