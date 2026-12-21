package db

/*
区服配置文档（位于 simplegoactor_global.db_sector）
*/
type DbSector struct {
	SectorID        int32  `bson:"_id" json:"sectorId"`                     //逻辑区服 ID（常规服 1~5）
	Name            string `bson:"name" json:"name"`                        //实体、角色、联盟或赛季名称
	CrossBlockID    int32  `bson:"cross_block_id" json:"crossBlockId"`      //CrossBlockID 唯一标识
	Status          int32  `bson:"status" json:"status"`                    // 1=流畅 2=繁忙 3=维护
	AllowMigrateIn  bool   `bson:"allow_migrate_in" json:"allowMigrateIn"`  //是否允许外服玩家永久迁入本服
	OpenAtMillis    int64  `bson:"open_at_millis" json:"openAtMillis"`      //区服开服时间戳（毫秒）
	RegisteredCount int32  `bson:"registered_count" json:"registeredCount"` //该区服累计注册玩家数
}
