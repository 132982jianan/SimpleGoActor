package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/mail"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
邮件附件领取处理器
*/
type MsgMailClaimHandler struct {
	mailService *mail.MailService `inject:""` //代理调用 Center 全局邮件服务并在本服安全入包
}

/*
功能: Handle 核销邮件附件并将奖励道具入包落盘
*/
func (msgMailClaimHandler *MsgMailClaimHandler) Handle(playerActor *playeractor.PlayerActor, mailClaimReq *clientpb.MailClaimReq) {
	msgMailClaimHandler.mailService.HandleClaim(playerActor, mailClaimReq)
}
