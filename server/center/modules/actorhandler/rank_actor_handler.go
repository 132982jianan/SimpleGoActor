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

	//功能：（Game.PlayerActor -> Center.RankActor）查询 KvK 跨服个人、联盟或区服跳表排行榜 Top-N 与自身名次。
	actor.ProtoRequestSpawn[*rpcpb.RankActorQueryAsk, *rpcpb.RankActorQueryAnswer](rankBuilder, rankActorHandler.rankService.HandleQueryCrossRankBoard)

	/***************非玩家请求***************/

	//功能：（Game.SlgBattleActor / Game.PlayerActor -> Center.RankActor）增量累计 KvK 个人、联盟与区服阵营三榜跳表积分。
	actor.ProtoRequestSpawn[*rpcpb.RankActorAddScoreAsk, *rpcpb.RankActorAddScoreAnswer](rankBuilder, rankActorHandler.rankService.HandleAddCrossRankScore)

	//功能：（Center.SlgKvkManager -> Center.RankActor）新赛季重置全部跨服跳表排行榜。
	actor.ProtoRequestSpawn[*rpcpb.RankActorResetAsk, *rpcpb.RankActorResetAnswer](rankBuilder, rankActorHandler.rankService.HandleResetCrossRankBoards)

	//功能：（Center.SlgKvkManager -> Center.RankActor）导出个人榜与区服阵营榜完整快照供赛季结算使用。
	actor.ProtoRequestSpawn[*rpcpb.RankActorExportAsk, *rpcpb.RankActorExportAnswer](rankBuilder, rankActorHandler.rankService.HandleExportCrossRankSnapshot)

	//功能：（Center.RankService.Stop -> Center.RankActor）优雅停服时关闭跨服排行榜 RankActor。
	actor.ProtoRequest[*rpcpb.CenterCrossRankShutdownAsk, *rpcpb.CenterCrossRankShutdownAnswer](rankBuilder, rankActorHandler.rankService.HandleShutdownCrossRank)
}
