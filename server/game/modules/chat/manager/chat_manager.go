package manager

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	chatactor "simplegoactor/server/game/modules/chat/actor"
)

/*
本节点在线玩家广播接口（由 PlayerService 自动按接口注入）
*/
type OnlineBroadcaster interface {
	BroadcastRawToOnlinePlayers(msgID int32, body []byte) int32
}

/*
在 ServerChatActor 邮箱内维护本服世界频道聊天历史与广播
*/
type ChatManager struct {
	onlineBroadcaster OnlineBroadcaster `inject:"optional"` //向本服全部在线或指定在线玩家批量广播下行推送消息
}

/*
功能: HandleSendWorldChat 发送本服世界频道聊天消息、写入历史缓存并广播全服在线玩家
*/
func (chatManager *ChatManager) HandleSendWorldChat(
	chatActor *chatactor.ServerChatActor,
	ask *rpcpb.ServerChatSendAsk,
) (*rpcpb.ServerChatSendAnswer, error) {
	// 1. 校验聊天正文长度与历史条数上限
	state := chatActor.State
	limit := int(config.Global().ChatHistoryLimit)
	if limit <= 0 {
		limit = 100
	}
	content := strings.TrimSpace(ask.GetContent())
	maxLen := int(config.Global().ChatMaxContentLen)
	if maxLen <= 0 {
		maxLen = 200
	}
	if content == "" || utf8.RuneCountInString(content) > maxLen {
		return &rpcpb.ServerChatSendAnswer{Ok: false}, nil
	}

	// 2. 写入本服世界频道历史队列并广播全部在线玩家
	state.Seq++
	nowMs := clock.NowMillis()
	chatMsg := &clientpb.ChatMessage{
		MsgId:        fmt.Sprintf("wc-%d-%d", nowMs, state.Seq),
		Channel:      clientpb.ChatChannel_CHAT_CHANNEL_WORLD,
		SenderId:     ask.GetSenderId(),
		SenderName:   ask.GetSenderName(),
		SenderSector: ask.GetSenderSector(),
		AllianceTag:  ask.GetAllianceTag(),
		Content:      content,
		SentAtMs:     nowMs,
	}
	state.Messages = append(state.Messages, chatMsg)
	if len(state.Messages) > limit {
		state.Messages = state.Messages[len(state.Messages)-limit:]
	}
	if chatManager.onlineBroadcaster != nil {
		pushBytes, _ := proto.Marshal(&clientpb.ChatMsgPush{Message: chatMsg})
		chatManager.onlineBroadcaster.BroadcastRawToOnlinePlayers(int32(clientpb.MsgId_CHAT_MSG_PUSH), pushBytes)
	}
	raw, _ := proto.Marshal(chatMsg)
	return &rpcpb.ServerChatSendAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleQueryWorldChatHistory 查询本服世界频道最近聊天历史记录
*/
func (chatManager *ChatManager) HandleQueryWorldChatHistory(
	chatActor *chatactor.ServerChatActor,
	_ *rpcpb.ServerChatHistoryAsk,
) (*rpcpb.ServerChatHistoryAnswer, error) {
	raw, _ := proto.Marshal(&clientpb.ChatHistoryResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		Channel:  clientpb.ChatChannel_CHAT_CHANNEL_WORLD,
		Messages: chatActor.State.Messages,
	})
	return &rpcpb.ServerChatHistoryAnswer{Ok: true, PayloadRaw: raw}, nil
}

/*
功能: HandleShutdownWorldChat 优雅停服时关闭本服世界聊天 ServerChatActor
*/
func (chatManager *ChatManager) HandleShutdownWorldChat(chatActor *chatactor.ServerChatActor) (*rpcpb.ServerChatShutdownAnswer, error) {
	chatActor.Close()
	return &rpcpb.ServerChatShutdownAnswer{Ok: true}, nil
}
