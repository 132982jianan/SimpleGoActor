package manager

import "simplegoactor/server/common/db/world"

/*
集结到期发车合成的大军载荷
*/
type RallyLaunchPayload struct {
	RallyID        int64                       //联盟集结房间唯一 ID
	AllianceID     int64                       //联盟唯一 ID
	AllianceTag    string                      //联盟简称标签（如 KNT）
	HomeSectorID   int32                       //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	LeaderPlayerID int64                       //集结发起队长玩家 ID
	LeaderName     string                      //集结队长角色昵称
	LeaderTroopID  int64                       //队长预分配的集结大军部队 ID（用于释放队长统帅槽位）
	StartX         int32                       //集结出发点 X 坐标
	StartY         int32                       //集结出发点 Y 坐标
	TargetObjID    int64                       //目标静态地图实体 ID
	TargetTroopID  int64                       //目标敌方行军部队 ID
	TargetX        int32                       //目标大地图 X 瓦片坐标
	TargetY        int32                       //目标大地图 Y 瓦片坐标
	HeroIDs        []int32                     //集结携带的统帅 ID 列表（首位为主将）
	MergedUnits    map[int32]int32             //集结到期发车合并后的大军各兵种总数映射
	Contributors   []world.SlgRallyContributor //已抵达参战成员出兵清单（战毕按占比分兵各回各家）
	AttrSnapshot   world.SlgBattleAttrSnapshot //出征时刻固化的部队战斗属性快照
}
