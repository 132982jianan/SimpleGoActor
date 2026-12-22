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
	chatActorState := chatActor.State
	if chatActorState.AllianceMsgMap == nil {
		chatActorState.AllianceMsgMap = make(map[int64][]*clientpb.ChatMessage)
	}
	historyLimit := int(config.Global().ChatHistoryLimit)
	if historyLimit <= 0 {
		historyLimit = 100
	}
	return chatActorState, historyLimit
}

/*
功能: HandleBroadcastCrossChat 校验聊天内容、写入对应频道历史缓存并向全集群游戏服广播推送
*/
func (chatManager *ChatManager) HandleBroadcastCrossChat(
	chatActor *chatactor.ChatActor,
	chatActorSendAsk *rpcpb.ChatActorSendAsk,
) (*rpcpb.ChatActorSendAnswer, error) {
	// 1. 初始化频道缓存并校验聊天正文长度合法性
	chatActorState, historyLimit := chatManager.ensureState(chatActor)
	content := strings.TrimSpace(chatActorSendAsk.GetContent())
	maxContentLength := int(config.Global().ChatMaxContentLen)
	if maxContentLength <= 0 {
		maxContentLength = 200
	}
	if content == "" || utf8.RuneCountInString(content) > maxContentLength {
		return &rpcpb.ChatActorSendAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_CHAT_CONTENT_INVALID)}, nil
	}

	// 2. 生成唯一消息编号并封装客户端 ChatMessage 与推送字节流
	chatActorState.Seq++
	nowMillis := clock.NowMillis()
	chatMessage := &clientpb.ChatMessage{
		MsgId:        fmt.Sprintf("cc-%d-%d", nowMillis, chatActorState.Seq),
		Channel:      clientpb.ChatChannel(chatActorSendAsk.GetChannel()),
		SenderId:     chatActorSendAsk.GetSenderId(),
		SenderName:   chatActorSendAsk.GetSenderName(),
		SenderSector: chatActorSendAsk.GetSenderSector(),
		AllianceTag:  chatActorSendAsk.GetAllianceTag(),
		Content:      content,
		SentAtMs:     nowMillis,
	}
	chatMsgPushBytes, _ := proto.Marshal(&clientpb.ChatMsgPush{Message: chatMessage})

	// 3. 按联盟频道或跨服公共频道更新历史队列，并向全部在线 game 节点广播推送
	if chatActorSendAsk.GetChannel() == int32(clientpb.ChatChannel_CHAT_CHANNEL_ALLIANCE) {
		if chatActorSendAsk.GetAllianceId() <= 0 {
			return &rpcpb.ChatActorSendAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_CHAT_CHANNEL_FORBIDDEN)}, nil
		}
		history := append(chatActorState.AllianceMsgMap[chatActorSendAsk.GetAllianceId()], chatMessage)
		if len(history) > historyLimit {
			history = history[len(history)-historyLimit:]
		}
		chatActorState.AllianceMsgMap[chatActorSendAsk.GetAllianceId()] = history
		rpc.BroadcastGames(rpcpb.GameRpcServiceClient.PushClientMsg, &rpcpb.GamePushClientMsgAsk{
			PlayerIds: chatActorSendAsk.GetTargetMemberIds(),
			MsgId:     int32(clientpb.MsgId_CHAT_MSG_PUSH),
			Body:      chatMsgPushBytes,
		})
	} else {
		chatActorState.CrossMessages = append(chatActorState.CrossMessages, chatMessage)
		if len(chatActorState.CrossMessages) > historyLimit {
			chatActorState.CrossMessages = chatActorState.CrossMessages[len(chatActorState.CrossMessages)-historyLimit:]
		}
		rpc.BroadcastGames(rpcpb.GameRpcServiceClient.PushClientMsg, &rpcpb.GamePushClientMsgAsk{
			Broadcast: true,
			MsgId:     int32(clientpb.MsgId_CHAT_MSG_PUSH),
			Body:      chatMsgPushBytes,
		})
	}

	chatMessageBytes, _ := proto.Marshal(chatMessage)
	return &rpcpb.ChatActorSendAnswer{Ok: true, PayloadRaw: chatMessageBytes}, nil
}

/*
功能: HandleQueryCrossChatHistory 查询指定频道最近聊天历史记录并序列化为客户端响应
*/
func (chatManager *ChatManager) HandleQueryCrossChatHistory(
	chatActor *chatactor.ChatActor,
	chatActorHistoryAsk *rpcpb.ChatActorHistoryAsk,
) (*rpcpb.ChatActorHistoryAnswer, error) {
	// 1. 定位对应频道历史消息切片
	chatActorState, _ := chatManager.ensureState(chatActor)
	var historyList []*clientpb.ChatMessage
	if chatActorHistoryAsk.GetChannel() == int32(clientpb.ChatChannel_CHAT_CHANNEL_ALLIANCE) {
		historyList = chatActorState.AllianceMsgMap[chatActorHistoryAsk.GetAllianceId()]
	} else {
		historyList = chatActorState.CrossMessages
	}

	// 2. 序列化历史记录响应并返回
	chatHistoryRespBytes, _ := proto.Marshal(&clientpb.ChatHistoryResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		Channel:  clientpb.ChatChannel(chatActorHistoryAsk.GetChannel()),
		Messages: historyList,
	})
	return &rpcpb.ChatActorHistoryAnswer{Ok: true, PayloadRaw: chatHistoryRespBytes}, nil
}

/*
功能: HandleShutdownCrossChat 优雅停服关闭 ChatActor
*/
func (chatManager *ChatManager) HandleShutdownCrossChat(chatActor *chatactor.ChatActor) (*rpcpb.CenterCrossChatShutdownAnswer, error) {
	chatActor.Close()
	return &rpcpb.CenterCrossChatShutdownAnswer{Ok: true}, nil
}
