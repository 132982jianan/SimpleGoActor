package db

import ranksub "simplegoactor/server/common/db/subdoc/rank"

/*
DbSlgRank 强类型查询与更新字段集合
*/
type DbSlgRankFields struct {
	RankType  Field[DbSlgRank, int32]                  //排行榜类型枚举值（主键 _id）
	Entries   Field[DbSlgRank, []ranksub.SlgRankEntry] //排行榜条目列表
	UpdatedAt Field[DbSlgRank, int64]                  //记录最近更新时间戳（毫秒）
}

// DbSlgRankField DbSlgRank 强类型字段单例
var DbSlgRankField = DbSlgRankFields{
	RankType:  Field[DbSlgRank, int32]{Name: "_id"},
	Entries:   Field[DbSlgRank, []ranksub.SlgRankEntry]{Name: "Entries"},
	UpdatedAt: Field[DbSlgRank, int64]{Name: "UpdatedAt"},
}
