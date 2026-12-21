package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
联盟集结列表处理器
*/
type MsgSlgRallyListHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 查询本联盟当前所有活跃集结信息
*/
func (msgSlgRallyListHandler *MsgSlgRallyListHandler) Handle(playerActor *playeractor.PlayerActor, _ *clientpb.SlgRallyListReq) {
	msgSlgRallyListHandler.slgWorldService.HandleRallyList(playerActor)
}
