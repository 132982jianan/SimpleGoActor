package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
大地图雷达搜索处理器
*/
type MsgSlgMapSearchHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 按类型与等级就近搜索大地图野怪、矿点、Boss 或遗迹
*/
func (msgSlgMapSearchHandler *MsgSlgMapSearchHandler) Handle(playerActor *playeractor.PlayerActor, slgMapSearchReq *clientpb.SlgMapSearchReq) {
	msgSlgMapSearchHandler.slgWorldService.HandleMapSearch(playerActor, slgMapSearchReq)
}
