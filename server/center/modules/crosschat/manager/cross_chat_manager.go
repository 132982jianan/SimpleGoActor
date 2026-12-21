package manager

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"google.golang.org/protobuf/proto"

	chatactor "simplegoactor/server/center/modules/crosschat/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
)

const (
	CrossChatOpSend    int32 = 1
	CrossChatOpHistory int32 = 2
)

/*
在 CrossChatActor 邮箱内处理跨服战区聊天与跨服联盟聊天广播
*/
type CrossChatManager struct{}

/*
功能: HandleCrossChatOp 处理跨服聊天发送（广播到全部在线 game 节点）与历史记录拉取
*/
func (crossChatManager *CrossChatManager) HandleCrossChatOp(
	chatActor *chatactor.CrossChatActor,
	ask *rpcpb.CenterCrossChatOpAsk,
) (*rpcpb.CenterCrossChatOpAnswer, error) {
	state := chatActor.State
	if state.AllianceMsgMap == nil {
		state.AllianceMsgMap = make(map[int64][]*clientpb.ChatMessage)
	}
	limit := int(config.Global().ChatHistoryLimit)
	if limit <= 0 {
		limit = 100
	}

	switch ask.GetOpType() {
	case CrossChatOpSend:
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
		_ = json.Unmarshal(ask.GetPayload(), &req)
		content := strings.TrimSpace(req.Content)
		maxLen := int(config.Global().ChatMaxContentLen)
		if maxLen <= 0 {
			maxLen = 200
		}
		if content == "" || utf8.RuneCountInString(content) > maxLen {
			return &rpcpb.CenterCrossChatOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_CHAT_CONTENT_INVALID)}, nil
		}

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
		if req.Channel == int32(clientpb.ChatChannel_CHAT_CHANNEL_ALLIANCE) {
			if req.AllianceID <= 0 {
				return &rpcpb.CenterCrossChatOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_CHAT_CHANNEL_FORBIDDEN)}, nil
			}
			hist := append(state.AllianceMsgMap[req.AllianceID], msg)
			if len(hist) > limit {
				hist = hist[len(hist)-limit:]
			}
			state.AllianceMsgMap[req.AllianceID] = hist
			// 广播给全集群 game 节点（由各 game 节点仅推给本节点在线的联盟成员，确保本服与 game1001 互通）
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

	case CrossChatOpHistory:
		var req struct {
			Channel    int32 `json:"channel"`
			AllianceID int64 `json:"allianceId"`
		}
		_ = json.Unmarshal(ask.GetPayload(), &req)
		var list []*clientpb.ChatMessage
		if req.Channel == int32(clientpb.ChatChannel_CHAT_CHANNEL_ALLIANCE) {
			list = state.AllianceMsgMap[req.AllianceID]
		} else {
			list = state.CrossMessages
		}
		respBytes, _ := proto.Marshal(&clientpb.ChatHistoryResp{
			Code:     clientpb.ErrorCode_ERROR_CODE_OK,
			Channel:  clientpb.ChatChannel(req.Channel),
			Messages: list,
		})
		return &rpcpb.CenterCrossChatOpAnswer{Ok: true, Payload: respBytes}, nil
	}

	return &rpcpb.CenterCrossChatOpAnswer{Ok: false, ErrorCode: int32(clientpb.ErrorCode_ERROR_CODE_INVALID_PARAM)}, nil
}

/*
功能: HandleCrossChatShutdown 停服关闭 CrossChatActor
*/
func (crossChatManager *CrossChatManager) HandleCrossChatShutdown(chatActor *chatactor.CrossChatActor) (*rpcpb.CenterCrossChatShutdownAnswer, error) {
	chatActor.Close()
	return &rpcpb.CenterCrossChatShutdownAnswer{Ok: true}, nil
}
