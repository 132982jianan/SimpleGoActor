package manager

import (
	"encoding/json"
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

const (
	LocalChatOpSend    int32 = 1 //发送本服世界频道聊天消息并全服广播
	LocalChatOpHistory int32 = 2 //查询本服世界频道最近聊天历史记录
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
功能: HandleServerChatOp 在 ServerChatActor 邮箱内处理本服世界聊天发言与历史拉取
*/
func (chatManager *ChatManager) HandleServerChatOp(
	chatActor *chatactor.ServerChatActor,
	ask *rpcpb.ServerChatOpAsk,
) (*rpcpb.ServerChatOpAnswer, error) {
	state := chatActor.State
	limit := int(config.Global().ChatHistoryLimit)
	if limit <= 0 {
		limit = 100
	}

	switch ask.GetOpType() {
	case LocalChatOpSend:
		var req struct {
			SenderID     int64  `json:"senderId"`
			SenderName   string `json:"senderName"`
			SenderSector int32  `json:"senderSector"`
			AllianceTag  string `json:"allianceTag"`
			Content      string `json:"content"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		content := strings.TrimSpace(req.Content)
		maxLen := int(config.Global().ChatMaxContentLen)
		if maxLen <= 0 {
			maxLen = 200
		}
		if content == "" || utf8.RuneCountInString(content) > maxLen {
			return &rpcpb.ServerChatOpAnswer{Ok: false}, nil
		}

		state.Seq++
		nowMs := clock.NowMillis()
		msg := &clientpb.ChatMessage{
			MsgId:        fmt.Sprintf("wc-%d-%d", nowMs, state.Seq),
			Channel:      clientpb.ChatChannel_CHAT_CHANNEL_WORLD,
			SenderId:     req.SenderID,
			SenderName:   req.SenderName,
			SenderSector: req.SenderSector,
			AllianceTag:  req.AllianceTag,
			Content:      content,
			SentAtMs:     nowMs,
		}
		state.Messages = append(state.Messages, msg)
		if len(state.Messages) > limit {
			state.Messages = state.Messages[len(state.Messages)-limit:]
		}
		if chatManager.onlineBroadcaster != nil {
			pushBytes, _ := proto.Marshal(&clientpb.ChatMsgPush{Message: msg})
			chatManager.onlineBroadcaster.BroadcastRawToOnlinePlayers(int32(clientpb.MsgId_CHAT_MSG_PUSH), pushBytes)
		}
		raw, _ := proto.Marshal(msg)
		return &rpcpb.ServerChatOpAnswer{Ok: true, Payload: raw}, nil

	case LocalChatOpHistory:
		raw, _ := proto.Marshal(&clientpb.ChatHistoryResp{
			Code:     clientpb.ErrorCode_ERROR_CODE_OK,
			Channel:  clientpb.ChatChannel_CHAT_CHANNEL_WORLD,
			Messages: state.Messages,
		})
		return &rpcpb.ServerChatOpAnswer{Ok: true, Payload: raw}, nil
	}

	return &rpcpb.ServerChatOpAnswer{Ok: false}, nil
}

/*
功能: HandleServerChatShutdown 优雅停服时关闭本服世界聊天 ServerChatActor
*/
func (chatManager *ChatManager) HandleServerChatShutdown(chatActor *chatactor.ServerChatActor) (*rpcpb.ServerChatShutdownAnswer, error) {
	chatActor.Close()
	return &rpcpb.ServerChatShutdownAnswer{Ok: true}, nil
}
