package handler

import (
	"simplegoactor/server/common/access"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/chat"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
聊天消息发送处理器
*/
type MsgChatSendHandler struct {
	chatService   *chat.ChatService     `inject:""` //发送并广播本服、联盟或跨服聊天消息
	playerService *player.PlayerService `inject:""` //向客户端回发聊天发送结果
}

/*
功能: Handle 发送并路由本服、联盟跨服或战区跨服聊天消息
*/
func (msgChatSendHandler *MsgChatSendHandler) Handle(playerActor *playeractor.PlayerActor, chatSendReq *clientpb.ChatSendReq) {
	playerModel := playerActor.State.Player
	if muteDoc, err := access.CheckChatMuted(playerModel.Doc.Account, playerModel.Doc.PlayerID, clock.NowMillis()); err == nil && muteDoc != nil {
		msgChatSendHandler.playerService.SendToActor(playerActor, clientpb.MsgId_CHAT_SEND_RESP, &clientpb.ChatSendResp{
			Code: clientpb.ErrorCode_CHAT_CHANNEL_FORBIDDEN,
		})
		return
	}
	chatSendResp := msgChatSendHandler.chatService.Send(
		chatSendReq.GetChannel(),
		playerModel.Doc.PlayerID,
		playerModel.Doc.Nickname,
		playerModel.Doc.HomeSectorID,
		playerModel.Doc.AllianceID,
		playerModel.Doc.AllianceTag,
		chatSendReq.GetContent(),
	)
	msgChatSendHandler.playerService.SendToActor(playerActor, clientpb.MsgId_CHAT_SEND_RESP, chatSendResp)
}
