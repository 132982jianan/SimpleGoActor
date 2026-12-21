package actorhandler

import (
	"simplegoactor/server/center/modules/chat"
	chatactor "simplegoactor/server/center/modules/chat/actor"
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
Center 节点聊天 ChatActor 消息注册器（实现 di.ActorHandler）
*/
type ChatActorHandler struct {
	actorManager *actor.ActorManager `inject:""` //向 Actor 引擎挂载 ChatActor 邮箱消息处理器
	chatService  *chat.ChatService   `inject:""` //处理跨服战区聊天历史拉取与跨服联盟成员消息广播转发
}

/*
功能: RegisterActorHandlers 注册 ChatActor 全部邮箱消息处理器
*/
func (chatActorHandler *ChatActorHandler) RegisterActorHandlers() {
	chatBuilder := actor.ServeWith[chatactor.ChatActorID, *chatactor.ChatActorState](chatActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.PlayerActor -> Center.ChatActor）处理跨服战区与跨服联盟频道发言及全服实时广播。
	actor.ProtoRequestSpawn[*rpcpb.ChatActorSendAsk, *rpcpb.ChatActorSendAnswer](chatBuilder, chatActorHandler.chatService.HandleBroadcastCrossChat)

	//功能：（Game.PlayerActor -> Center.ChatActor）拉取跨服战区或跨服联盟频道历史聊天记录。
	actor.ProtoRequestSpawn[*rpcpb.ChatActorHistoryAsk, *rpcpb.ChatActorHistoryAnswer](chatBuilder, chatActorHandler.chatService.HandleQueryCrossChatHistory)

	/***************非玩家请求***************/

	//功能：（Center.ChatService.Stop -> Center.ChatActor）优雅停服时关闭跨服聊天 ChatActor。
	actor.ProtoRequest[*rpcpb.CenterCrossChatShutdownAsk, *rpcpb.CenterCrossChatShutdownAnswer](chatBuilder, chatActorHandler.chatService.HandleShutdownCrossChat)
}
