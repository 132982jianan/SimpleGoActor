package db

import kvksub "simplegoactor/server/common/db/subdoc/kvk"

/*
KvK 赛季阶段与跨服三榜存档文档（位于 simplegoactor_global.db_kvk_state）
*/
type DbKvkState struct {
	CrossBlockID   int32                   `bson:"_id" json:"crossBlockId"`               //CrossBlockID 唯一标识
	SeasonID       int32                   `bson:"season_id" json:"seasonId"`             //KvK 赛季唯一编号
	SeasonName     string                  `bson:"season_name" json:"seasonName"`         //KvK 赛季展示名称
	Phase          int32                   `bson:"phase" json:"phase"`                    //KvK 赛季当前阶段编号（1~5）
	PhaseStartMs   int64                   `bson:"phase_start_ms" json:"phaseStartMs"`    //KvK 当前阶段开始时间戳（毫秒）
	PhaseEndMs     int64                   `bson:"phase_end_ms" json:"phaseEndMs"`        //KvK 当前阶段结束时间戳（毫秒）
	PlayerScores   []kvksub.KvkScoreRecord `bson:"player_scores" json:"playerScores"`     //KvK 个人积分统计列表
	AllianceScores []kvksub.KvkScoreRecord `bson:"alliance_scores" json:"allianceScores"` //KvK 联盟积分与排名统计列表
	SectorScores   []kvksub.KvkScoreRecord `bson:"sector_scores" json:"sectorScores"`     //KvK 各参战区服总积分统计列表
	Settled        bool                    `bson:"settled" json:"settled"`                //KvK 赛季奖励是否已结算发奖
	UpdatedAt      int64                   `bson:"updated_at" json:"updatedAt"`           //记录最近更新时间戳（毫秒）
}
