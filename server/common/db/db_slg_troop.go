package db

import worldsub "simplegoactor/server/common/db/subdoc/world"

/*
本服大地图活跃部队持久化文档（位于 simplegoactor_s<serverId>.db_slg_troop）
*/
type DbSlgTroop struct {
	TroopID               int64 `bson:"_id"`                     //大地图行军部队唯一 ID
	OwnerPlayerID         int64                                  //归属玩家唯一 ID
	OwnerName             string                                 //归属玩家昵称
	AllianceID            int64                                  //联盟唯一 ID
	AllianceTag           string                                 //联盟简称标签（如 KNT）
	HomeSectorID          int32                                  //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	HomeCityX             int32                                  //所属主城在大地图的 X 瓦片坐标
	HomeCityY             int32                                  //所属主城在大地图的 Y 瓦片坐标
	RegionX               int32                                  //所在 Region 网格 X 坐标
	RegionY               int32                                  //所在 Region 网格 Y 坐标
	MarchType             int32                                  //行军任务类型编号（采集/打野/攻城/集结/增援/侦查等 14 种）
	State                 int32                                  //实体、部队、集结或 Actor 当前状态
	PrimaryUnitClass      int32                                  //部队主导兵种类别（1=步 2=骑 3=弓 4=法）
	HeroIDs               []int32                                //部队或集结携带的统帅 ID 列表（首位为主将）
	Units                 map[int32]int32                        //各兵种配置 ID 到当前兵力数量的映射表
	InitialUnits          map[int32]int32                        //部队出发或开战时的初始各兵种数量映射
	WoundedUnits          map[int32]int32                        //战毕进入医院的各兵种重伤兵力映射表
	CurX100               int32                                  //部队当前实时百分制 X 坐标
	CurY100               int32                                  //部队当前实时百分制 Y 坐标
	TargetX               int32                                  //目标大地图 X 瓦片坐标
	TargetY               int32                                  //目标大地图 Y 瓦片坐标
	TargetObjID           int64                                  //目标静态地图实体 ID
	TargetTroopID         int64                                  //目标敌方行军部队 ID
	RallyID               int64                                  //联盟集结房间唯一 ID
	AttackRangeX100       int32                                  //单位攻击射程（百分制瓦片单位，如 150=1.5 格）
	MoveSpeedTilesPerSec  float64                                //大地图行军移动速度（瓦片/秒）
	Waypoints             []worldsub.SlgTilePos                  //部队 A* 规划的行军折线路径点列表
	WaypointIdx           int32                                  //部队当前正在前往的路径点数组下标
	DepartTimeMs          int64                                  //部队出发时间戳（毫秒）
	ArriveTimeMs          int64                                  //部队预计抵达目标的时间戳（毫秒）
	LastTickMs            int64                                  //部队或状态上次心跳结算时间戳（毫秒）
	CarriedResourceItemID int32                                  //部队携带采集资源的道具配置 ID
	CarriedAmount         int64                                  //部队当前已采集携带的资源数量
	LoadCap               int64                                  //部队总资源负重上限
	GatherRatePerMin      int32                                  //部队当前在矿点的实际每分钟采集速度
	TradeResMap           map[int32]int64                        //商队援助行军携带的资源道具数量映射
	RewardItems           map[int32]int64                        //奖励道具列表
	HeroExpGain           int32                                  //战毕胜方统帅可获得的英雄经验
	KillsGain             int64                                  //单场战斗获得的击杀战功增量
	AttrSnapshot          worldsub.SlgBattleAttrSnapshot         //出征时刻固化的部队战斗属性快照
	UpdatedAt             int64                                  //记录最近更新时间戳（毫秒）
}
