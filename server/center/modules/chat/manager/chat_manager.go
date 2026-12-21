package manager

import (
	"encoding/json"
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

const (
	ChatOpSend    int32 = 1 //发送跨服战区或跨服联盟聊天消息并广播全服
	ChatOpHistory int32 = 2 //查询指定跨服或联盟频道的历史聊天记录
)

/*
Center 节点聊天领域管理器，在 ChatActor 邮箱内处理跨服战区聊天与跨服联盟聊天广播
*/
type ChatManager struct{}

/*
功能: HandleChatOp 处理跨服聊天发送（广播到全部在线 game 节点）与历史记录拉取
*/
func (chatManager *ChatManager) HandleChatOp(
	chatActor *chatactor.ChatActor,
	ask *rpcpb.CenterCrossChatOpAsk,
) (*rpcpb.CenterCrossChatOpAnswer, error) {
	// 1. 初始化联盟聊天缓存映射并读取历史条数上限配置
	state := chatActor.State
	if state.AllianceMsgMap == nil {
		state.AllianceMsgMap = make(map[int64][]*clientpb.ChatMessage)
	}
	limit := int(config.Global().ChatHistoryLimit)
	if limit <= 0 {
		limit = 100
	}

	// 2. 按操作类型分发聊天发送与历史拉取请求
	switch ask.GetOpType() {
	case ChatOpSend:
		return chatManager.handleSendOp(state, ask.GetPayload(), limit)
	case ChatOpHistory:
		return chatManager.handleHistoryOp(state, ask.GetPayload())
	}
	return &rpcpb.CenterCrossChatOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM)}, nil
}

/*
功能: handleSendOp 校验聊天内容、写入对应频道历史缓存并向全集群游戏服广播推送
*/
func (chatManager *ChatManager) handleSendOp(
	state *chatactor.ChatActorState,
	payload []byte,
	limit int,
) (*rpcpb.CenterCrossChatOpAnswer, error) {
	// 1. 解析聊天请求参数并校验正文长度合法性
	var req struct {
		Channel         int32   `json:"channel"`
		AllianceID      int64   `json:"allianceId"`
		SenderID        int64   `json:"senderId"`
		SenderName      string  `json:"senderName"`
		SenderSector    int32   `json:"senderSector"`
		AllianceTag     string  `json:"allianceTag"`
		Content         string  `json:"content"`
		TargetMemberIDs []int64 `json:"targetMemberIds"`
	}
	_ = json.Unmarshal(payload, &req)
	content := strings.TrimSpace(req.Content)
	maxLen := int(config.Global().ChatMaxContentLen)
	if maxLen <= 0 {
		maxLen = 200
	}
	if content == "" || utf8.RuneCountInString(content) > maxLen {
		return &rpcpb.CenterCrossChatOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_CHAT_CONTENT_INVALID)}, nil
	}

	// 2. 生成唯一消息编号并封装客户端 ChatMessage 与推送字节流
	state.Seq++
	nowMs := clock.NowMillis()
	msg := &clientpb.ChatMessage{
		MsgId:        fmt.Sprintf("cc-%d-%d", nowMs, state.Seq),
		Channel:      clientpb.ChatChannel(req.Channel),
		SenderId:     req.SenderID,
		SenderName:   req.SenderName,
		SenderSector: req.SenderSector,
		AllianceTag:  req.AllianceTag,
		Content:      content,
		SentAtMs:     nowMs,
	}
	pushBytes, _ := proto.Marshal(&clientpb.ChatMsgPush{Message: msg})

	// 3. 按联盟频道或跨服公共频道更新历史队列，并向全部在线 game 节点广播推送
	if req.Channel == int32(clientpb.ChatChannel_CHAT_CHANNEL_ALLIANCE) {
		if req.AllianceID <= 0 {
			return &rpcpb.CenterCrossChatOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_CHAT_CHANNEL_FORBIDDEN)}, nil
		}
		history := append(state.AllianceMsgMap[req.AllianceID], msg)
		if len(history) > limit {
			history = history[len(history)-limit:]
		}
		state.AllianceMsgMap[req.AllianceID] = history
		rpc.BroadcastGames(rpcpb.GameRpcServiceClient.PushClientMsg, &rpcpb.GamePushClientMsgAsk{
			PlayerIds: req.TargetMemberIDs,
			MsgId:     int32(clientpb.MsgId_CHAT_MSG_PUSH),
			Body:      pushBytes,
		})
	} else {
		state.CrossMessages = append(state.CrossMessages, msg)
		if len(state.CrossMessages) > limit {
			state.CrossMessages = state.CrossMessages[len(state.CrossMessages)-limit:]
		}
		rpc.BroadcastGames(rpcpb.GameRpcServiceClient.PushClientMsg, &rpcpb.GamePushClientMsgAsk{
			Broadcast: true,
			MsgId:     int32(clientpb.MsgId_CHAT_MSG_PUSH),
			Body:      pushBytes,
		})
	}

	msgBytes, _ := proto.Marshal(msg)
	return &rpcpb.CenterCrossChatOpAnswer{Ok: true, Payload: msgBytes}, nil
}

/*
功能: handleHistoryOp 查询指定频道最近聊天历史记录并序列化为客户端响应
*/
func (chatManager *ChatManager) handleHistoryOp(
	state *chatactor.ChatActorState,
	payload []byte,
) (*rpcpb.CenterCrossChatOpAnswer, error) {
	// 1. 解析频道与联盟参数并定位对应历史消息切片
	var req struct {
		Channel    int32 `json:"channel"`
		AllianceID int64 `json:"allianceId"`
	}
	_ = json.Unmarshal(payload, &req)
	var list []*clientpb.ChatMessage
	if req.Channel == int32(clientpb.ChatChannel_CHAT_CHANNEL_ALLIANCE) {
		list = state.AllianceMsgMap[req.AllianceID]
	} else {
		list = state.CrossMessages
	}

	// 2. 序列化历史记录响应并返回
	respBytes, _ := proto.Marshal(&clientpb.ChatHistoryResp{
		Code:     clientpb.ErrorCode_ERROR_CODE_OK,
		Channel:  clientpb.ChatChannel(req.Channel),
		Messages: list,
	})
	return &rpcpb.CenterCrossChatOpAnswer{Ok: true, Payload: respBytes}, nil
}

/*
功能: HandleChatShutdown 优雅停服关闭 ChatActor
*/
func (chatManager *ChatManager) HandleChatShutdown(chatActor *chatactor.ChatActor) (*rpcpb.CenterCrossChatShutdownAnswer, error) {
	chatActor.Close()
	return &rpcpb.CenterCrossChatShutdownAnswer{Ok: true}, nil
}
