package rpc

import "simplegoactor/server/common/etcd"

/*
集群节点类型与节点 ID 组成的 gRPC 连接索引键
*/
type nodeConnKey struct {
	kind      etcd.NodeKind //节点类型标识
	routingID int32         //用于选服或跨服一致性路由的逻辑节点号
}
