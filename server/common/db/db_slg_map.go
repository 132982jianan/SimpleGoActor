package db

/*
本服大地图静态实体持久化文档（位于 simplegoactor_s<serverId>.db_slg_map_obj）
*/
type DbSlgMapObj struct {
	ObjID                 int64  `bson:"_id" json:"objId"`                                     //大地图静态实体唯一 ID
	ObjType               int32  `bson:"obj_type" json:"objType"`                              //大地图静态实体类型（主城/矿点/野怪/Boss/遗迹/关隘/圣坛/王座/旗帜）
	ConfigID              int32  `bson:"config_id" json:"configId"`                            //策划表配置 ID
	RegionX               int32  `bson:"region_x" json:"regionX"`                              //所在 Region 网格 X 坐标
	RegionY               int32  `bson:"region_y" json:"regionY"`                              //所在 Region 网格 Y 坐标
	X                     int32  `bson:"x" json:"x"`                                           //大地图瓦片 X 坐标
	Y                     int32  `bson:"y" json:"y"`                                           //大地图瓦片 Y 坐标
	Footprint             int32  `bson:"footprint" json:"footprint"`                           //地图静态对象占地边长格数（如主城 2×2）
	Level                 int32  `bson:"level" json:"level"`                                   //当前等级
	Name                  string `bson:"name" json:"name"`                                     //实体、角色、联盟或赛季名称
	OwnerPlayerID         int64  `bson:"owner_player_id" json:"ownerPlayerId"`                 //归属玩家唯一 ID
	OwnerName             string `bson:"owner_name" json:"ownerName"`                          //归属玩家昵称
	AllianceID            int64  `bson:"alliance_id" json:"allianceId"`                        //联盟唯一 ID
	AllianceTag           string `bson:"alliance_tag" json:"allianceTag"`                      //联盟简称标签（如 KNT）
	AllianceName          string `bson:"alliance_name" json:"allianceName"`                    //联盟名称
	HomeSectorID          int32  `bson:"home_sector_id" json:"homeSectorId"`                   //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	ShieldEndMs           int64  `bson:"shield_end_ms" json:"shieldEndMs"`                     //主城和平护盾结束时间戳（毫秒）
	WallHP                int32  `bson:"wall_hp" json:"wallHp"`                                //城墙当前剩余耐久度
	MaxWallHP             int32  `bson:"max_wall_hp" json:"maxWallHp"`                         //城墙最大耐久度上限
	BurnEndMs             int64  `bson:"burn_end_ms" json:"burnEndMs"`                         //城墙着火燃烧状态结束时间戳（毫秒）
	CrossShadow           bool   `bson:"cross_shadow" json:"crossShadow"`                      //是否处于跨服出战虚影保护状态
	RemainResource        int64  `bson:"remain_resource" json:"remainResource"`                //资源矿点当前剩余可采集储量
	TotalResource         int64  `bson:"total_resource" json:"totalResource"`                  //资源矿点初始总储量
	ResourceItemID        int32  `bson:"resource_item_id" json:"resourceItemId"`               //资源矿点产出对应的道具配置 ID
	BaseGatherRatePerMin  int32  `bson:"base_gather_rate_per_min" json:"baseGatherRatePerMin"` //资源矿点每分钟基础采集速率
	MonsterTroops         int32  `bson:"monster_troops" json:"monsterTroops"`                  //野怪当前剩余兵力
	MonsterMaxTroops      int32  `bson:"monster_max_troops" json:"monsterMaxTroops"`           //野怪初始最大兵力
	MonsterAtk            int32  `bson:"monster_atk" json:"monsterAtk"`                        //野怪基础攻击力
	MonsterDef            int32  `bson:"monster_def" json:"monsterDef"`                        //野怪基础防御力
	BuildProgressPermille int32  `bson:"build_progress_permille" json:"buildProgressPermille"` //BuildProgressPermille 字段数据
	Power                 int64  `bson:"power" json:"power"`                                   //综合战力数值
	OccupyStartMs         int64  `bson:"occupy_start_ms" json:"occupyStartMs"`                 //战略建筑开始占领计时时间戳（毫秒）
	UpdatedAt             int64  `bson:"updated_at" json:"updatedAt"`                          //记录最近更新时间戳（毫秒）
}

/*
持久化寻路折点
*/
type DbSlgTilePos struct {
	X int32 `bson:"x" json:"x"` //大地图瓦片 X 坐标
	Y int32 `bson:"y" json:"y"` //大地图瓦片 Y 坐标
}

/*
出征时冻结的部队战斗属性快照
*/
type DbSlgBattleAttrSnapshot struct {
	Atk            int64 `bson:"atk" json:"atk"`                         //基础攻击力属性
	Def            int64 `bson:"def" json:"def"`                         //基础防御力属性
	HP             int64 `bson:"hp" json:"hp"`                           //基础生命值属性
	DmgUpBps       int64 `bson:"dmg_up_bps" json:"dmgUpBps"`             //增伤加成万分比
	DmgDownBps     int64 `bson:"dmg_down_bps" json:"dmgDownBps"`         //免伤加成万分比
	RageGainBps    int64 `bson:"rage_gain_bps" json:"rageGainBps"`       //怒气获取效率加成万分比
	CritRateBps    int64 `bson:"crit_rate_bps" json:"critRateBps"`       //CritRateBps 万分比加成数值
	CritDmgBps     int64 `bson:"crit_dmg_bps" json:"critDmgBps"`         //CritDmgBps 万分比加成数值
	MarchSpeedBps  int64 `bson:"march_speed_bps" json:"marchSpeedBps"`   //行军速度加成万分比
	GatherSpeedBps int64 `bson:"gather_speed_bps" json:"gatherSpeedBps"` //GatherSpeedBps 万分比加成数值
	LoadCapBps     int64 `bson:"load_cap_bps" json:"loadCapBps"`         //部队负重上限加成万分比
}

/*
本服大地图活跃部队持久化文档（位于 simplegoactor_s<serverId>.db_slg_troop）
*/
type DbSlgTroop struct {
	TroopID               int64                   `bson:"_id" json:"troopId"`                                    //大地图行军部队唯一 ID
	OwnerPlayerID         int64                   `bson:"owner_player_id" json:"ownerPlayerId"`                  //归属玩家唯一 ID
	OwnerName             string                  `bson:"owner_name" json:"ownerName"`                           //归属玩家昵称
	AllianceID            int64                   `bson:"alliance_id" json:"allianceId"`                         //联盟唯一 ID
	AllianceTag           string                  `bson:"alliance_tag" json:"allianceTag"`                       //联盟简称标签（如 KNT）
	HomeSectorID          int32                   `bson:"home_sector_id" json:"homeSectorId"`                    //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	HomeCityX             int32                   `bson:"home_city_x" json:"homeCityX"`                          //所属主城在大地图的 X 瓦片坐标
	HomeCityY             int32                   `bson:"home_city_y" json:"homeCityY"`                          //所属主城在大地图的 Y 瓦片坐标
	RegionX               int32                   `bson:"region_x" json:"regionX"`                               //所在 Region 网格 X 坐标
	RegionY               int32                   `bson:"region_y" json:"regionY"`                               //所在 Region 网格 Y 坐标
	MarchType             int32                   `bson:"march_type" json:"marchType"`                           //行军任务类型编号（采集/打野/攻城/集结/增援/侦查等 14 种）
	State                 int32                   `bson:"state" json:"state"`                                    //实体、部队、集结或 Actor 当前状态
	PrimaryUnitClass      int32                   `bson:"primary_unit_class" json:"primaryUnitClass"`            //部队主导兵种类别（1=步 2=骑 3=弓 4=法）
	HeroIDs               []int32                 `bson:"hero_ids" json:"heroIds"`                               //部队或集结携带的统帅 ID 列表（首位为主将）
	Units                 map[int32]int32         `bson:"units" json:"units"`                                    //各兵种配置 ID 到当前兵力数量的映射表
	InitialUnits          map[int32]int32         `bson:"initial_units" json:"initialUnits"`                     //部队出发或开战时的初始各兵种数量映射
	WoundedUnits          map[int32]int32         `bson:"wounded_units" json:"woundedUnits"`                     //战毕进入医院的各兵种重伤兵力映射表
	CurX100               int32                   `bson:"cur_x100" json:"curX100"`                               //部队当前实时百分制 X 坐标
	CurY100               int32                   `bson:"cur_y100" json:"curY100"`                               //部队当前实时百分制 Y 坐标
	TargetX               int32                   `bson:"target_x" json:"targetX"`                               //目标大地图 X 瓦片坐标
	TargetY               int32                   `bson:"target_y" json:"targetY"`                               //目标大地图 Y 瓦片坐标
	TargetObjID           int64                   `bson:"target_obj_id" json:"targetObjId"`                      //目标静态地图实体 ID
	TargetTroopID         int64                   `bson:"target_troop_id" json:"targetTroopId"`                  //目标敌方行军部队 ID
	RallyID               int64                   `bson:"rally_id" json:"rallyId"`                               //联盟集结房间唯一 ID
	AttackRangeX100       int32                   `bson:"attack_range_x100" json:"attackRangeX100"`              //单位攻击射程（百分制瓦片单位，如 150=1.5 格）
	MoveSpeedTilesPerSec  float64                 `bson:"move_speed_tiles_per_sec" json:"moveSpeedTilesPerSec"`  //大地图行军移动速度（瓦片/秒）
	Waypoints             []DbSlgTilePos          `bson:"waypoints" json:"waypoints"`                            //部队 A* 规划的行军折线路径点列表
	WaypointIdx           int32                   `bson:"waypoint_idx" json:"waypointIdx"`                       //部队当前正在前往的路径点数组下标
	DepartTimeMs          int64                   `bson:"depart_time_ms" json:"departTimeMs"`                    //部队出发时间戳（毫秒）
	ArriveTimeMs          int64                   `bson:"arrive_time_ms" json:"arriveTimeMs"`                    //部队预计抵达目标的时间戳（毫秒）
	LastTickMs            int64                   `bson:"last_tick_ms" json:"lastTickMs"`                        //部队或状态上次心跳结算时间戳（毫秒）
	CarriedResourceItemID int32                   `bson:"carried_resource_item_id" json:"carriedResourceItemId"` //CarriedResourceItemID 唯一标识
	CarriedAmount         int64                   `bson:"carried_amount" json:"carriedAmount"`                   //CarriedAmount 字段数据
	LoadCap               int64                   `bson:"load_cap" json:"loadCap"`                               //部队总资源负重上限
	GatherRatePerMin      int32                   `bson:"gather_rate_per_min" json:"gatherRatePerMin"`           //部队当前在矿点的实际每分钟采集速度
	TradeResMap           map[int32]int64         `bson:"trade_res_map,omitempty" json:"tradeResMap,omitempty"`  //商队援助行军携带的资源道具数量映射
	RewardItems           map[int32]int64         `bson:"reward_items,omitempty" json:"rewardItems,omitempty"`   //奖励道具列表
	HeroExpGain           int32                   `bson:"hero_exp_gain" json:"heroExpGain"`                      //战毕胜方统帅可获得的英雄经验
	KillsGain             int64                   `bson:"kills_gain" json:"killsGain"`                           //单场战斗获得的击杀战功增量
	AttrSnapshot          DbSlgBattleAttrSnapshot `bson:"attr_snapshot" json:"attrSnapshot"`                     //出征时刻固化的部队战斗属性快照
	UpdatedAt             int64                   `bson:"updated_at" json:"updatedAt"`                           //记录最近更新时间戳（毫秒）
}

/*
单条排行榜持久条目
*/
type DbSlgRankEntry struct {
	EntityID  int64  `bson:"entity_id" json:"entityId"`   //排行榜条目所属实体唯一 ID（玩家/联盟/区服）
	Name      string `bson:"name" json:"name"`            //实体、角色、联盟或赛季名称
	Tag       string `bson:"tag" json:"tag"`              //联盟简称标签
	SectorID  int32  `bson:"sector_id" json:"sectorId"`   //逻辑区服 ID（常规服 1~5）
	Score     int64  `bson:"score" json:"score"`          //排行榜或赛季积分
	UpdatedAt int64  `bson:"updated_at" json:"updatedAt"` //记录最近更新时间戳（毫秒）
}

/*
本服排行榜持久化快照（位于 simplegoactor_s<serverId>.db_slg_rank）
*/
type DbSlgRank struct {
	RankType  int32            `bson:"_id" json:"rankType"`         //排行榜类型枚举值
	Entries   []DbSlgRankEntry `bson:"entries" json:"entries"`      //Entries 字段数据
	UpdatedAt int64            `bson:"updated_at" json:"updatedAt"` //记录最近更新时间戳（毫秒）
}
