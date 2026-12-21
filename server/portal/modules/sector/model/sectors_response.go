package model

/*
Portal 选服列表接口响应载荷
*/
type SectorsResponse struct {
	Account      string               `json:"account"`      //玩家登录账号名
	ServerTimeMs int64                `json:"serverTimeMs"` //服务器当前权威逻辑时钟时间戳（毫秒）
	ClusterReady bool                 `json:"clusterReady"` //集群核心节点是否均已健康在线
	Sectors      []SectorItemResponse `json:"sectors"`      //Portal 返回的可选区服清单
}
