package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/mail"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
邮件已读标记处理器
*/
type MsgMailReadHandler struct {
	mailService *mail.MailService `inject:""` //代理调用 Center 全局邮件服务并在本服安全入包
}

/*
功能: Handle 标记单封或全部邮件为已读状态
*/
func (msgMailReadHandler *MsgMailReadHandler) Handle(playerActor *playeractor.PlayerActor, mailReadReq *clientpb.MailReadReq) {
	msgMailReadHandler.mailService.HandleRead(playerActor, mailReadReq)
}
