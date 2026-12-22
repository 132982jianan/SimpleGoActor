package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/chat"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
)

/*
聊天历史查询处理器
*/
type MsgChatHistoryHandler struct {
	chatService   *chat.ChatService     `inject:""` //查询本服世界、联盟或跨服战区聊天历史
	playerService *player.PlayerService `inject:""` //向客户端回发聊天历史响应
}

/*
功能: Handle 拉取指定频道聊天历史记录
*/
func (msgChatHistoryHandler *MsgChatHistoryHandler) Handle(playerActor *playeractor.PlayerActor, chatHistoryReq *clientpb.ChatHistoryReq) {
	playerModel := playerActor.State.Player
	chatHistoryResp := msgChatHistoryHandler.chatService.History(chatHistoryReq.GetChannel(), playerModel.Doc.AllianceID)
	msgChatHistoryHandler.playerService.SendToActor(playerActor, clientpb.MsgId_CHAT_HISTORY_RESP, chatHistoryResp)
}
