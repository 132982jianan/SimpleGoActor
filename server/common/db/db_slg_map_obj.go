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
	BuildProgressPermille int32  `bson:"build_progress_permille" json:"buildProgressPermille"` //联盟建筑建造进度千分比
	Power                 int64  `bson:"power" json:"power"`                                   //综合战力数值
	OccupyStartMs         int64  `bson:"occupy_start_ms" json:"occupyStartMs"`                 //战略建筑开始占领计时时间戳（毫秒）
	UpdatedAt             int64  `bson:"updated_at" json:"updatedAt"`                          //记录最近更新时间戳（毫秒）
}
