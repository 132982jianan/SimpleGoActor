package player

/*
玩家 SLG 内城与养成全量存档
*/
type SlgPlayerData struct {
	Buildings          map[int32]int32      `bson:"buildings" json:"buildings"`                      //内城建筑等级映射（建筑 ID -> 等级）
	BuildingCollectAt  map[int32]int64      `bson:"building_collect_at" json:"buildingCollectAt"`    //各资源建筑上次收取产出的时间戳映射（毫秒）
	Queues             []SlgQueue           `bson:"queues" json:"queues"`                            //玩家当前运行中的内城队列列表
	TechLevels         map[int32]int32      `bson:"tech_levels" json:"techLevels"`                   //各科技配置 ID 当前等级映射表
	IdleTroops         map[int32]int32      `bson:"idle_troops" json:"idleTroops"`                   //城内待命兵力映射表（兵种 ID -> 数量）
	WoundedTroops      map[int32]int32      `bson:"wounded_troops" json:"woundedTroops"`             //医院中待治疗的各兵种重伤兵映射表
	Heroes             map[int32]*SlgHero   `bson:"heroes" json:"heroes"`                            //玩家已招募统帅映射表（英雄 ID -> 统帅数据）
	Presets            []SlgFormationPreset `bson:"presets" json:"presets"`                          //玩家保存的出征编队预设列表
	Bookmarks          []SlgBookmark        `bson:"bookmarks" json:"bookmarks"`                      //玩家大地图坐标收藏夹列表
	Stamina            int32                `bson:"stamina" json:"stamina"`                          //统帅当前可用行动力体力值
	StaminaUpdatedAtMs int64                `bson:"stamina_updated_at_ms" json:"staminaUpdatedAtMs"` //体力上次自动恢复结算时间戳（毫秒）
	ShieldEndMs        int64                `bson:"shield_end_ms" json:"shieldEndMs"`                //主城和平护盾结束时间戳（毫秒）
	WallHP             int32                `bson:"wall_hp" json:"wallHp"`                           //城墙当前剩余耐久度
	MaxWallHP          int32                `bson:"max_wall_hp" json:"maxWallHp"`                    //城墙最大耐久度上限
	BurnEndMs          int64                `bson:"burn_end_ms" json:"burnEndMs"`                    //城墙着火燃烧状态结束时间戳（毫秒）
	Power              int64                `bson:"power" json:"power"`                              //综合战力数值
	TotalKills         int64                `bson:"total_kills" json:"totalKills"`                   //玩家累计历史击杀战功总数
	AllianceTechLevels map[int32]int32      `bson:"alliance_tech_levels" json:"allianceTechLevels"`  //玩家当前享有的联盟科技等级快照映射
	KvkDailyClaimDay   string               `bson:"kvk_daily_claim_day" json:"kvkDailyClaimDay"`     //玩家上次领取 KvK 每日积分奖励的日期编号
}
