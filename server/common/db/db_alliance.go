package db

/*
独立联盟服主档文档（位于 simplegoactor_alliance.db_alliance）
*/
type DbAlliance struct {
	AllianceID     int64 `bson:"_id"` //联盟唯一 ID
	SectorID       int32              //逻辑区服 ID（常规服 1~5）
	Name           string             //实体、角色、联盟或赛季名称
	Tag            string             //联盟简称标签
	LeaderID       int64              //盟主玩家 ID
	LeaderName     string             //盟主或集结队长角色昵称
	Notice         string             //联盟公告文本
	Level          int32              //当前等级
	Power          int64              //综合战力数值
	TerritoryCount int32              //联盟当前已占领的领地旗帜与要塞数量
	TechLevels     map[int32]int32    //各科技配置 ID 当前等级映射表
	TechExp        map[int32]int64    //各联盟科技当前累计捐献经验映射
	CreatedAt      int64              //记录创建时间戳（毫秒）
	UpdatedAt      int64              //记录最近更新时间戳（毫秒）
}
