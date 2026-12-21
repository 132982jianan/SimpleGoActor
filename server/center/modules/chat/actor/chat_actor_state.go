package actor

import "simplegoactor/server/common/proto/clientpb"

/*
Center 节点跨服战区与各联盟内存聊天历史缓存状态
*/
type ChatActorState struct {
	Seq            int64                             //消息递增序号
	CrossMessages  []*clientpb.ChatMessage           //跨服战区公共频道历史消息队列
	AllianceMsgMap map[int64][]*clientpb.ChatMessage //各联盟 ID 对应的跨服聊天历史消息队列
}
