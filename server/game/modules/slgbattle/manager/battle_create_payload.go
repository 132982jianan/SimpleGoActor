package manager

import battlemodel "simplegoactor/server/game/modules/slgbattle/model"

/*
创建新战局载荷
*/
type BattleCreatePayload struct {
	BattleID     int64                            //新建战局唯一 ID
	ServerID     int32                            //战局所属游戏服 ID
	BattleKind   string                           //战局类型（pve/pvp_field/city_siege/building_siege）
	TargetObjID  int64                            //目标地图静态对象 ID
	CenterX      int32                            //战场中心 X 瓦片坐标
	CenterY      int32                            //战场中心 Y 瓦片坐标
	Participants []*battlemodel.BattleParticipant //初始参战单位列表
}
