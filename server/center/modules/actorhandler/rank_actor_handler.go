package actorhandler

import (
	"simplegoactor/server/center/modules/rank"
	rankactor "simplegoactor/server/center/modules/rank/actor"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
Center 节点排行榜 RankActor 消息注册器（实现 di.ActorHandler）
*/
type RankActorHandler struct {
	actorManager *actor.ActorManager `inject:""` //向 Actor 引擎挂载 RankActor 邮箱消息处理器
	rankService  *rank.RankService   `inject:""` //维护 KvK 跨服个人、联盟与区服内存跳表三榜更新与查询
}

/*
功能: RegisterActorHandlers 注册 RankActor 全部邮箱消息处理器
*/
func (rankActorHandler *RankActorHandler) RegisterActorHandlers() {
	rankBuilder := actor.ServeWith[rankactor.RankActorID, *rankactor.RankActorState](rankActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.PlayerActor / Game.SlgBattleActor -> Center.RankActor）查询或上报 KvK 跨服个人、联盟与区服内存跳表三榜。
	actor.ProtoRequestSpawn[*rpcpb.CenterCrossRankOpAsk, *rpcpb.CenterCrossRankOpAnswer](rankBuilder, rankActorHandler.rankService.HandleRankOp)

	/***************非玩家请求***************/

	//功能：（Center.RankService.Stop -> Center.RankActor）优雅停服时持久化跨服排行榜快照并关闭 RankActor。
	actor.ProtoRequest[*rpcpb.CenterCrossRankShutdownAsk, *rpcpb.CenterCrossRankShutdownAnswer](rankBuilder, rankActorHandler.rankService.HandleRankShutdown)
}
