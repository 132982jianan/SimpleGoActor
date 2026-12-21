package model

/*
Portal 账号登录校验接口响应载荷
*/
type AccountLoginResponse struct {
	Ok           bool   `json:"ok"`           //账号登录校验是否成功
	Account      string `json:"account"`      //已确认登录的账号名
	ServerTimeMs int64  `json:"serverTimeMs"` //服务器当前权威逻辑时钟时间戳（毫秒）
	ClusterReady bool   `json:"clusterReady"` //集群核心节点是否均已健康在线
}
