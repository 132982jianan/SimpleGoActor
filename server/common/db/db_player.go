package db

/*
内城队列存档结构（建筑/科技/造兵/治疗）
*/
type DbSlgQueue struct {
	QueueID       string          `bson:"queue_id" json:"queueId"`                           //内城队列唯一 ID
	QueueType     int32           `bson:"queue_type" json:"queueType"`                       // 1=建筑 2=科技 3=造兵 4=治疗
	TargetID      int32           `bson:"target_id" json:"targetId"`                         //队列目标配置 ID（建筑/科技/兵种）
	TargetLevel   int32           `bson:"target_level" json:"targetLevel"`                   //队列升级目标等级或训练数量
	HealTroops    map[int32]int32 `bson:"heal_troops,omitempty" json:"healTroops,omitempty"` //HealTroops 字段数据
	StartTimeMs   int64           `bson:"start_time_ms" json:"startTimeMs"`                  //队列或行军开始时间戳（毫秒）
	FinishTimeMs  int64           `bson:"finish_time_ms" json:"finishTimeMs"`                //队列或任务预计完成时间戳（毫秒）
	HelpCount     int32           `bson:"help_count" json:"helpCount"`                       //队列当前已获得的盟友加速帮助次数
	MaxHelpCount  int32           `bson:"max_help_count" json:"maxHelpCount"`                //队列允许接受联盟加速帮助的最大次数
	HelpRequested bool            `bson:"help_requested" json:"helpRequested"`               //该队列是否已向联盟发起过加速帮助
}

/*
英雄养成存档结构
*/
type DbSlgHero struct {
	HeroID          int32 `bson:"hero_id" json:"heroId"`                    //统帅配置 ID
	Level           int32 `bson:"level" json:"level"`                       //当前等级
	Exp             int32 `bson:"exp" json:"exp"`                           //当前经验值
	Star            int32 `bson:"star" json:"star"`                         //统帅当前星级
	ActiveSkillLv   int32 `bson:"active_skill_lv" json:"activeSkillLv"`     //统帅主动技能等级
	PassiveSkillLv  int32 `bson:"passive_skill_lv" json:"passiveSkillLv"`   //统帅被动技能等级
	DeployedTroopID int64 `bson:"deployed_troop_id" json:"deployedTroopId"` //统帅当前出征绑定的大地图部队 ID（空闲为 0）
}

/*
英雄编队预设存档结构
*/
type DbSlgFormationPreset struct {
	SlotIndex int32           `bson:"slot_index" json:"slotIndex"` //出征编队预设槽位索引
	Name      string          `bson:"name" json:"name"`            //实体、角色、联盟或赛季名称
	HeroIDs   []int32         `bson:"hero_ids" json:"heroIds"`     //部队或集结携带的统帅 ID 列表（首位为主将）
	Units     map[int32]int32 `bson:"units" json:"units"`          //各兵种配置 ID 到当前兵力数量的映射表
}

/*
坐标书签存档结构
*/
type DbSlgBookmark struct {
	ID       string `bson:"id" json:"id"`              //实体或 Actor 唯一标识
	Label    string `bson:"label" json:"label"`        //事件展示标签或任务描述
	ServerID int32  `bson:"server_id" json:"serverId"` //游戏服业务服号（1~5 或 1001）
	X        int32  `bson:"x" json:"x"`                //大地图瓦片 X 坐标
	Y        int32  `bson:"y" json:"y"`                //大地图瓦片 Y 坐标
	Tag      int32  `bson:"tag" json:"tag"`            //联盟简称标签
}

/*
玩家 SLG 内城与养成全量存档
*/
type DbSlgPlayerData struct {
	Buildings          map[int32]int32        `bson:"buildings" json:"buildings"`                      //内城建筑列表快照
	BuildingCollectAt  map[int32]int64        `bson:"building_collect_at" json:"buildingCollectAt"`    //各资源建筑上次收取产出的时间戳映射（毫秒）
	Queues             []DbSlgQueue           `bson:"queues" json:"queues"`                            //玩家当前运行中的内城队列映射表
	TechLevels         map[int32]int32        `bson:"tech_levels" json:"techLevels"`                   //各科技配置 ID 当前等级映射表
	IdleTroops         map[int32]int32        `bson:"idle_troops" json:"idleTroops"`                   //IdleTroops 字段数据
	WoundedTroops      map[int32]int32        `bson:"wounded_troops" json:"woundedTroops"`             //医院中待治疗的各兵种重伤兵映射表
	Heroes             map[int32]*DbSlgHero   `bson:"heroes" json:"heroes"`                            //玩家已招募统帅映射表（英雄 ID -> 统帅数据）
	Presets            []DbSlgFormationPreset `bson:"presets" json:"presets"`                          //玩家保存的出征编队预设列表
	Bookmarks          []DbSlgBookmark        `bson:"bookmarks" json:"bookmarks"`                      //玩家大地图坐标收藏夹列表
	Stamina            int32                  `bson:"stamina" json:"stamina"`                          //统帅当前可用行动力体力值
	StaminaUpdatedAtMs int64                  `bson:"stamina_updated_at_ms" json:"staminaUpdatedAtMs"` //体力上次自动恢复结算时间戳（毫秒）
	ShieldEndMs        int64                  `bson:"shield_end_ms" json:"shieldEndMs"`                //主城和平护盾结束时间戳（毫秒）
	WallHP             int32                  `bson:"wall_hp" json:"wallHp"`                           //城墙当前剩余耐久度
	MaxWallHP          int32                  `bson:"max_wall_hp" json:"maxWallHp"`                    //城墙最大耐久度上限
	BurnEndMs          int64                  `bson:"burn_end_ms" json:"burnEndMs"`                    //城墙着火燃烧状态结束时间戳（毫秒）
	Power              int64                  `bson:"power" json:"power"`                              //综合战力数值
	TotalKills         int64                  `bson:"total_kills" json:"totalKills"`                   //玩家累计历史击杀战功总数
	AllianceTechLevels map[int32]int32        `bson:"alliance_tech_levels" json:"allianceTechLevels"`  //玩家当前享有的联盟科技等级快照映射
	KvkDailyClaimDay   string                 `bson:"kvk_daily_claim_day" json:"kvkDailyClaimDay"`     //玩家上次领取 KvK 每日积分奖励的日期编号
}

/*
玩家主档持久化文档（位于 simplegoactor_s<serverId>.db_player，一服一库独占）
*/
type DbPlayer struct {
	PlayerID        int64           `bson:"_id" json:"playerId"`                       //玩家唯一 ID
	Account         string          `bson:"account" json:"account"`                    //玩家登录账号名
	Nickname        string          `bson:"nickname" json:"nickname"`                  //玩家角色昵称
	HomeSectorID    int32           `bson:"home_sector_id" json:"homeSectorId"`        //玩家归属常驻区服 ID（跨服进入 KvK 后保持原服号不变）
	CurrentServerID int32           `bson:"current_server_id" json:"currentServerId"`  //玩家当前所在活跃游戏服 ID（含 KvK 1001）
	InCrossServer   int32           `bson:"in_cross_server" json:"inCrossServer"`      // 0=在本服，1001=身处 KvK 战场
	AllianceID      int64           `bson:"alliance_id" json:"allianceId"`             //联盟唯一 ID
	AllianceTag     string          `bson:"alliance_tag" json:"allianceTag"`           //联盟简称标签（如 KNT）
	SlgCityObjID    int64           `bson:"slg_city_obj_id" json:"slgCityObjId"`       //玩家主城在大地图的实体 ID
	SlgCityX        int32           `bson:"slg_city_x" json:"slgCityX"`                //玩家主城大地图 X 瓦片坐标
	SlgCityY        int32           `bson:"slg_city_y" json:"slgCityY"`                //玩家主城大地图 Y 瓦片坐标
	CrossCityObjID  int64           `bson:"cross_city_obj_id" json:"crossCityObjId"`   //CrossCityObjID 唯一标识
	CrossCityX      int32           `bson:"cross_city_x" json:"crossCityX"`            //CrossCityX 字段数据
	CrossCityY      int32           `bson:"cross_city_y" json:"crossCityY"`            //CrossCityY 字段数据
	LastMigrateAtMs int64           `bson:"last_migrate_at_ms" json:"lastMigrateAtMs"` //玩家上次永久迁服时间戳（毫秒，用于冷却校验）
	Items           map[int32]int64 `bson:"items" json:"items"`                        //玩家背包道具数量映射表（道具 ID -> 数量）
	SlgData         DbSlgPlayerData `bson:"slg_data" json:"slgData"`                   //玩家全部 SLG 内城、兵营、科技、英雄与城池扩展数据
	CreatedAt       int64           `bson:"created_at" json:"createdAt"`               //记录创建时间戳（毫秒）
	UpdatedAt       int64           `bson:"updated_at" json:"updatedAt"`               //记录最近更新时间戳（毫秒）
}
