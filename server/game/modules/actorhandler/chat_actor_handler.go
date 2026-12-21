package actorhandler

import (
	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/game/modules/chat"
	chatactor "simplegoactor/server/game/modules/chat/actor"
)

/*
Game 节点本服世界聊天 ServerChatActor 消息注册器（实现 di.ActorHandler）
*/
type ChatActorHandler struct {
	actorManager *actor.ActorManager `inject:""` //向 Actor 引擎挂载 ServerChatActor 邮箱消息处理器
	chatService  *chat.ChatService   `inject:""` //处理本服世界聊天发言、历史记录查询与在线全服广播
}

/*
功能: RegisterActorHandlers 注册 ServerChatActor 全部邮箱消息处理器
*/
func (chatActorHandler *ChatActorHandler) RegisterActorHandlers() {
	chatBuilder := actor.ServeWith[chatactor.ServerChatActorID, *chatactor.ServerChatActorState](chatActorHandler.actorManager)

	/***************玩家请求***************/

	//功能：（Game.PlayerActor -> Game.ServerChatActor）发送本服世界频道聊天消息并广播全服在线玩家。
	actor.ProtoRequestSpawn[*rpcpb.ServerChatSendAsk, *rpcpb.ServerChatSendAnswer](chatBuilder, chatActorHandler.chatService.HandleSendWorldChat)

	//功能：（Game.PlayerActor -> Game.ServerChatActor）拉取本服世界频道最近聊天历史记录。
	actor.ProtoRequestSpawn[*rpcpb.ServerChatHistoryAsk, *rpcpb.ServerChatHistoryAnswer](chatBuilder, chatActorHandler.chatService.HandleQueryWorldChatHistory)

	/***************非玩家请求***************/

	//功能：（Game.ChatService.Stop -> Game.ServerChatActor）优雅停服时关闭本服世界聊天 ServerChatActor。
	actor.ProtoRequest[*rpcpb.ServerChatShutdownAsk, *rpcpb.ServerChatShutdownAnswer](chatBuilder, chatActorHandler.chatService.HandleShutdownWorldChat)
}
