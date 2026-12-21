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
type ServerRankActorHandler struct {
	actorManager *actor.ActorManager `inject:""` //向 Actor 引擎挂载 ServerRankActor 邮箱消息处理器
	rankService  *rank.RankService   `inject:""` //处理本服战力、击杀与联盟战力跳表榜更新、查询、摘除与刷盘
}

/*
功能: RegisterActorHandlers 注册 ServerRankActor 全部邮箱消息处理器
*/
func (serverRankActorHandler *ServerRankActorHandler) RegisterActorHandlers() {
	rankBuilder := actor.ServeWith[rankactor.ServerRankActorID, *rankactor.ServerRankActorState](serverRankActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.PlayerActor / Game.SlgTransferManager -> Game.ServerRankActor）串行处理本服战力、击杀与联盟战力跳表榜查询、更新、摘除与定时刷盘。
	actor.ProtoRequestSpawn[*rpcpb.ServerRankOpAsk, *rpcpb.ServerRankOpAnswer](rankBuilder, serverRankActorHandler.rankService.HandleServerRankOp)

	/***************非玩家请求***************/

	//功能：（Game.RankService.Stop -> Game.ServerRankActor）优雅停服时持久化本服排行榜快照并关闭 ServerRankActor。
	actor.ProtoRequest[*rpcpb.ServerRankShutdownAsk, *rpcpb.ServerRankShutdownAnswer](rankBuilder, serverRankActorHandler.rankService.HandleServerRankShutdown)
}
