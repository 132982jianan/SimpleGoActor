package db

/*
独立联盟服主档文档（位于 simplegoactor_alliance.db_alliance）
*/
type DbAlliance struct {
	AllianceID     int64           `bson:"_id" json:"allianceId"`                 //联盟唯一 ID
	SectorID       int32           `bson:"sector_id" json:"sectorId"`             //逻辑区服 ID（常规服 1~5）
	Name           string          `bson:"name" json:"name"`                      //实体、角色、联盟或赛季名称
	Tag            string          `bson:"tag" json:"tag"`                        //联盟简称标签
	LeaderID       int64           `bson:"leader_id" json:"leaderId"`             //盟主玩家 ID
	LeaderName     string          `bson:"leader_name" json:"leaderName"`         //盟主或集结队长角色昵称
	Notice         string          `bson:"notice" json:"notice"`                  //联盟公告文本
	Level          int32           `bson:"level" json:"level"`                    //当前等级
	Power          int64           `bson:"power" json:"power"`                    //综合战力数值
	TerritoryCount int32           `bson:"territory_count" json:"territoryCount"` //联盟当前已占领的领地旗帜与要塞数量
	TechLevels     map[int32]int32 `bson:"tech_levels" json:"techLevels"`         //各科技配置 ID 当前等级映射表
	TechExp        map[int32]int64 `bson:"tech_exp" json:"techExp"`               //各联盟科技当前累计捐献经验映射
	CreatedAt      int64           `bson:"created_at" json:"createdAt"`           //记录创建时间戳（毫秒）
	UpdatedAt      int64           `bson:"updated_at" json:"updatedAt"`           //记录最近更新时间戳（毫秒）
}
