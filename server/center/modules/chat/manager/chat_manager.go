package manager

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"google.golang.org/protobuf/proto"

	chatactor "simplegoactor/server/center/modules/chat/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
)

/*
Center 节点聊天领域管理器，在 ChatActor 邮箱内处理跨服战区聊天与跨服联盟聊天广播
*/
type ChatManager struct{}

/*
功能: ensureState 初始化联盟聊天缓存映射并返回历史条数上限配置
*/
func (chatManager *ChatManager) ensureState(chatActor *chatactor.ChatActor) (*chatactor.ChatActorState, int) {
	state := chatActor.State
	if state.AllianceMsgMap == nil {
		state.AllianceMsgMap = make(map[int64][]*clientpb.ChatMessage)
	}
	limit := int(config.Global().ChatHistoryLimit)
	if limit <= 0 {
		limit = 100
	}
	return state, limit
}

/*
功能: HandleBroadcastCrossChat 校验聊天内容、写入对应频道历史缓存并向全集群游戏服广播推送
*/
func (chatManager *ChatManager) HandleBroadcastCrossChat(
	chatActor *chatactor.ChatActor,
	ask *rpcpb.ChatActorSendAsk,
) (*rpcpb.ChatActorSendAnswer, error) {
	// 1. 初始化频道缓存并校验聊天正文长度合法性
	state, limit := chatManager.ensureState(chatActor)
	content := strings.TrimSpace(ask.GetContent())
	maxLen := int(config.Global().ChatMaxContentLen)
	if maxLen <= 0 {
		maxLen = 200
	}
	if content == "" || utf8.RuneCountInString(content) > maxLen {
		return &rpcpb.ChatActorSendAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_CHAT_CONTENT_INVALID)}, nil
	}

	// 2. 生成唯一消息编号并封装客户端 ChatMessage 与推送字节流
	state.Seq++
	nowMs := clock.NowMillis()
	chatMsg := &clientpb.ChatMessage{
		MsgId:        fmt.Sprintf("cc-%d-%d", nowMs, state.Seq),
		Channel:      clientpb.ChatChannel(ask.GetChannel()),
		SenderId:     ask.GetSenderId(),
		SenderName:   ask.GetSenderName(),
		SenderSector: ask.GetSenderSector(),
		AllianceTag:  ask.GetAllianceTag(),
		Content:      content,
		SentAtMs:     nowMs,
	}
	pushBytes, _ := proto.Marshal(&clientpb.ChatMsgPush{Message: chatMsg})

	// 3. 按联盟频道或跨服公共频道更新历史队列，并向全部在线 game 节点广播推送
	if ask.GetChannel() == int32(clientpb.ChatChannel_CHAT_CHANNEL_ALLIANCE) {
		if ask.GetAllianceId() <= 0 {
			return &rpcpb.ChatActorSendAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_CHAT_CHANNEL_FORBIDDEN)}, nil
		}
		history := append(state.AllianceMsgMap[ask.GetAllianceId()], chatMsg)
		if len(history) > limit {
			history = history[len(history)-limit:]
		}
		state.AllianceMsgMap[ask.GetAllianceId()] = history
		rpc.BroadcastGames(rpcpb.GameRpcServiceClient.PushClientMsg, &rpcpb.GamePushClientMsgAsk{
			PlayerIds: ask.GetTargetMemberIds(),
			MsgId:     int32(clientpb.MsgId_CHAT_MSG_PUSH),
			Body:      pushBytes,
		})
	} else {
		state.CrossMessages = append(state.CrossMessages, chatMsg)
		if len(state.CrossMessages) > limit {
			state.CrossMessages = state.CrossMessages[len(state.CrossMessages)-limit:]
		}
		rpc.BroadcastGames(rpcpb.GameRpcServiceClient.PushClientMsg, &rpcpb.GamePushClientMsgAsk{
			Broadcast: true,
			MsgId:     int32(clientpb.MsgId_CHAT_MSG_PUSH),
			Body:      pushBytes,
		})
	}

	msgBytes, _ := proto.Marshal(chatMsg)
	return &rpcpb.ChatActorSendAnswer{Ok: true, PayloadRaw: msgBytes}, nil
}

/*
功能: HandleQueryCrossChatHistory 查询指定频道最近聊天历史记录并序列化为客户端响应
*/
func (chatManager *ChatManager) HandleQueryCrossChatHistory(
	chatActor *chatactor.ChatActor,
	ask *rpcpb.ChatActorHistoryAsk,
) (*rpcpb.ChatActorHistoryAnswer, error) {
	// 1. 定位对应频道历史消息切片
	state, _ := chatManager.ensureState(chatActor)
	var historyList []*clientpb.ChatMessage
	if ask.GetChannel() == int32(clientpb.ChatChannel_CHAT_CHANNEL_ALLIANCE) {
		historyList = state.AllianceMsgMap[ask.GetAllianceId()]
	} else {
		historyList = state.CrossMessages
	}

	// 2. 序列化历史记录响应并返回
	respBytes, _ := proto.Marshal(&clientpb.ChatHistoryResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		Channel:  clientpb.ChatChannel(ask.GetChannel()),
		Messages: historyList,
	})
	return &rpcpb.ChatActorHistoryAnswer{Ok: true, PayloadRaw: respBytes}, nil
}

/*
功能: HandleShutdownCrossChat 优雅停服关闭 ChatActor
*/
func (chatManager *ChatManager) HandleShutdownCrossChat(chatActor *chatactor.ChatActor) (*rpcpb.CenterCrossChatShutdownAnswer, error) {
	chatActor.Close()
	return &rpcpb.CenterCrossChatShutdownAnswer{Ok: true}, nil
}
