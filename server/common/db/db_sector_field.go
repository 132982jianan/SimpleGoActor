package db

/*
DbSector 强类型查询与更新字段集合
*/
type DbSectorFields struct {
	SectorID        Field[DbSector, int32]  //逻辑区服 ID（主键 _id）
	Name            Field[DbSector, string] //区服名称
	CrossBlockID    Field[DbSector, int32]  //所属跨服战区 ID
	Status          Field[DbSector, int32]  //区服状态（1=流畅 2=繁忙 3=维护）
	AllowMigrateIn  Field[DbSector, bool]   //是否允许外服玩家永久迁入
	OpenAtMillis    Field[DbSector, int64]  //开服时间戳（毫秒）
	RegisteredCount Field[DbSector, int32]  //区服累计注册人数
}

// DbSectorField DbSector 强类型字段单例
var DbSectorField = DbSectorFields{
	SectorID:        Field[DbSector, int32]{Name: "_id"},
	Name:            Field[DbSector, string]{Name: "Name"},
	CrossBlockID:    Field[DbSector, int32]{Name: "CrossBlockID"},
	Status:          Field[DbSector, int32]{Name: "Status"},
	AllowMigrateIn:  Field[DbSector, bool]{Name: "AllowMigrateIn"},
	OpenAtMillis:    Field[DbSector, int64]{Name: "OpenAtMillis"},
	RegisteredCount: Field[DbSector, int32]{Name: "RegisteredCount"},
}
