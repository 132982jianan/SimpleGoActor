package model

import (
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/rpc"
)

/*
联盟服固定槽位路由表与在线联盟节点总览响应
*/
type AllianceRoutingResponse struct {
	Routing     rpc.AllianceRoutingSnapshot `json:"routing"`     //当前固定 2^n 槽位与 replace_server 覆写快照
	OnlineNodes []etcd.NodeInfo             `json:"onlineNodes"` //当前 etcd 健康在线的联盟节点列表
}
