package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/slgtransfer"
	transferactor "simplegoactor/server/game/modules/slgtransfer/actor"
)

/*
Game 节点同构切服票据仲裁 SlgTransferActor 消息注册器（实现 di.ActorHandler）
*/
type SlgTransferActorHandler struct {
	slgTransferService *slgtransfer.SlgTransferService `inject:""` //在 SlgTransferActor 内串行签发、预检与原子核销一次性切服票据
}

/*
功能: RegisterActorHandlers 注册 SlgTransferActor 全部邮箱消息处理器
*/
func (slgTransferActorHandler *SlgTransferActorHandler) RegisterActorHandlers() {
	transferBuilder := actor.Serve[transferactor.SlgTransferActorID, *transferactor.SlgTransferActorState]()

	/***************玩家请求***************/

	//功能：（Game.SessionActor -> Game.SlgTransferActor）只读预检一次性切服票据对应的真实账号（不核销票据，不拉起空 Actor）。
	actor.ProtoRequest[*rpcpb.SlgTransferTokenPeekAsk, *rpcpb.SlgTransferTokenPeekAnswer](transferBuilder, slgTransferActorHandler.slgTransferService.HandlePeekTransferToken)

	//功能：（Game.AccountActor -> Game.SlgTransferActor）原子核销一次性切服票据防重放（不拉起空 Actor）。
	actor.ProtoRequest[*rpcpb.SlgTransferTokenConsumeAsk, *rpcpb.SlgTransferTokenConsumeAnswer](transferBuilder, slgTransferActorHandler.slgTransferService.HandleConsumeTransferToken)

	/***************非玩家请求***************/

	//功能：（Game.GameRpcImpl -> Game.SlgTransferActor）目标服接档成功时签发 30 秒一次性跨服切服登录票据。
	actor.ProtoRequestSpawn[*rpcpb.SlgTransferTokenIssueAsk, *rpcpb.SlgTransferTokenIssueAnswer](transferBuilder, slgTransferActorHandler.slgTransferService.HandleIssueTransferToken)

	//功能：（Game.SlgTransferService.Stop -> Game.SlgTransferActor）优雅停服关闭 SlgTransferActor。
	actor.ProtoRequest[*rpcpb.SlgTransferShutdownAsk, *rpcpb.SlgTransferShutdownAnswer](transferBuilder, slgTransferActorHandler.slgTransferService.HandleShutdownTransfer)
}
