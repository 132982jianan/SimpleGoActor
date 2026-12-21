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

	//功能：（Game.PlayerActor / Game.SlgBattleActor -> Center.MailActor）串行处理玩家战报、侦查、采集与系统奖励邮件读写和幂等领奖。
	actor.ProtoRequestSpawn[*rpcpb.CenterMailOpAsk, *rpcpb.CenterMailOpAnswer](mailBuilder, mailActorHandler.mailService.HandleMailOp)

	/***************非玩家请求***************/

	//功能：（Center.MailService.Stop -> Center.MailActor）优雅停服时关闭玩家跨服邮箱 MailActor。
	actor.ProtoRequest[*rpcpb.CenterMailShutdownAsk, *rpcpb.CenterMailShutdownAnswer](mailBuilder, mailActorHandler.mailService.HandleMailShutdown)
}
