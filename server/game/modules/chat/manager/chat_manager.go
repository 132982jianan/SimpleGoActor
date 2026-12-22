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
	BroadcastPlayerActorPushRaw(msgID int32, body []byte) int32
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
	serverChatActor *chatactor.ServerChatActor,
	serverChatSendAsk *rpcpb.ServerChatSendAsk,
) (*rpcpb.ServerChatSendAnswer, error) {
	// 1. 校验聊天正文长度与历史条数上限
	chatState := serverChatActor.State
	historyLimit := int(config.Global().ChatHistoryLimit)
	if historyLimit <= 0 {
		historyLimit = 100
	}
	content := strings.TrimSpace(serverChatSendAsk.GetContent())
	maxLength := int(config.Global().ChatMaxContentLen)
	if maxLength <= 0 {
		maxLength = 200
	}
	if content == "" || utf8.RuneCountInString(content) > maxLength {
		return &rpcpb.ServerChatSendAnswer{Ok: false}, nil
	}

	// 2. 写入本服世界频道历史队列并广播全部在线玩家
	chatState.Seq++
	nowMillis := clock.NowMillis()
	chatMessage := &clientpb.ChatMessage{
		MsgId:        fmt.Sprintf("wc-%d-%d", nowMillis, chatState.Seq),
		Channel:      clientpb.ChatChannel_CHAT_CHANNEL_WORLD,
		SenderId:     serverChatSendAsk.GetSenderId(),
		SenderName:   serverChatSendAsk.GetSenderName(),
		SenderSector: serverChatSendAsk.GetSenderSector(),
		AllianceTag:  serverChatSendAsk.GetAllianceTag(),
		Content:      content,
		SentAtMs:     nowMillis,
	}
	chatState.Messages = append(chatState.Messages, chatMessage)
	if len(chatState.Messages) > historyLimit {
		chatState.Messages = chatState.Messages[len(chatState.Messages)-historyLimit:]
	}
	if chatManager.onlineBroadcaster != nil {
		pushBytes, _ := proto.Marshal(&clientpb.ChatMsgPush{Message: chatMessage})
		chatManager.onlineBroadcaster.BroadcastPlayerActorPushRaw(int32(clientpb.MsgId_CHAT_MSG_PUSH), pushBytes)
	}
	payloadBytes, _ := proto.Marshal(chatMessage)
	return &rpcpb.ServerChatSendAnswer{Ok: true, PayloadRaw: payloadBytes}, nil
}

/*
功能: HandleQueryWorldChatHistory 查询本服世界频道最近聊天历史记录
*/
func (chatManager *ChatManager) HandleQueryWorldChatHistory(
	serverChatActor *chatactor.ServerChatActor,
	_ *rpcpb.ServerChatHistoryAsk,
) (*rpcpb.ServerChatHistoryAnswer, error) {
	payloadBytes, _ := proto.Marshal(&clientpb.ChatHistoryResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		Channel:  clientpb.ChatChannel_CHAT_CHANNEL_WORLD,
		Messages: serverChatActor.State.Messages,
	})
	return &rpcpb.ServerChatHistoryAnswer{Ok: true, PayloadRaw: payloadBytes}, nil
}

/*
功能: HandleShutdownWorldChat 优雅停服时关闭本服世界聊天 ServerChatActor
*/
func (chatManager *ChatManager) HandleShutdownWorldChat(serverChatActor *chatactor.ServerChatActor) (*rpcpb.ServerChatShutdownAnswer, error) {
	serverChatActor.Close()
	return &rpcpb.ServerChatShutdownAnswer{Ok: true}, nil
}
