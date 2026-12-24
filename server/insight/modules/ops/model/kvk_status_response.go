package model

/*
KvK 跨服赛季状态与推进结果响应
*/
type KvkStatusResponse struct {
	SeasonID       int32  `json:"seasonId"`       //当前 KvK 赛季编号
	SeasonName     string `json:"seasonName"`     //当前 KvK 赛季名称
	Phase          int32  `json:"phase"`          //当前赛程阶段（0~4）
	PhaseEndTimeMs int64  `json:"phaseEndTimeMs"` //当前阶段截止时间戳（毫秒）
	KvkServerID    int32  `json:"kvkServerId"`    //KvK 跨服战场业务服号（1001）
	Message        string `json:"message"`        //附加提示文案
}
