package handler

import (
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
func (msgChatSendHandler *MsgChatSendHandler) Handle(playerActor *playeractor.PlayerActor, request *clientpb.ChatSendReq) {
	player := playerActor.State.Player
	resp := msgChatSendHandler.chatService.Send(
		request.GetChannel(),
		player.Doc.PlayerID,
		player.Doc.Nickname,
		player.Doc.HomeSectorID,
		player.Doc.AllianceID,
		player.Doc.AllianceTag,
		request.GetContent(),
	)
	msgChatSendHandler.playerService.SendToActor(playerActor, clientpb.MsgId_CHAT_SEND_RESP, resp)
}
