package db

/*
区服配置文档（位于 simplegoactor_global.db_sector）
*/
type DbSector struct {
	SectorID        int32 `bson:"_id"` //逻辑区服 ID（常规服 1~5）
	Name            string             //实体、角色、联盟或赛季名称
	CrossBlockID    int32              //CrossBlockID 唯一标识
	Status          int32              // 1=流畅 2=繁忙 3=维护
	AllowMigrateIn  bool               //是否允许外服玩家永久迁入本服
	OpenAtMillis    int64              //区服开服时间戳（毫秒）
	RegisteredCount int32              //该区服累计注册玩家数
}
