package model

/*
Portal GM 推进 KvK 赛程阶段接口响应载荷
*/
type GmKvkAdvanceResponse struct {
	Ok             bool   `json:"ok"`             //KvK 阶段推进是否成功
	Phase          int32  `json:"phase"`          //推进后的当前 KvK 阶段编号
	PhaseEndTimeMs int64  `json:"phaseEndTimeMs"` //当前阶段截止逻辑时间戳（毫秒）
	Message        string `json:"message"`        //阶段切换提示信息
}
