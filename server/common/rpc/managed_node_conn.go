package rpc

import (
	"google.golang.org/grpc"

	"simplegoactor/server/common/etcd"
)

/*
受管节点元信息与复用 gRPC 长连接封装
*/
type managedNodeConn struct {
	nodeInfo etcd.NodeInfo    //节点服务发现元数据快照
	grpcConn *grpc.ClientConn //复用的 gRPC 客户端底层 TCP 长连接
}
