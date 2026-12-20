package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/singleton"
	"simplegoactor/server/game/modules/network"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

func init() {
	network.RegisterClientRequest(clientpb.MsgId_DAILY_CLAIM_REQ, handleDailyClaimReq)
}

// 功能：（Client -> PlayerActor）处理上海时区每日领豆请求
func handleDailyClaimReq(playerActor *playeractor.PlayerActor, request *clientpb.DailyClaimReq) {
	singleton.Get[*player.PlayerService]().HandleDailyClaim(playerActor, request)
}
