package manager

import worldsub "simplegoactor/server/common/db/subdoc/world"

/*
集结到期发车合成的大军载荷
*/
type RallyLaunchPayload struct {
	RallyID        int64                          `json:"rallyId"`        //联盟集结房间唯一 ID
	AllianceID     int64                          `json:"allianceId"`     //联盟唯一 ID
	AllianceTag    string                         `json:"allianceTag"`    //联盟简称标签（如 KNT）
	HomeSectorID   int32                          `json:"homeSectorId"`   //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	LeaderPlayerID int64                          `json:"leaderPlayerId"` //集结发起队长玩家 ID
	LeaderName     string                         `json:"leaderName"`     //集结队长角色昵称
	StartX         int32                          `json:"startX"`         //集结出发点 X 坐标
	StartY         int32                          `json:"startY"`         //集结出发点 Y 坐标
	TargetObjID    int64                          `json:"targetObjId"`    //目标静态地图实体 ID
	TargetTroopID  int64                          `json:"targetTroopId"`  //目标敌方行军部队 ID
	TargetX        int32                          `json:"targetX"`        //目标大地图 X 瓦片坐标
	TargetY        int32                          `json:"targetY"`        //目标大地图 Y 瓦片坐标
	HeroIDs        []int32                        `json:"heroIds"`        //集结携带的统帅 ID 列表（首位为主将）
	MergedUnits    map[int32]int32                `json:"mergedUnits"`    //集结到期发车合并后的大军各兵种总数映射
	AttrSnapshot   worldsub.SlgBattleAttrSnapshot `json:"attrSnapshot"`   //出征时刻固化的部队战斗属性快照
}
