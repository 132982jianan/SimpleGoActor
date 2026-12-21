package db

import kvksub "simplegoactor/server/common/db/subdoc/kvk"

/*
DbKvkState 强类型查询与更新字段集合
*/
type DbKvkStateFields struct {
	CrossBlockID   Field[DbKvkState, int32]                   //跨服战区唯一标识（主键 _id）
	SeasonID       Field[DbKvkState, int32]                   //KvK 赛季唯一编号
	SeasonName     Field[DbKvkState, string]                  //KvK 赛季展示名称
	Phase          Field[DbKvkState, int32]                   //KvK 当前阶段编号（1~5）
	PhaseStartMs   Field[DbKvkState, int64]                   //当前阶段开始时间戳（毫秒）
	PhaseEndMs     Field[DbKvkState, int64]                   //当前阶段结束时间戳（毫秒）
	PlayerScores   Field[DbKvkState, []kvksub.KvkScoreRecord] //KvK 个人积分列表
	AllianceScores Field[DbKvkState, []kvksub.KvkScoreRecord] //KvK 联盟积分列表
	SectorScores   Field[DbKvkState, []kvksub.KvkScoreRecord] //KvK 区服积分列表
	Settled        Field[DbKvkState, bool]                    //KvK 赛季奖励是否已结算
	UpdatedAt      Field[DbKvkState, int64]                   //记录最近更新时间戳（毫秒）
}

// DbKvkStateField DbKvkState 强类型字段单例
var DbKvkStateField = DbKvkStateFields{
	CrossBlockID:   Field[DbKvkState, int32]{Name: "_id"},
	SeasonID:       Field[DbKvkState, int32]{Name: "SeasonID"},
	SeasonName:     Field[DbKvkState, string]{Name: "SeasonName"},
	Phase:          Field[DbKvkState, int32]{Name: "Phase"},
	PhaseStartMs:   Field[DbKvkState, int64]{Name: "PhaseStartMs"},
	PhaseEndMs:     Field[DbKvkState, int64]{Name: "PhaseEndMs"},
	PlayerScores:   Field[DbKvkState, []kvksub.KvkScoreRecord]{Name: "PlayerScores"},
	AllianceScores: Field[DbKvkState, []kvksub.KvkScoreRecord]{Name: "AllianceScores"},
	SectorScores:   Field[DbKvkState, []kvksub.KvkScoreRecord]{Name: "SectorScores"},
	Settled:        Field[DbKvkState, bool]{Name: "Settled"},
	UpdatedAt:      Field[DbKvkState, int64]{Name: "UpdatedAt"},
}
