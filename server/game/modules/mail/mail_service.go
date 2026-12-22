package mail

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/mail/manager"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
Game 节点战报与系统邮件领域对外唯一服务入口
*/
type MailService struct {
	mailManager *manager.MailManager `inject:""` //执行跨服邮箱代理查询、已读、领奖入包与删除逻辑
}

/*
功能: HandleList 拉取玩家跨服邮件列表并回发客户端
*/
func (mailService *MailService) HandleList(playerActor *playeractor.PlayerActor, mailListReq *clientpb.MailListReq) {
	mailService.mailManager.HandleList(playerActor, mailListReq)
}

/*
功能: HandleRead 标记单封或全部邮件为已读状态并回发客户端
*/
func (mailService *MailService) HandleRead(playerActor *playeractor.PlayerActor, mailReadReq *clientpb.MailReadReq) {
	mailService.mailManager.HandleRead(playerActor, mailReadReq)
}

/*
功能: HandleClaim 处理邮件附件领取请求，经 Center 核销后在玩家邮箱安全入包
*/
func (mailService *MailService) HandleClaim(playerActor *playeractor.PlayerActor, mailClaimReq *clientpb.MailClaimReq) {
	mailService.mailManager.HandleClaim(playerActor, mailClaimReq)
}

/*
功能: HandleDelete 处理单封或批量已读邮件删除请求
*/
func (mailService *MailService) HandleDelete(playerActor *playeractor.PlayerActor, mailDeleteReq *clientpb.MailDeleteReq) {
	mailService.mailManager.HandleDelete(playerActor, mailDeleteReq)
}
