package model

import "simplegoactor/server/common/etcd"

/*
Portal GM 集群状态总览接口响应载荷
*/
type GmClusterStatusResponse struct {
	ServerTimeMs int64            `json:"serverTimeMs"` //当前服务器逻辑时间戳（毫秒）
	OffsetMs     int64            `json:"offsetMs"`     //当前全局逻辑时钟偏移量（毫秒）
	Games        []GmGameNodeStat `json:"games"`        //健康在线的游戏服节点及实时负载列表
	Alliances    []etcd.NodeInfo  `json:"alliances"`    //健康在线的独立联盟服节点列表
	Centers      []etcd.NodeInfo  `json:"centers"`      //健康在线的跨服中心服节点列表
	Kvk          *GmKvkStatusInfo `json:"kvk"`          //当前 KvK 赛季运行摘要（中心服不可达时为空）
}
