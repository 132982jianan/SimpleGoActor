package player

/*
英雄养成存档结构
*/
type SlgHero struct {
	HeroID          int32 //统帅配置 ID
	Level           int32 //当前等级
	Exp             int32 //当前经验值
	Star            int32 //统帅当前星级
	ActiveSkillLv   int32 //统帅主动技能等级
	PassiveSkillLv  int32 //统帅被动技能等级
	DeployedTroopID int64 //统帅当前出征绑定的大地图部队 ID（空闲为 0）
}
