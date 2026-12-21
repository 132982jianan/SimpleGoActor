package player

/*
玩家 SLG 内城与养成全量存档
*/
type SlgPlayerData struct {
	Buildings          map[int32]int32      //内城建筑等级映射（建筑 ID -> 等级）
	BuildingCollectAt  map[int32]int64      //各资源建筑上次收取产出的时间戳映射（毫秒）
	Queues             []SlgQueue           //玩家当前运行中的内城队列列表
	TechLevels         map[int32]int32      //各科技配置 ID 当前等级映射表
	IdleTroops         map[int32]int32      //城内待命兵力映射表（兵种 ID -> 数量）
	WoundedTroops      map[int32]int32      //医院中待治疗的各兵种重伤兵映射表
	Heroes             map[int32]*SlgHero   //玩家已招募统帅映射表（英雄 ID -> 统帅数据）
	Presets            []SlgFormationPreset //玩家保存的出征编队预设列表
	Bookmarks          []SlgBookmark        //玩家大地图坐标收藏夹列表
	Stamina            int32                //统帅当前可用行动力体力值
	StaminaUpdatedAtMs int64                //体力上次自动恢复结算时间戳（毫秒）
	ShieldEndMs        int64                //主城和平护盾结束时间戳（毫秒）
	WallHP             int32                //城墙当前剩余耐久度
	MaxWallHP          int32                //城墙最大耐久度上限
	BurnEndMs          int64                //城墙着火燃烧状态结束时间戳（毫秒）
	Power              int64                //综合战力数值
	TotalKills         int64                //玩家累计历史击杀战功总数
	AllianceTechLevels map[int32]int32      //玩家当前享有的联盟科技等级快照映射
	KvkDailyClaimDay   string               //玩家上次领取 KvK 每日积分奖励的日期编号
}
