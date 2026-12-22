package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/alliance"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
创建联盟处理器
*/
type MsgAllianceCreateHandler struct {
	allianceService *alliance.AllianceService `inject:""` //代理路由联盟请求至独立联盟服并同步玩家本地状态
}

/*
功能: Handle 在本服创建新联盟并绑定成员与科技加成
*/
func (msgAllianceCreateHandler *MsgAllianceCreateHandler) Handle(playerActor *playeractor.PlayerActor, allianceCreateReq *clientpb.AllianceCreateReq) {
	msgAllianceCreateHandler.allianceService.HandleCreate(playerActor, allianceCreateReq)
}
