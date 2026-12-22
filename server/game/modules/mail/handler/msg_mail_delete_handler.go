package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/mail"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
邮件删除清理处理器
*/
type MsgMailDeleteHandler struct {
	mailService *mail.MailService `inject:""` //代理调用 Center 全局邮件服务并在本服安全入包
}

/*
功能: Handle 删除单封邮件或批量清理已读无附件邮件
*/
func (msgMailDeleteHandler *MsgMailDeleteHandler) Handle(playerActor *playeractor.PlayerActor, mailDeleteReq *clientpb.MailDeleteReq) {
	msgMailDeleteHandler.mailService.HandleDelete(playerActor, mailDeleteReq)
}
