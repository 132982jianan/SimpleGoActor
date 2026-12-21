package db

import kvksub "simplegoactor/server/common/db/subdoc/kvk"

/*
KvK 赛季阶段与跨服三榜存档文档（位于 simplegoactor_global.db_kvk_state）
*/
type DbKvkState struct {
	CrossBlockID   int32 `bson:"_id"`      //CrossBlockID 唯一标识
	SeasonID       int32                   //KvK 赛季唯一编号
	SeasonName     string                  //KvK 赛季展示名称
	Phase          int32                   //KvK 赛季当前阶段编号（1~5）
	PhaseStartMs   int64                   //KvK 当前阶段开始时间戳（毫秒）
	PhaseEndMs     int64                   //KvK 当前阶段结束时间戳（毫秒）
	PlayerScores   []kvksub.KvkScoreRecord //KvK 个人积分统计列表
	AllianceScores []kvksub.KvkScoreRecord //KvK 联盟积分与排名统计列表
	SectorScores   []kvksub.KvkScoreRecord //KvK 各参战区服总积分统计列表
	Settled        bool                    //KvK 赛季奖励是否已结算发奖
	UpdatedAt      int64                   //记录最近更新时间戳（毫秒）
}
