package db

import worldsub "simplegoactor/server/common/db/subdoc/world"

/*
本服大地图活跃部队持久化文档（位于 simplegoactor_s<serverId>.db_slg_troop）
*/
type DbSlgTroop struct {
	TroopID               int64                          `bson:"_id" json:"troopId"`                                    //大地图行军部队唯一 ID
	OwnerPlayerID         int64                          `bson:"owner_player_id" json:"ownerPlayerId"`                  //归属玩家唯一 ID
	OwnerName             string                         `bson:"owner_name" json:"ownerName"`                           //归属玩家昵称
	AllianceID            int64                          `bson:"alliance_id" json:"allianceId"`                         //联盟唯一 ID
	AllianceTag           string                         `bson:"alliance_tag" json:"allianceTag"`                       //联盟简称标签（如 KNT）
	HomeSectorID          int32                          `bson:"home_sector_id" json:"homeSectorId"`                    //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	HomeCityX             int32                          `bson:"home_city_x" json:"homeCityX"`                          //所属主城在大地图的 X 瓦片坐标
	HomeCityY             int32                          `bson:"home_city_y" json:"homeCityY"`                          //所属主城在大地图的 Y 瓦片坐标
	RegionX               int32                          `bson:"region_x" json:"regionX"`                               //所在 Region 网格 X 坐标
	RegionY               int32                          `bson:"region_y" json:"regionY"`                               //所在 Region 网格 Y 坐标
	MarchType             int32                          `bson:"march_type" json:"marchType"`                           //行军任务类型编号（采集/打野/攻城/集结/增援/侦查等 14 种）
	State                 int32                          `bson:"state" json:"state"`                                    //实体、部队、集结或 Actor 当前状态
	PrimaryUnitClass      int32                          `bson:"primary_unit_class" json:"primaryUnitClass"`            //部队主导兵种类别（1=步 2=骑 3=弓 4=法）
	HeroIDs               []int32                        `bson:"hero_ids" json:"heroIds"`                               //部队或集结携带的统帅 ID 列表（首位为主将）
	Units                 map[int32]int32                `bson:"units" json:"units"`                                    //各兵种配置 ID 到当前兵力数量的映射表
	InitialUnits          map[int32]int32                `bson:"initial_units" json:"initialUnits"`                     //部队出发或开战时的初始各兵种数量映射
	WoundedUnits          map[int32]int32                `bson:"wounded_units" json:"woundedUnits"`                     //战毕进入医院的各兵种重伤兵力映射表
	CurX100               int32                          `bson:"cur_x100" json:"curX100"`                               //部队当前实时百分制 X 坐标
	CurY100               int32                          `bson:"cur_y100" json:"curY100"`                               //部队当前实时百分制 Y 坐标
	TargetX               int32                          `bson:"target_x" json:"targetX"`                               //目标大地图 X 瓦片坐标
	TargetY               int32                          `bson:"target_y" json:"targetY"`                               //目标大地图 Y 瓦片坐标
	TargetObjID           int64                          `bson:"target_obj_id" json:"targetObjId"`                      //目标静态地图实体 ID
	TargetTroopID         int64                          `bson:"target_troop_id" json:"targetTroopId"`                  //目标敌方行军部队 ID
	RallyID               int64                          `bson:"rally_id" json:"rallyId"`                               //联盟集结房间唯一 ID
	AttackRangeX100       int32                          `bson:"attack_range_x100" json:"attackRangeX100"`              //单位攻击射程（百分制瓦片单位，如 150=1.5 格）
	MoveSpeedTilesPerSec  float64                        `bson:"move_speed_tiles_per_sec" json:"moveSpeedTilesPerSec"`  //大地图行军移动速度（瓦片/秒）
	Waypoints             []worldsub.SlgTilePos          `bson:"waypoints" json:"waypoints"`                            //部队 A* 规划的行军折线路径点列表
	WaypointIdx           int32                          `bson:"waypoint_idx" json:"waypointIdx"`                       //部队当前正在前往的路径点数组下标
	DepartTimeMs          int64                          `bson:"depart_time_ms" json:"departTimeMs"`                    //部队出发时间戳（毫秒）
	ArriveTimeMs          int64                          `bson:"arrive_time_ms" json:"arriveTimeMs"`                    //部队预计抵达目标的时间戳（毫秒）
	LastTickMs            int64                          `bson:"last_tick_ms" json:"lastTickMs"`                        //部队或状态上次心跳结算时间戳（毫秒）
	CarriedResourceItemID int32                          `bson:"carried_resource_item_id" json:"carriedResourceItemId"` //部队携带采集资源的道具配置 ID
	CarriedAmount         int64                          `bson:"carried_amount" json:"carriedAmount"`                   //部队当前已采集携带的资源数量
	LoadCap               int64                          `bson:"load_cap" json:"loadCap"`                               //部队总资源负重上限
	GatherRatePerMin      int32                          `bson:"gather_rate_per_min" json:"gatherRatePerMin"`           //部队当前在矿点的实际每分钟采集速度
	TradeResMap           map[int32]int64                `bson:"trade_res_map,omitempty" json:"tradeResMap,omitempty"`  //商队援助行军携带的资源道具数量映射
	RewardItems           map[int32]int64                `bson:"reward_items,omitempty" json:"rewardItems,omitempty"`   //奖励道具列表
	HeroExpGain           int32                          `bson:"hero_exp_gain" json:"heroExpGain"`                      //战毕胜方统帅可获得的英雄经验
	KillsGain             int64                          `bson:"kills_gain" json:"killsGain"`                           //单场战斗获得的击杀战功增量
	AttrSnapshot          worldsub.SlgBattleAttrSnapshot `bson:"attr_snapshot" json:"attrSnapshot"`                     //出征时刻固化的部队战斗属性快照
	UpdatedAt             int64                          `bson:"updated_at" json:"updatedAt"`                           //记录最近更新时间戳（毫秒）
}
