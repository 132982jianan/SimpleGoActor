package actor

import "simplegoactor/server/common/proto/clientpb"

/*
本服世界频道最近 100 条历史消息缓存
*/
type ServerChatActorState struct {
	Seq      int64                   //消息或事件递增序号
	Messages []*clientpb.ChatMessage //本服世界聊天历史消息循环列表
}
