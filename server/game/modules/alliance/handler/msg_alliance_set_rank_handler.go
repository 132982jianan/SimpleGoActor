package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/alliance"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
成员职级调整处理器
*/
type MsgAllianceSetRankHandler struct {
	allianceService *alliance.AllianceService `inject:""` //代理路由联盟请求至独立联盟服并同步玩家本地状态
}

/*
功能: Handle 调整联盟成员职级(R1~R5)或独立官职
*/
func (msgAllianceSetRankHandler *MsgAllianceSetRankHandler) Handle(playerActor *playeractor.PlayerActor, allianceSetRankReq *clientpb.AllianceSetRankReq) {
	msgAllianceSetRankHandler.allianceService.HandleSetRank(playerActor, allianceSetRankReq)
}
