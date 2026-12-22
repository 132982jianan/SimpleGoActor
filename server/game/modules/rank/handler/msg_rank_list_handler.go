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
func (msgRankListHandler *MsgRankListHandler) Handle(playerActor *playeractor.PlayerActor, rankListReq *clientpb.RankListReq) {
	playerModel := playerActor.State.Player
	rankListResp := msgRankListHandler.rankService.QueryRank(rankListReq.GetRankType(), rankListReq.GetTopN(), playerModel.Doc.PlayerID, playerModel.Doc.AllianceID, playerModel.Doc.HomeSectorID)
	msgRankListHandler.playerService.SendToActor(playerActor, clientpb.MsgId_RANK_LIST_RESP, rankListResp)
}
