package model

/*
战报中单个参战单位的伤亡与技能统计
*/
type SlgBattleReportUnit struct {
	UnitEntityID  int64          `json:"unitEntityId"`         //参战单位实体唯一 ID（部队 ID 或静态对象 ID）
	Side          int32          `json:"side"`                 //参战阵营（1=攻方 2=守方）
	OwnerPlayerID int64          `json:"ownerPlayerId"`        //归属玩家唯一 ID
	Name          string         `json:"name"`                 //参战单位展示名称
	LeadHeroID    int32          `json:"leadHeroId"`           //主将统帅配置 ID
	UnitClass     int32          `json:"unitClass"`            //主导兵种类别（1=步 2=骑 3=弓 4=法）
	InitialTroops int32          `json:"initialTroops"`        //开战初始兵力数
	RemainTroops  int32          `json:"remainTroops"`         //战毕剩余兵力数
	LightWounded  int32          `json:"lightWounded"`         //轻伤兵力数（战毕回城自愈）
	HeavyWounded  int32          `json:"heavyWounded"`         //重伤兵力数（归城后进入医院等待治疗）
	DeadTroops    int32          `json:"deadTroops"`           //战损永久阵亡兵力数
	TotalDamage   int64          `json:"totalDamage"`          //参战单位本场战斗累计造成总伤害
	TotalHeal     int64          `json:"totalHeal"`            //参战单位本场战斗累计治疗总兵力
	SkillCasts    map[string]int `json:"skillCasts,omitempty"` //本场战斗各技能释放次数统计映射
}
