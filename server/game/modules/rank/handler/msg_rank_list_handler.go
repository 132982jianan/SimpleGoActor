package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	"simplegoactor/server/game/modules/player"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/rank"
)

/*
本服与跨服排行榜查询处理器
*/
type MsgRankListHandler struct {
	rankService   *rank.RankService     `inject:""` //查询本服跳表三榜或代理查询 KvK 跨服三榜
	playerService *player.PlayerService `inject:""` //向玩家回发排行榜查询结果
}

/*
功能: Handle 查询本服内存跳表榜或 KvK 跨服三榜 Top-N 与自身名次
*/
func (msgRankListHandler *MsgRankListHandler) Handle(playerActor *playeractor.PlayerActor, request *clientpb.RankListReq) {
	player := playerActor.State.Player
	resp := msgRankListHandler.rankService.QueryRank(request.GetRankType(), request.GetTopN(), player.Doc.PlayerID, player.Doc.AllianceID, player.Doc.HomeSectorID)
	msgRankListHandler.playerService.SendToActor(playerActor, clientpb.MsgId_RANK_LIST_RESP, resp)
}
