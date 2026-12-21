package model

/*
战报中单个参战单位的伤亡与技能统计
*/
type SlgBattleReportUnit struct {
	UnitEntityID  int64          `json:"unitEntityId"`         //参战单位实体唯一 ID（部队 ID 或静态对象 ID）
	Side          int32          `json:"side"`                 // 1=攻方 2=守方
	OwnerPlayerID int64          `json:"ownerPlayerId"`        //归属玩家唯一 ID
	Name          string         `json:"name"`                 //实体、角色、联盟或赛季名称
	LeadHeroID    int32          `json:"leadHeroId"`           //主将统帅配置 ID
	UnitClass     int32          `json:"unitClass"`            //主导兵种类别（1=步 2=骑 3=弓 4=法）
	InitialTroops int32          `json:"initialTroops"`        //InitialTroops 字段数据
	RemainTroops  int32          `json:"remainTroops"`         //战毕剩余兵力数
	LightWounded  int32          `json:"lightWounded"`         //轻伤兵力数（战毕回城自愈）
	HeavyWounded  int32          `json:"heavyWounded"`         //重伤兵力数（归城后进入医院等待治疗）
	DeadTroops    int32          `json:"deadTroops"`           //战损永久阵亡兵力数
	TotalDamage   int64          `json:"totalDamage"`          //参战单位本场战斗累计造成总伤害
	TotalHeal     int64          `json:"totalHeal"`            //参战单位本场战斗累计治疗总兵力
	SkillCasts    map[string]int `json:"skillCasts,omitempty"` //本场战斗各技能释放次数统计映射
}

/*
结构化 SLG 实时战斗战报 JSON 载荷（投递至 center.MailActor 归档，前端 SlgBattleReportCard 渲染）
*/
type SlgBattleReport struct {
	BattleID   int64                 `json:"battleId"`            //战局唯一 ID
	ServerID   int32                 `json:"serverId"`            //游戏服业务服号（1~5 或 1001）
	BattleKind string                `json:"battleKind"`          // pve / pvp_field / city_siege / building_siege
	CenterX    int32                 `json:"centerX"`             //战场或区域中心 X 瓦片坐标
	CenterY    int32                 `json:"centerY"`             //战场或区域中心 Y 瓦片坐标
	Rounds     int32                 `json:"rounds"`              //战局总回合数
	WinnerSide int32                 `json:"winnerSide"`          // 1=攻方胜 2=守方胜 0=平/脱战
	LootItems  map[int32]int64       `json:"lootItems,omitempty"` //行军劫掠或探索获取的战利品道具映射
	Units      []SlgBattleReportUnit `json:"units"`               //各兵种配置 ID 到当前兵力数量的映射表
	Timestamp  int64                 `json:"timestamp"`           //事件发生时间戳（毫秒）
}
