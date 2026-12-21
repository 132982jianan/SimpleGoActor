package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/alliance"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
联盟待助队列列表处理器
*/
type MsgAllianceHelpListHandler struct {
	allianceService *alliance.AllianceService `inject:""` //代理路由联盟请求至独立联盟服并同步玩家本地状态
}

/*
功能: Handle 查询盟友正在等待加速帮助的队列列表
*/
func (msgAllianceHelpListHandler *MsgAllianceHelpListHandler) Handle(playerActor *playeractor.PlayerActor, _ *clientpb.AllianceHelpListReq) {
	msgAllianceHelpListHandler.allianceService.HandleHelpList(playerActor)
}
