package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

// MsgDailyClaimHandler 上海时区每日领豆请求处理器
type MsgDailyClaimHandler struct {
	playerService *player.PlayerService `inject:""`
}

// 功能：（Client -> PlayerActor）处理上海时区每日领豆请求
func (msgDailyClaimHandler *MsgDailyClaimHandler) Handle(playerActor *playeractor.PlayerActor, _ *clientpb.DailyClaimReq) {
	msgDailyClaimHandler.playerService.HandleDailyClaim(playerActor)
}
