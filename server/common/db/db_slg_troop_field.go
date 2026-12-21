package db

import worldsub "simplegoactor/server/common/db/subdoc/world"

/*
DbSlgTroop 强类型查询与更新字段集合
*/
type DbSlgTroopFields struct {
	TroopID               Field[DbSlgTroop, int64]                          //大地图行军部队唯一 ID（主键 _id）
	OwnerPlayerID         Field[DbSlgTroop, int64]                          //归属玩家唯一 ID
	OwnerName             Field[DbSlgTroop, string]                         //归属玩家昵称
	AllianceID            Field[DbSlgTroop, int64]                          //联盟唯一 ID
	AllianceTag           Field[DbSlgTroop, string]                         //联盟简称标签
	HomeSectorID          Field[DbSlgTroop, int32]                          //玩家归属常驻区服 ID
	HomeCityX             Field[DbSlgTroop, int32]                          //所属主城大地图 X 坐标
	HomeCityY             Field[DbSlgTroop, int32]                          //所属主城大地图 Y 坐标
	RegionX               Field[DbSlgTroop, int32]                          //所在 Region 网格 X 坐标
	RegionY               Field[DbSlgTroop, int32]                          //所在 Region 网格 Y 坐标
	MarchType             Field[DbSlgTroop, int32]                          //行军任务类型编号
	State                 Field[DbSlgTroop, int32]                          //部队当前状态
	PrimaryUnitClass      Field[DbSlgTroop, int32]                          //部队主导兵种类别
	HeroIDs               Field[DbSlgTroop, []int32]                        //携带统帅 ID 列表
	Units                 Field[DbSlgTroop, map[int32]int32]                //当前兵力数量映射
	InitialUnits          Field[DbSlgTroop, map[int32]int32]                //初始兵力数量映射
	WoundedUnits          Field[DbSlgTroop, map[int32]int32]                //重伤兵力映射
	CurX100               Field[DbSlgTroop, int32]                          //实时百分制 X 坐标
	CurY100               Field[DbSlgTroop, int32]                          //实时百分制 Y 坐标
	TargetX               Field[DbSlgTroop, int32]                          //目标大地图 X 坐标
	TargetY               Field[DbSlgTroop, int32]                          //目标大地图 Y 坐标
	TargetObjID           Field[DbSlgTroop, int64]                          //目标静态地图实体 ID
	TargetTroopID         Field[DbSlgTroop, int64]                          //目标敌方行军部队 ID
	RallyID               Field[DbSlgTroop, int64]                          //联盟集结房间唯一 ID
	AttackRangeX100       Field[DbSlgTroop, int32]                          //攻击射程（百分制瓦片单位）
	MoveSpeedTilesPerSec  Field[DbSlgTroop, float64]                        //行军移动速度（瓦片/秒）
	Waypoints             Field[DbSlgTroop, []worldsub.SlgTilePos]          //行军折线路径点列表
	WaypointIdx           Field[DbSlgTroop, int32]                          //当前路径点数组下标
	DepartTimeMs          Field[DbSlgTroop, int64]                          //出发时间戳（毫秒）
	ArriveTimeMs          Field[DbSlgTroop, int64]                          //预计抵达时间戳（毫秒）
	LastTickMs            Field[DbSlgTroop, int64]                          //上次心跳结算时间戳（毫秒）
	CarriedResourceItemID Field[DbSlgTroop, int32]                          //携带采集资源道具 ID
	CarriedAmount         Field[DbSlgTroop, int64]                          //当前携带采集资源数量
	LoadCap               Field[DbSlgTroop, int64]                          //部队资源负重上限
	GatherRatePerMin      Field[DbSlgTroop, int32]                          //每分钟实际采集速度
	TradeResMap           Field[DbSlgTroop, map[int32]int64]                //商队援助资源映射
	RewardItems           Field[DbSlgTroop, map[int32]int64]                //战利品奖励道具映射
	HeroExpGain           Field[DbSlgTroop, int32]                          //统帅获得英雄经验
	KillsGain             Field[DbSlgTroop, int64]                          //单场战斗获得击杀战功增量
	AttrSnapshot          Field[DbSlgTroop, worldsub.SlgBattleAttrSnapshot] //部队战斗属性快照
	UpdatedAt             Field[DbSlgTroop, int64]                          //记录最近更新时间戳（毫秒）
}

// DbSlgTroopField DbSlgTroop 强类型字段单例
var DbSlgTroopField = DbSlgTroopFields{
	TroopID:               Field[DbSlgTroop, int64]{Name: "_id"},
	OwnerPlayerID:         Field[DbSlgTroop, int64]{Name: "OwnerPlayerID"},
	OwnerName:             Field[DbSlgTroop, string]{Name: "OwnerName"},
	AllianceID:            Field[DbSlgTroop, int64]{Name: "AllianceID"},
	AllianceTag:           Field[DbSlgTroop, string]{Name: "AllianceTag"},
	HomeSectorID:          Field[DbSlgTroop, int32]{Name: "HomeSectorID"},
	HomeCityX:             Field[DbSlgTroop, int32]{Name: "HomeCityX"},
	HomeCityY:             Field[DbSlgTroop, int32]{Name: "HomeCityY"},
	RegionX:               Field[DbSlgTroop, int32]{Name: "RegionX"},
	RegionY:               Field[DbSlgTroop, int32]{Name: "RegionY"},
	MarchType:             Field[DbSlgTroop, int32]{Name: "MarchType"},
	State:                 Field[DbSlgTroop, int32]{Name: "State"},
	PrimaryUnitClass:      Field[DbSlgTroop, int32]{Name: "PrimaryUnitClass"},
	HeroIDs:               Field[DbSlgTroop, []int32]{Name: "HeroIDs"},
	Units:                 Field[DbSlgTroop, map[int32]int32]{Name: "Units"},
	InitialUnits:          Field[DbSlgTroop, map[int32]int32]{Name: "InitialUnits"},
	WoundedUnits:          Field[DbSlgTroop, map[int32]int32]{Name: "WoundedUnits"},
	CurX100:               Field[DbSlgTroop, int32]{Name: "CurX100"},
	CurY100:               Field[DbSlgTroop, int32]{Name: "CurY100"},
	TargetX:               Field[DbSlgTroop, int32]{Name: "TargetX"},
	TargetY:               Field[DbSlgTroop, int32]{Name: "TargetY"},
	TargetObjID:           Field[DbSlgTroop, int64]{Name: "TargetObjID"},
	TargetTroopID:         Field[DbSlgTroop, int64]{Name: "TargetTroopID"},
	RallyID:               Field[DbSlgTroop, int64]{Name: "RallyID"},
	AttackRangeX100:       Field[DbSlgTroop, int32]{Name: "AttackRangeX100"},
	MoveSpeedTilesPerSec:  Field[DbSlgTroop, float64]{Name: "MoveSpeedTilesPerSec"},
	Waypoints:             Field[DbSlgTroop, []worldsub.SlgTilePos]{Name: "Waypoints"},
	WaypointIdx:           Field[DbSlgTroop, int32]{Name: "WaypointIdx"},
	DepartTimeMs:          Field[DbSlgTroop, int64]{Name: "DepartTimeMs"},
	ArriveTimeMs:          Field[DbSlgTroop, int64]{Name: "ArriveTimeMs"},
	LastTickMs:            Field[DbSlgTroop, int64]{Name: "LastTickMs"},
	CarriedResourceItemID: Field[DbSlgTroop, int32]{Name: "CarriedResourceItemID"},
	CarriedAmount:         Field[DbSlgTroop, int64]{Name: "CarriedAmount"},
	LoadCap:               Field[DbSlgTroop, int64]{Name: "LoadCap"},
	GatherRatePerMin:      Field[DbSlgTroop, int32]{Name: "GatherRatePerMin"},
	TradeResMap:           Field[DbSlgTroop, map[int32]int64]{Name: "TradeResMap"},
	RewardItems:           Field[DbSlgTroop, map[int32]int64]{Name: "RewardItems"},
	HeroExpGain:           Field[DbSlgTroop, int32]{Name: "HeroExpGain"},
	KillsGain:             Field[DbSlgTroop, int64]{Name: "KillsGain"},
	AttrSnapshot:          Field[DbSlgTroop, worldsub.SlgBattleAttrSnapshot]{Name: "AttrSnapshot"},
	UpdatedAt:             Field[DbSlgTroop, int64]{Name: "UpdatedAt"},
}
