package model

/*
Portal GM 逻辑时钟推进接口响应载荷
*/
type GmClockAdvanceResponse struct {
	Ok           bool  `json:"ok"`           //逻辑时钟调整是否成功
	OffsetMs     int64 `json:"offsetMs"`     //调整后的全局逻辑时钟偏移量（毫秒）
	ServerTimeMs int64 `json:"serverTimeMs"` //调整后的服务器权威逻辑时间戳（毫秒）
}
