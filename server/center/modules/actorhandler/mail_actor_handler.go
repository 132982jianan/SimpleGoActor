package actorhandler

import (
	"simplegoactor/server/center/modules/mail"
	mailactor "simplegoactor/server/center/modules/mail/actor"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
Center 节点玩家全局跨服邮箱 MailActor 消息注册器（实现 di.ActorHandler）
*/
type MailActorHandler struct {
	actorManager *actor.ActorManager `inject:""` //向 Actor 引擎挂载 MailActor 邮箱消息处理器
	mailService  *mail.MailService   `inject:""` //处理玩家跨服全局邮件发件、查询、已读、领奖核销与删除
}

/*
功能: RegisterActorHandlers 注册 MailActor 全部邮箱消息处理器
*/
func (mailActorHandler *MailActorHandler) RegisterActorHandlers() {
	mailBuilder := actor.ServeWith[mailactor.MailActorID, *mailactor.MailActorState](mailActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.PlayerActor -> Center.MailActor）按分类拉取玩家跨服邮箱列表。
	actor.ProtoRequestSpawn[*rpcpb.MailActorListAsk, *rpcpb.MailActorListAnswer](mailBuilder, mailActorHandler.mailService.HandleQueryPlayerMailList)

	//功能：（Game.PlayerActor -> Center.MailActor）标记单封或全部未读邮件为已读状态。
	actor.ProtoRequestSpawn[*rpcpb.MailActorReadAsk, *rpcpb.MailActorReadAnswer](mailBuilder, mailActorHandler.mailService.HandleMarkMailRead)

	//功能：（Game.PlayerActor -> Center.MailActor）幂等核销单封或全部邮件附件并返回待发放道具清单。
	actor.ProtoRequestSpawn[*rpcpb.MailActorClaimAsk, *rpcpb.MailActorClaimAnswer](mailBuilder, mailActorHandler.mailService.HandleClaimMailAttachments)

	//功能：（Game.PlayerActor -> Center.MailActor）删除单封邮件或批量清理已读无附件邮件。
	actor.ProtoRequestSpawn[*rpcpb.MailActorDeleteAsk, *rpcpb.MailActorDeleteAnswer](mailBuilder, mailActorHandler.mailService.HandleRemovePlayerMail)

	/***************非玩家请求***************/

	//功能：（Game.SlgBattleActor / Center.SlgKvkManager -> Center.MailActor）发送战报、侦查、采集或系统奖励邮件并推送未读红点。
	actor.ProtoRequestSpawn[*rpcpb.MailActorSendAsk, *rpcpb.MailActorSendAnswer](mailBuilder, mailActorHandler.mailService.HandleDeliverPlayerMail)

	//功能：（Center.MailService.Stop -> Center.MailActor）优雅停服时关闭玩家跨服邮箱 MailActor。
	actor.ProtoRequest[*rpcpb.CenterMailShutdownAsk, *rpcpb.CenterMailShutdownAnswer](mailBuilder, mailActorHandler.mailService.HandleShutdownMail)
}
