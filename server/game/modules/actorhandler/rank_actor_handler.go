package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/rank"
	rankactor "simplegoactor/server/game/modules/rank/actor"
)

/*
Game 节点本服内存跳表排行 ServerRankActor 消息注册器（实现 di.ActorHandler）
*/
type RankActorHandler struct {
	actorManager *actor.ActorManager `inject:""` //向 Actor 引擎挂载 ServerRankActor 邮箱消息处理器
	rankService  *rank.RankService   `inject:""` //处理本服战力、击杀与联盟战力跳表榜更新、查询、摘除与刷盘
}

/*
功能: RegisterActorHandlers 注册 ServerRankActor 全部邮箱消息处理器
*/
func (rankActorHandler *RankActorHandler) RegisterActorHandlers() {
	rankBuilder := actor.ServeWith[rankactor.ServerRankActorID, *rankactor.ServerRankActorState](rankActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.PlayerActor -> Game.ServerRankActor）查询本服战力、击杀或联盟战力跳表榜 Top-N 与自身名次。
	actor.ProtoRequestSpawn[*rpcpb.ServerRankQueryAsk, *rpcpb.ServerRankQueryAnswer](rankBuilder, rankActorHandler.rankService.HandleQueryServerRankBoard)

	/***************非玩家请求***************/

	//功能：（Game.PlayerActor / Game.SlgBattleActor -> Game.ServerRankActor）更新或插入本服跳表榜实体分值与元数据。
	actor.ProtoRequestSpawn[*rpcpb.ServerRankUpsertAsk, *rpcpb.ServerRankUpsertAnswer](rankBuilder, rankActorHandler.rankService.HandleUpsertServerRankScore)

	//功能：（Game.SlgTransferManager -> Game.ServerRankActor）玩家迁服时从本服全部跳表榜摘除实体条目。
	actor.ProtoRequestSpawn[*rpcpb.ServerRankDeleteAsk, *rpcpb.ServerRankDeleteAnswer](rankBuilder, rankActorHandler.rankService.HandleDeleteServerRankEntity)

	//功能：（Game.RankService 30秒定时器 -> Game.ServerRankActor）将脏排行榜快照异步持久化落盘至 MongoDB。
	actor.ProtoRequestSpawn[*rpcpb.ServerRankFlushAsk, *rpcpb.ServerRankFlushAnswer](rankBuilder, rankActorHandler.rankService.HandleFlushServerRankBoards)

	//功能：（Game.RankService.Stop -> Game.ServerRankActor）优雅停服时持久化本服排行榜快照并关闭 ServerRankActor。
	actor.ProtoRequest[*rpcpb.ServerRankShutdownAsk, *rpcpb.ServerRankShutdownAnswer](rankBuilder, rankActorHandler.rankService.HandleShutdownServerRank)
}
