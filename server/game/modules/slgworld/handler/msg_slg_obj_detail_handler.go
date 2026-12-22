package handler

import (
	"simplegoactor/server/common/proto/clientpb"
	playeractor "simplegoactor/server/game/modules/player/actor"
	"simplegoactor/server/game/modules/slgworld"
)

/*
大地图实体详情处理器
*/
type MsgSlgObjDetailHandler struct {
	slgWorldService *slgworld.SlgWorldService `inject:""` //处理大地图视口、行军、侦查、迁城、集结、王座与兽潮业务
}

/*
功能: Handle 按实体ID查询矿点储量、守军、采集进度或城墙状态
*/
func (msgSlgObjDetailHandler *MsgSlgObjDetailHandler) Handle(playerActor *playeractor.PlayerActor, slgObjDetailReq *clientpb.SlgObjDetailReq) {
	msgSlgObjDetailHandler.slgWorldService.HandleObjDetail(playerActor, slgObjDetailReq)
}
