package db

import ranksub "simplegoactor/server/common/db/subdoc/rank"

/*
本服排行榜持久化快照（位于 simplegoactor_s<serverId>.db_slg_rank）
*/
type DbSlgRank struct {
	RankType  int32                  `bson:"_id" json:"rankType"`         //排行榜类型枚举值
	Entries   []ranksub.SlgRankEntry `bson:"entries" json:"entries"`      //排行榜条目列表
	UpdatedAt int64                  `bson:"updated_at" json:"updatedAt"` //记录最近更新时间戳（毫秒）
}
