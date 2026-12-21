package player

/*
英雄养成存档结构
*/
type SlgHero struct {
	HeroID          int32 `bson:"hero_id" json:"heroId"`                    //统帅配置 ID
	Level           int32 `bson:"level" json:"level"`                       //当前等级
	Exp             int32 `bson:"exp" json:"exp"`                           //当前经验值
	Star            int32 `bson:"star" json:"star"`                         //统帅当前星级
	ActiveSkillLv   int32 `bson:"active_skill_lv" json:"activeSkillLv"`     //统帅主动技能等级
	PassiveSkillLv  int32 `bson:"passive_skill_lv" json:"passiveSkillLv"`   //统帅被动技能等级
	DeployedTroopID int64 `bson:"deployed_troop_id" json:"deployedTroopId"` //统帅当前出征绑定的大地图部队 ID（空闲为 0）
}
