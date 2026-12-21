package model

/*
Portal 健康检查接口响应载荷
*/
type HealthResponse struct {
	Status       string `json:"status"`       //Portal 服务健康状态标识
	ClusterReady bool   `json:"clusterReady"` //集群核心节点是否均已健康在线
	ServerTimeMs int64  `json:"serverTimeMs"` //服务器当前权威逻辑时钟时间戳（毫秒）
}
