package model

/*
Portal GM 集群状态接口返回的 KvK 赛季摘要信息
*/
type GmKvkStatusInfo struct {
	SeasonID       int32  `json:"seasonId"`       //当前 KvK 赛季编号
	SeasonName     string `json:"seasonName"`     //当前 KvK 赛季名称
	Phase          int32  `json:"phase"`          //当前 KvK 赛程阶段编号
	PhaseEndTimeMs int64  `json:"phaseEndTimeMs"` //当前赛程阶段结束时间戳（毫秒）
	KvkServerID    int32  `json:"kvkServerId"`    //KvK 跨服战场逻辑服号
}
