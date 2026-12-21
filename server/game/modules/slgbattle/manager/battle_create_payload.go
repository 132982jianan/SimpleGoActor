package manager

import battlemodel "simplegoactor/server/game/modules/slgbattle/model"

/*
创建新战局载荷
*/
type BattleCreatePayload struct {
	BattleID     int64                            `json:"battleId"`     //新建战局唯一 ID
	ServerID     int32                            `json:"serverId"`     //战局所属游戏服 ID
	OriginRX     int32                            `json:"originRx"`     //战局归属 Region X 坐标
	OriginRY     int32                            `json:"originRy"`     //战局归属 Region Y 坐标
	BattleKind   string                           `json:"battleKind"`   //战局类型（pve/pvp_field/city_siege/building_siege）
	TargetObjID  int64                            `json:"targetObjId"`  //目标地图静态对象 ID
	CenterX      int32                            `json:"centerX"`      //战场中心 X 瓦片坐标
	CenterY      int32                            `json:"centerY"`      //战场中心 Y 瓦片坐标
	Participants []*battlemodel.BattleParticipant `json:"participants"` //初始参战单位列表
}
