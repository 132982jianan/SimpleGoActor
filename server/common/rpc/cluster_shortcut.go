package rpc

import (
	"context"
	"sync/atomic"

	"google.golang.org/grpc"

	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/proto/rpcpb"
)

var defaultClusterRef atomic.Pointer[Cluster]

func setDefaultCluster(cluster *Cluster) {
	defaultClusterRef.Store(cluster)
}

func defaultCluster() *Cluster {
	cluster := defaultClusterRef.Load()
	if cluster == nil {
		panic("rpc cluster not initialized: ensure Cluster.Init() has run via di.Container")
	}
	return cluster
}

// ==================== 强类型节点快捷调用（零 ctx、零闭包、零业务耦合） ====================
// 通过 Go 接口方法表达式（如 rpcpb.GomokuRoomRpcServiceClient.PlayerMove）直接传入目标方法与请求体，
// 超时 context 与 gRPC Stub 生命周期完全由框架层统一托管。

// CallGame 向指定 Game 节点发起同步 gRPC 调用
func CallGame[Req any, Resp any](
	gameNodeID int32,
	method func(rpcpb.GameRpcServiceClient, context.Context, Req, ...grpc.CallOption) (Resp, error),
	req Req,
) (Resp, error) {
	return CallNode(defaultCluster(), etcd.NodeKindGame, gameNodeID, rpcpb.NewGameRpcServiceClient,
		func(ctx context.Context, stub rpcpb.GameRpcServiceClient) (Resp, error) {
			return method(stub, ctx, req)
		},
	)
}

// PostGame 向指定 Game 节点发起保序异步 fire-and-forget gRPC 投递
func PostGame[Req any, Resp any](
	gameNodeID int32,
	method func(rpcpb.GameRpcServiceClient, context.Context, Req, ...grpc.CallOption) (Resp, error),
	req Req,
) {
	PostNode(defaultCluster(), "PostGame", etcd.NodeKindGame, gameNodeID, rpcpb.NewGameRpcServiceClient,
		func(ctx context.Context, stub rpcpb.GameRpcServiceClient) error {
			_, err := method(stub, ctx, req)
			return err
		},
	)
}

// CallCenter 轮询选取健康 Center 节点发起同步 gRPC 调用
func CallCenter[Req any, Resp any](
	method func(rpcpb.CenterRpcServiceClient, context.Context, Req, ...grpc.CallOption) (Resp, error),
	req Req,
) (Resp, error) {
	return CallAny(defaultCluster(), etcd.NodeKindCenter, rpcpb.NewCenterRpcServiceClient,
		func(ctx context.Context, stub rpcpb.CenterRpcServiceClient) (Resp, error) {
			return method(stub, ctx, req)
		},
	)
}

// PostCenter 轮询选取健康 Center 节点发起异步 fire-and-forget gRPC 投递
func PostCenter[Req any, Resp any](
	method func(rpcpb.CenterRpcServiceClient, context.Context, Req, ...grpc.CallOption) (Resp, error),
	req Req,
) {
	PostAny(defaultCluster(), "PostCenter", etcd.NodeKindCenter, rpcpb.NewCenterRpcServiceClient,
		func(ctx context.Context, stub rpcpb.CenterRpcServiceClient) error {
			_, err := method(stub, ctx, req)
			return err
		},
	)
}

// CallGomokuRoom 向指定 Room 节点发起同步 gRPC 调用
func CallGomokuRoom[Req any, Resp any](
	roomNodeID int32,
	method func(rpcpb.GomokuRoomRpcServiceClient, context.Context, Req, ...grpc.CallOption) (Resp, error),
	req Req,
) (Resp, error) {
	return CallNode(defaultCluster(), etcd.NodeKindRoom, roomNodeID, rpcpb.NewGomokuRoomRpcServiceClient,
		func(ctx context.Context, stub rpcpb.GomokuRoomRpcServiceClient) (Resp, error) {
			return method(stub, ctx, req)
		},
	)
}

// PostGomokuRoom 向指定 Room 节点发起保序异步 fire-and-forget gRPC 投递
func PostGomokuRoom[Req any, Resp any](
	roomNodeID int32,
	method func(rpcpb.GomokuRoomRpcServiceClient, context.Context, Req, ...grpc.CallOption) (Resp, error),
	req Req,
) {
	PostNode(defaultCluster(), "PostGomokuRoom", etcd.NodeKindRoom, roomNodeID, rpcpb.NewGomokuRoomRpcServiceClient,
		func(ctx context.Context, stub rpcpb.GomokuRoomRpcServiceClient) error {
			_, err := method(stub, ctx, req)
			return err
		},
	)
}

// PickHealthyRoomNode 轮询选取一个健康的 Room 节点元数据
func PickHealthyRoomNode() (etcd.NodeInfo, error) {
	return defaultCluster().PickHealthyNode(etcd.NodeKindRoom)
}

// PostAsync 向全局 Cluster 投递异步保序任务
func PostAsync(label string, task func()) {
	defaultCluster().PostAsync(label, task)
}
