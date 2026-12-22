package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/mail"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
邮箱列表查询处理器
*/
type MsgMailListHandler struct {
	mailService *mail.MailService `inject:""` //代理调用 Center 全局邮件服务并在本服安全入包
}

/*
功能: Handle 查询玩家跨服邮箱列表与未读计数
*/
func (msgMailListHandler *MsgMailListHandler) Handle(playerActor *playeractor.PlayerActor, mailListReq *clientpb.MailListReq) {
	msgMailListHandler.mailService.HandleList(playerActor, mailListReq)
}
