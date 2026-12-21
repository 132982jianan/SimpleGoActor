package db

/*
DbAlliance 强类型查询与更新字段集合
*/
type DbAllianceFields struct {
	AllianceID     Field[DbAlliance, int64]           //联盟唯一 ID（主键 _id）
	SectorID       Field[DbAlliance, int32]           //逻辑区服 ID
	Name           Field[DbAlliance, string]          //联盟名称
	Tag            Field[DbAlliance, string]          //联盟简称标签
	LeaderID       Field[DbAlliance, int64]           //盟主玩家 ID
	LeaderName     Field[DbAlliance, string]          //盟主昵称
	Notice         Field[DbAlliance, string]          //联盟公告文本
	Level          Field[DbAlliance, int32]           //当前等级
	Power          Field[DbAlliance, int64]           //综合战力数值
	TerritoryCount Field[DbAlliance, int32]           //联盟领地数量
	TechLevels     Field[DbAlliance, map[int32]int32] //联盟科技等级映射
	TechExp        Field[DbAlliance, map[int32]int64] //联盟科技经验映射
	CreatedAt      Field[DbAlliance, int64]           //记录创建时间戳（毫秒）
	UpdatedAt      Field[DbAlliance, int64]           //记录最近更新时间戳（毫秒）
}

// DbAllianceField DbAlliance 强类型字段单例
var DbAllianceField = DbAllianceFields{
	AllianceID:     Field[DbAlliance, int64]{Name: "_id"},
	SectorID:       Field[DbAlliance, int32]{Name: "SectorID"},
	Name:           Field[DbAlliance, string]{Name: "Name"},
	Tag:            Field[DbAlliance, string]{Name: "Tag"},
	LeaderID:       Field[DbAlliance, int64]{Name: "LeaderID"},
	LeaderName:     Field[DbAlliance, string]{Name: "LeaderName"},
	Notice:         Field[DbAlliance, string]{Name: "Notice"},
	Level:          Field[DbAlliance, int32]{Name: "Level"},
	Power:          Field[DbAlliance, int64]{Name: "Power"},
	TerritoryCount: Field[DbAlliance, int32]{Name: "TerritoryCount"},
	TechLevels:     Field[DbAlliance, map[int32]int32]{Name: "TechLevels"},
	TechExp:        Field[DbAlliance, map[int32]int64]{Name: "TechExp"},
	CreatedAt:      Field[DbAlliance, int64]{Name: "CreatedAt"},
	UpdatedAt:      Field[DbAlliance, int64]{Name: "UpdatedAt"},
}
