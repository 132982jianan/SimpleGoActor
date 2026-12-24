package rpc

import (
	"context"
	"fmt"
	"sync/atomic"

	"google.golang.org/grpc"

	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/proto/rpcpb"
)

var defaultClusterRef atomic.Pointer[Cluster]

/*
功能: setDefaultCluster 设置全局默认跨进程 RPC Cluster 单例引用
*/
func setDefaultCluster(cluster *Cluster) {
	defaultClusterRef.Store(cluster)
}

/*
功能: defaultCluster 获取全局默认跨进程 RPC Cluster 单例实例
*/
func defaultCluster() *Cluster {
	cluster := defaultClusterRef.Load()
	if cluster == nil {
		panic("rpc cluster not initialized: ensure Cluster.Init() has run via di.Container")
	}
	return cluster
}

/*
功能: HasDefaultCluster 返回全局 Cluster 门面是否已初始化（便于纯单元测试判断）
*/
func HasDefaultCluster() bool {
	return defaultClusterRef.Load() != nil
}

/*
功能: ListHealthyNodes 返回指定节点类型当前健康在线节点列表
*/
func ListHealthyNodes(nodeKind etcd.NodeKind) []etcd.NodeInfo {
	cluster := defaultClusterRef.Load()
	if cluster == nil || cluster.nodeSubscriber == nil {
		return nil
	}
	return cluster.nodeSubscriber.ListHealthyNodes(nodeKind)
}

/*
功能: GetHealthyGameNode 按业务服号 serverId 查询健康 Game 节点元数据
*/
func GetHealthyGameNode(serverID int32) (etcd.NodeInfo, bool) {
	cluster := defaultClusterRef.Load()
	if cluster == nil || cluster.nodeSubscriber == nil {
		return etcd.NodeInfo{}, false
	}
	return cluster.nodeSubscriber.GetNodeInfo(etcd.NodeKindGame, serverID)
}

/*
功能: PickAllianceNodeID 按固定 2^n 分片槽位与 etcd 热备覆写表解析目标联盟服节点 ID（对齐 LF，单节点宕机不触发漂移）
*/
func PickAllianceNodeID(sectorID int32) (int32, error) {
	cluster := defaultClusterRef.Load()
	if cluster == nil || cluster.nodeSubscriber == nil {
		return 0, fmt.Errorf("rpc cluster not initialized")
	}
	return cluster.nodeSubscriber.ResolveAllianceNodeID(sectorID)
}

/*
功能: GetAllianceRoutingSnapshot 返回当前联盟服固定分片槽位与热备覆写路由表快照
*/
func GetAllianceRoutingSnapshot() AllianceRoutingSnapshot {
	cluster := defaultClusterRef.Load()
	if cluster == nil || cluster.nodeSubscriber == nil {
		return NewAllianceRouter(DefaultAllianceShardCount).Snapshot()
	}
	return cluster.nodeSubscriber.GetAllianceRoutingSnapshot()
}

/*
功能: UpdateAllianceReplaceSpec 更新持久化至 etcd 的联盟服热备覆写路由表并立即同步本地路由
*/
func UpdateAllianceReplaceSpec(rawSpec string) (AllianceRoutingSnapshot, error) {
	cluster := defaultClusterRef.Load()
	if cluster == nil || cluster.nodeSubscriber == nil {
		return AllianceRoutingSnapshot{}, fmt.Errorf("rpc cluster not initialized")
	}
	return cluster.nodeSubscriber.UpdateAllianceReplaceSpec(rawSpec)
}

// ==================== 强类型节点快捷调用（零 ctx、零闭包、零业务耦合） ====================

/*
功能: CallGame 向指定业务服号 serverId 的 Game 节点发起同步 gRPC 调用
*/
func CallGame[Req any, Resp any](
	serverID int32,
	method func(rpcpb.GameRpcServiceClient, context.Context, Req, ...grpc.CallOption) (Resp, error),
	rpcRequest Req,
) (Resp, error) {
	return CallNode(defaultCluster(), etcd.NodeKindGame, serverID, rpcpb.NewGameRpcServiceClient,
		func(callContext context.Context, gameRpcClient rpcpb.GameRpcServiceClient) (Resp, error) {
			return method(gameRpcClient, callContext, rpcRequest)
		},
	)
}

/*
功能: PostGame 向指定业务服号 serverId 的 Game 节点发起保序异步 fire-and-forget gRPC 投递
*/
func PostGame[Req any, Resp any](
	serverID int32,
	method func(rpcpb.GameRpcServiceClient, context.Context, Req, ...grpc.CallOption) (Resp, error),
	rpcRequest Req,
) {
	if !HasDefaultCluster() {
		return
	}
	PostNode(defaultCluster(), "PostGame", etcd.NodeKindGame, serverID, rpcpb.NewGameRpcServiceClient,
		func(callContext context.Context, gameRpcClient rpcpb.GameRpcServiceClient) error {
			_, err := method(gameRpcClient, callContext, rpcRequest)
			return err
		},
	)
}

/*
功能: BroadcastGames 向全部健康在线 Game 节点（含 1~5服与 1001 KvK）异步广播 gRPC 调用
*/
func BroadcastGames[Req any, Resp any](
	method func(rpcpb.GameRpcServiceClient, context.Context, Req, ...grpc.CallOption) (Resp, error),
	rpcRequest Req,
) {
	for _, gameNode := range ListHealthyNodes(etcd.NodeKindGame) {
		PostGame(gameNode.RoutingID(), method, rpcRequest)
	}
}

/*
功能: CallAlliance 按 sectorID 确定性路由至对应 Alliance 独立联盟服发起同步 gRPC 调用（支持4联盟服负载均衡）
*/
func CallAlliance[Req any, Resp any](
	sectorID int32,
	method func(rpcpb.AllianceRpcServiceClient, context.Context, Req, ...grpc.CallOption) (Resp, error),
	rpcRequest Req,
) (Resp, error) {
	var zeroResponse Resp
	nodeID, err := PickAllianceNodeID(sectorID)
	if err != nil {
		return zeroResponse, err
	}
	return CallNode(defaultCluster(), etcd.NodeKindAlliance, nodeID, rpcpb.NewAllianceRpcServiceClient,
		func(callContext context.Context, allianceRpcClient rpcpb.AllianceRpcServiceClient) (Resp, error) {
			return method(allianceRpcClient, callContext, rpcRequest)
		},
	)
}

/*
功能: PostAlliance 按 sectorID 确定性路由至对应 Alliance 独立联盟服发起保序异步 gRPC 投递
*/
func PostAlliance[Req any, Resp any](
	sectorID int32,
	method func(rpcpb.AllianceRpcServiceClient, context.Context, Req, ...grpc.CallOption) (Resp, error),
	rpcRequest Req,
) {
	if !HasDefaultCluster() {
		return
	}
	nodeID, err := PickAllianceNodeID(sectorID)
	if err != nil {
		return
	}
	PostNode(defaultCluster(), "PostAlliance", etcd.NodeKindAlliance, nodeID, rpcpb.NewAllianceRpcServiceClient,
		func(callContext context.Context, allianceRpcClient rpcpb.AllianceRpcServiceClient) error {
			_, err := method(allianceRpcClient, callContext, rpcRequest)
			return err
		},
	)
}

/*
功能: BroadcastAlliances 向全部健康在线 Alliance 节点（alliance1~alliance4）异步广播 gRPC 调用
*/
func BroadcastAlliances[Req any, Resp any](
	method func(rpcpb.AllianceRpcServiceClient, context.Context, Req, ...grpc.CallOption) (Resp, error),
	rpcRequest Req,
) {
	if !HasDefaultCluster() {
		return
	}
	for _, allianceNode := range ListHealthyNodes(etcd.NodeKindAlliance) {
		PostNode(defaultCluster(), "BroadcastAlliances", etcd.NodeKindAlliance, allianceNode.NodeID, rpcpb.NewAllianceRpcServiceClient,
			func(callContext context.Context, allianceRpcClient rpcpb.AllianceRpcServiceClient) error {
				_, err := method(allianceRpcClient, callContext, rpcRequest)
				return err
			},
		)
	}
}

/*
功能: CallCenter 轮询选取健康 Center 跨服协调服发起同步 gRPC 调用
*/
func CallCenter[Req any, Resp any](
	method func(rpcpb.CenterRpcServiceClient, context.Context, Req, ...grpc.CallOption) (Resp, error),
	rpcRequest Req,
) (Resp, error) {
	return CallAny(defaultCluster(), etcd.NodeKindCenter, rpcpb.NewCenterRpcServiceClient,
		func(callContext context.Context, centerRpcClient rpcpb.CenterRpcServiceClient) (Resp, error) {
			return method(centerRpcClient, callContext, rpcRequest)
		},
	)
}

/*
功能: PostCenter 轮询选取健康 Center 跨服协调服发起异步 fire-and-forget gRPC 投递
*/
func PostCenter[Req any, Resp any](
	method func(rpcpb.CenterRpcServiceClient, context.Context, Req, ...grpc.CallOption) (Resp, error),
	rpcRequest Req,
) {
	if !HasDefaultCluster() {
		return
	}
	PostAny(defaultCluster(), "PostCenter", etcd.NodeKindCenter, rpcpb.NewCenterRpcServiceClient,
		func(callContext context.Context, centerRpcClient rpcpb.CenterRpcServiceClient) error {
			_, err := method(centerRpcClient, callContext, rpcRequest)
			return err
		},
	)
}

/*
功能: CallRuntimeStats 向集群任意指定节点查询 Go 运行态内存、Goroutine 与各 ActorGroup 统计
*/
func CallRuntimeStats(nodeKind etcd.NodeKind, routingID int32) (*rpcpb.NodeGetRuntimeStatsAnswer, error) {
	return CallNode(defaultCluster(), nodeKind, routingID, rpcpb.NewNodeRuntimeRpcServiceClient,
		func(callContext context.Context, runtimeClient rpcpb.NodeRuntimeRpcServiceClient) (*rpcpb.NodeGetRuntimeStatsAnswer, error) {
			return runtimeClient.GetRuntimeStats(callContext, &rpcpb.NodeGetRuntimeStatsAsk{})
		},
	)
}

/*
功能: CallConfigSnapshots 向集群任意指定节点查询已加载与监听的配置中心快照（对标 Nacos 监听查询）
*/
func CallConfigSnapshots(
	nodeKind etcd.NodeKind,
	routingID int32,
	ask *rpcpb.NodeGetConfigSnapshotsAsk,
) (*rpcpb.NodeGetConfigSnapshotsAnswer, error) {
	if ask == nil {
		ask = &rpcpb.NodeGetConfigSnapshotsAsk{}
	}
	return CallNode(defaultCluster(), nodeKind, routingID, rpcpb.NewNodeRuntimeRpcServiceClient,
		func(callContext context.Context, runtimeClient rpcpb.NodeRuntimeRpcServiceClient) (*rpcpb.NodeGetConfigSnapshotsAnswer, error) {
			return runtimeClient.GetConfigSnapshots(callContext, ask)
		},
	)
}

/*
功能: PostAsync 向全局 Cluster 投递异步保序任务
*/
func PostAsync(label string, task func()) {
	if !HasDefaultCluster() {
		go task()
		return
	}
	defaultCluster().PostAsync(label, task)
}
