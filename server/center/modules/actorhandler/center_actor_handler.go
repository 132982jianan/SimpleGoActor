package actorhandler

import (
	"simplegoactor/server/center/modules/crosschat"
	chatactor "simplegoactor/server/center/modules/crosschat/actor"
	"simplegoactor/server/center/modules/crossrank"
	rankactor "simplegoactor/server/center/modules/crossrank/actor"
	"simplegoactor/server/center/modules/mail"
	mailactor "simplegoactor/server/center/modules/mail/actor"
	"simplegoactor/server/center/modules/slgkvk"
	kvkactor "simplegoactor/server/center/modules/slgkvk/actor"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
Center 跨服协调服全部 Actor 协议注册器（实现 di.ActorHandler）
*/
type CenterActorHandler struct {
	actorManager     *actor.ActorManager         `inject:""` //向 Actor 引擎挂载 Center 节点全部跨服 Actor 处理器
	slgKvkService    *slgkvk.SlgKvkService       `inject:""` //处理 KvK 赛季 5 阶段协调与返乡调度
	mailService      *mail.MailService           `inject:""` //处理玩家跨服全局邮件发件、已读、领奖与删除
	crossChatService *crosschat.CrossChatService `inject:""` //处理跨服战区与联盟跨服聊天消息转发
	crossRankService *crossrank.CrossRankService `inject:""` //处理 KvK 跨服内存跳表三榜更新与查询
}

/*
功能: RegisterActorHandlers 统一注册 KvK、Mail、CrossChat 与 CrossRank 全部邮箱消息处理器
*/
func (centerActorHandler *CenterActorHandler) RegisterActorHandlers() {
	centerActorHandler.registerKvkActorHandlers()
	centerActorHandler.registerMailActorHandlers()
	centerActorHandler.registerCrossChatActorHandlers()
	centerActorHandler.registerCrossRankActorHandlers()
}

/*
功能: registerKvkActorHandlers 注册 KvK 赛季总控协调者 SlgKvkSupervisorActor 的邮箱消息
*/
func (centerActorHandler *CenterActorHandler) registerKvkActorHandlers() {
	kvkBuilder := actor.ServeWith[kvkactor.SlgKvkSupervisorActorID, *kvkactor.SlgKvkSupervisorActorState](centerActorHandler.actorManager)
	// 功能: 处理 KvK 赛程查询、阶段推进、积分累计与赛季结算
	actor.ProtoRequestSpawn[*rpcpb.CenterKvkOpAsk, *rpcpb.CenterKvkOpAnswer](kvkBuilder, centerActorHandler.slgKvkService.HandleKvkOp)
	// 功能: 优雅停服时持久化赛季状态并关闭 KvK 协调器
	actor.ProtoRequest[*rpcpb.CenterKvkShutdownAsk, *rpcpb.CenterKvkShutdownAnswer](
		kvkBuilder,
		func(slgKvkSupervisorActor *kvkactor.SlgKvkSupervisorActor, _ *rpcpb.CenterKvkShutdownAsk) (*rpcpb.CenterKvkShutdownAnswer, error) {
			return centerActorHandler.slgKvkService.HandleKvkShutdown(slgKvkSupervisorActor)
		},
	)
}

/*
功能: registerMailActorHandlers 注册玩家全局跨服邮箱 MailActor 的邮箱消息
*/
func (centerActorHandler *CenterActorHandler) registerMailActorHandlers() {
	mailBuilder := actor.ServeWith[mailactor.MailActorID, *mailactor.MailActorState](centerActorHandler.actorManager)
	// 功能: 串行处理玩家战报、侦查、采集与系统奖励邮件
	actor.ProtoRequestSpawn[*rpcpb.CenterMailOpAsk, *rpcpb.CenterMailOpAnswer](mailBuilder, centerActorHandler.mailService.HandleMailOp)
	// 功能: 优雅停服时关闭邮箱 MailActor
	actor.ProtoRequest[*rpcpb.CenterMailShutdownAsk, *rpcpb.CenterMailShutdownAnswer](
		mailBuilder,
		func(mailActor *mailactor.MailActor, _ *rpcpb.CenterMailShutdownAsk) (*rpcpb.CenterMailShutdownAnswer, error) {
			return centerActorHandler.mailService.HandleMailShutdown(mailActor)
		},
	)
}

/*
功能: registerCrossChatActorHandlers 注册跨服聊天单例 CrossChatActor 的邮箱消息
*/
func (centerActorHandler *CenterActorHandler) registerCrossChatActorHandlers() {
	crossChatBuilder := actor.ServeWith[chatactor.CrossChatActorID, *chatactor.CrossChatActorState](centerActorHandler.actorManager)
	// 功能: 处理跨服战区聊天与联盟跨服消息广播转发
	actor.ProtoRequestSpawn[*rpcpb.CenterCrossChatOpAsk, *rpcpb.CenterCrossChatOpAnswer](crossChatBuilder, centerActorHandler.crossChatService.HandleCrossChatOp)
	// 功能: 优雅停服时关闭跨服聊天 CrossChatActor
	actor.ProtoRequest[*rpcpb.CenterCrossChatShutdownAsk, *rpcpb.CenterCrossChatShutdownAnswer](
		crossChatBuilder,
		func(crossChatActor *chatactor.CrossChatActor, _ *rpcpb.CenterCrossChatShutdownAsk) (*rpcpb.CenterCrossChatShutdownAnswer, error) {
			return centerActorHandler.crossChatService.HandleCrossChatShutdown(crossChatActor)
		},
	)
}

/*
功能: registerCrossRankActorHandlers 注册 KvK 跨服排行榜 CrossRankActor 的邮箱消息
*/
func (centerActorHandler *CenterActorHandler) registerCrossRankActorHandlers() {
	crossRankBuilder := actor.ServeWith[rankactor.CrossRankActorID, *rankactor.CrossRankActorState](centerActorHandler.actorManager)
	// 功能: 维护 KvK 跨服个人、联盟与区服内存跳表三榜
	actor.ProtoRequestSpawn[*rpcpb.CenterCrossRankOpAsk, *rpcpb.CenterCrossRankOpAnswer](crossRankBuilder, centerActorHandler.crossRankService.HandleCrossRankOp)
	// 功能: 优雅停服时持久化跨服排行榜并关闭 CrossRankActor
	actor.ProtoRequest[*rpcpb.CenterCrossRankShutdownAsk, *rpcpb.CenterCrossRankShutdownAnswer](
		crossRankBuilder,
		func(crossRankActor *rankactor.CrossRankActor, _ *rpcpb.CenterCrossRankShutdownAsk) (*rpcpb.CenterCrossRankShutdownAnswer, error) {
			return centerActorHandler.crossRankService.HandleCrossRankShutdown(crossRankActor)
		},
	)
}
