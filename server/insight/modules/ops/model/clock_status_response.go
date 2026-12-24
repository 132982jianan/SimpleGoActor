package model

/*
全集群分布式逻辑时钟当前状态响应
*/
type ClockStatusResponse struct {
	PhysicalTimeMs int64 `json:"physicalTimeMs"` //当前物理系统时间戳（毫秒）
	ServerTimeMs   int64 `json:"serverTimeMs"`   //当前权威逻辑时间戳（毫秒）
	OffsetMs       int64 `json:"offsetMs"`       //当前累计快进偏移量（毫秒）
}
