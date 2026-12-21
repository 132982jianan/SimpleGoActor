package rpc

import (
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"simplegoactor/server/common/di"
	"simplegoactor/server/common/etcd"
)

/*
集群节点类型与节点 ID 组成的 gRPC 连接索引键
*/
type nodeConnKey struct {
	kind      etcd.NodeKind //节点类型标识
	routingID int32         //用于选服或跨服一致性路由的逻辑节点号
}

/*
受管节点元信息与复用 gRPC 长连接封装
*/
type managedNodeConn struct {
	nodeInfo etcd.NodeInfo    //节点服务发现元数据快照
	grpcConn *grpc.ClientConn //复用的 gRPC 客户端底层 TCP 长连接
}

/*
订阅 etcd 节点实例列表并维护 gRPC 长连接池 对于 game 节点，使用业务服号 ServerID（1/2/1001）作为连接路由键，支持按 serverId 精准跨服通讯。
*/
type NodeSubscriber struct {
	etcdService *etcd.EtcdService `inject:""` //访问 etcd 客户端进行服务健康注册与节点变更监听
	watchKinds  []etcd.NodeKind   //当前订阅监听的集群节点类型集合

	mu                sync.RWMutex                      //保护内部并发结构读写的互斥锁或读写锁
	nodeKey2ConnMap   map[nodeConnKey]*managedNodeConn  //节点连接键到受管 gRPC 长连接的缓存映射
	kind2NodeListMap  map[etcd.NodeKind][]etcd.NodeInfo //按节点类型分组的健康在线节点缓存列表
	roundRobinCounter atomic.Uint64                     //同类型节点轮询负载均衡原子计数器
	stopCh            chan struct{}                     //通知后台常驻协程优雅退出的关闭信号通道
}

/*
功能: Name 返回服务名称
*/
func (nodeSubscriber *NodeSubscriber) Name() string {
	return "NodeSubscriber"
}

/*
功能: Order 返回连接池订阅器启动优先级（在 Etcd 之后启动、在 Cluster 之后关闭）
*/
func (nodeSubscriber *NodeSubscriber) Order() int {
	return di.OrderSubscriber
}

/*
功能: Init 初始化本地连接映射与默认监听节点类型列表（game / alliance / center）
*/
func (nodeSubscriber *NodeSubscriber) Init() error {
	if len(nodeSubscriber.watchKinds) == 0 {
		nodeSubscriber.watchKinds = []etcd.NodeKind{
			etcd.NodeKindGame,
			etcd.NodeKindAlliance,
			etcd.NodeKindCenter,
		}
	}
	nodeSubscriber.nodeKey2ConnMap = make(map[nodeConnKey]*managedNodeConn)
	nodeSubscriber.kind2NodeListMap = make(map[etcd.NodeKind][]etcd.NodeInfo)
	nodeSubscriber.stopCh = make(chan struct{})
	return nil
}

/*
功能: Start 拉取初始节点快照、注册 etcd Watch 并启动周期补偿刷新
*/
func (nodeSubscriber *NodeSubscriber) Start() error {
	for _, watchKind := range nodeSubscriber.watchKinds {
		targetKind := watchKind
		if nodes, err := nodeSubscriber.etcdService.SelectHealthyNodes(targetKind); err == nil {
			nodeSubscriber.reconcileKind(targetKind, nodes)
		}
		if err := nodeSubscriber.etcdService.WatchKind(targetKind, func(nodes []etcd.NodeInfo) {
			nodeSubscriber.reconcileKind(targetKind, nodes)
		}); err != nil {
			slog.Warn("watch etcd kind failed, will rely on periodic sync", "kind", targetKind, "error", err)
		}
	}

	go nodeSubscriber.periodicSyncLoop()
	return nil
}

/*
功能: Stop 停止补偿刷新并关闭连接池中所有 gRPC 连接
*/
func (nodeSubscriber *NodeSubscriber) Stop() error {
	select {
	case <-nodeSubscriber.stopCh:
	default:
		close(nodeSubscriber.stopCh)
	}

	nodeSubscriber.mu.Lock()
	connsToClose := make([]*grpc.ClientConn, 0, len(nodeSubscriber.nodeKey2ConnMap))
	for _, managedConn := range nodeSubscriber.nodeKey2ConnMap {
		connsToClose = append(connsToClose, managedConn.grpcConn)
	}
	nodeSubscriber.nodeKey2ConnMap = make(map[nodeConnKey]*managedNodeConn)
	nodeSubscriber.kind2NodeListMap = make(map[etcd.NodeKind][]etcd.NodeInfo)
	nodeSubscriber.mu.Unlock()

	for _, grpcConn := range connsToClose {
		_ = grpcConn.Close()
	}
	return nil
}

/*
功能: periodicSyncLoop 后台定时同步全量 etcd 健康节点清单以防 Watch 偶发漏事件
*/
func (nodeSubscriber *NodeSubscriber) periodicSyncLoop() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-nodeSubscriber.stopCh:
			return
		case <-ticker.C:
			for _, watchKind := range nodeSubscriber.watchKinds {
				nodes, err := nodeSubscriber.etcdService.SelectHealthyNodes(watchKind)
				if err == nil {
					nodeSubscriber.reconcileKind(watchKind, nodes)
				}
			}
		}
	}
}

/*
功能: reconcileKind 根据 etcd 最新快照增量刷新指定节点类型的本地健康连接池
*/
func (nodeSubscriber *NodeSubscriber) reconcileKind(nodeKind etcd.NodeKind, nodes []etcd.NodeInfo) {
	desiredByKey := make(map[nodeConnKey]etcd.NodeInfo, len(nodes))
	for _, nodeInfo := range nodes {
		desiredByKey[nodeConnKey{kind: nodeKind, routingID: nodeInfo.RoutingID()}] = nodeInfo
	}

	var staleConns []*grpc.ClientConn

	nodeSubscriber.mu.Lock()
	for connKey, existingConn := range nodeSubscriber.nodeKey2ConnMap {
		if connKey.kind != nodeKind {
			continue
		}
		desiredNode, stillAlive := desiredByKey[connKey]
		if !stillAlive || !isSameEndpoint(existingConn.nodeInfo, desiredNode) {
			staleConns = append(staleConns, existingConn.grpcConn)
			delete(nodeSubscriber.nodeKey2ConnMap, connKey)
		}
	}

	for connKey, desiredNode := range desiredByKey {
		if _, exists := nodeSubscriber.nodeKey2ConnMap[connKey]; exists {
			continue
		}
		targetAddr := fmt.Sprintf("%s:%d", desiredNode.PrivateIP, desiredNode.PrivateRPCPort)
		grpcConn, err := grpc.NewClient(targetAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			slog.Error("create grpc client failed", "kind", nodeKind, "routingId", desiredNode.RoutingID(), "addr", targetAddr, "error", err)
			continue
		}
		nodeSubscriber.nodeKey2ConnMap[connKey] = &managedNodeConn{
			nodeInfo: desiredNode,
			grpcConn: grpcConn,
		}
		slog.Info("grpc connection ready", "kind", nodeKind, "routingId", desiredNode.RoutingID(), "addr", targetAddr)
	}

	sortedNodes := make([]etcd.NodeInfo, 0, len(nodes))
	sortedNodes = append(sortedNodes, nodes...)
	sort.Slice(sortedNodes, func(leftIndex, rightIndex int) bool {
		return sortedNodes[leftIndex].RoutingID() < sortedNodes[rightIndex].RoutingID()
	})
	nodeSubscriber.kind2NodeListMap[nodeKind] = sortedNodes
	nodeSubscriber.mu.Unlock()

	for _, oldConn := range staleConns {
		_ = oldConn.Close()
	}
}

/*
功能: isSameEndpoint 比较两个集群节点信息的 RPC 地址与端口是否一致
*/
func isSameEndpoint(firstNode etcd.NodeInfo, secondNode etcd.NodeInfo) bool {
	return firstNode.PrivateIP == secondNode.PrivateIP &&
		firstNode.PrivateRPCPort == secondNode.PrivateRPCPort &&
		firstNode.StartInstant == secondNode.StartInstant
}

/*
功能: GetConn 获取指定节点类型与路由 ID（game 为 serverId）的 gRPC 连接
*/
func (nodeSubscriber *NodeSubscriber) GetConn(nodeKind etcd.NodeKind, routingID int32) (*grpc.ClientConn, error) {
	connKey := nodeConnKey{kind: nodeKind, routingID: routingID}
	nodeSubscriber.mu.RLock()
	managedConn, exists := nodeSubscriber.nodeKey2ConnMap[connKey]
	nodeSubscriber.mu.RUnlock()
	if exists && managedConn.grpcConn != nil {
		return managedConn.grpcConn, nil
	}
	return nil, fmt.Errorf("no active grpc connection for %s-%d", nodeKind, routingID)
}

/*
功能: GetNodeInfo 查询指定节点类型与路由 ID 的健康节点元数据
*/
func (nodeSubscriber *NodeSubscriber) GetNodeInfo(nodeKind etcd.NodeKind, routingID int32) (etcd.NodeInfo, bool) {
	connKey := nodeConnKey{kind: nodeKind, routingID: routingID}
	nodeSubscriber.mu.RLock()
	managedConn, exists := nodeSubscriber.nodeKey2ConnMap[connKey]
	nodeSubscriber.mu.RUnlock()
	if !exists || managedConn == nil {
		return etcd.NodeInfo{}, false
	}
	return managedConn.nodeInfo, true
}

/*
功能: PickConn 轮询选取指定类型的一个健康节点及其 gRPC 连接
*/
func (nodeSubscriber *NodeSubscriber) PickConn(nodeKind etcd.NodeKind) (etcd.NodeInfo, *grpc.ClientConn, error) {
	nodeSubscriber.mu.RLock()
	nodes := nodeSubscriber.kind2NodeListMap[nodeKind]
	if len(nodes) == 0 {
		nodeSubscriber.mu.RUnlock()
		return etcd.NodeInfo{}, nil, fmt.Errorf("no healthy %s node available", nodeKind)
	}
	nextIndex := nodeSubscriber.roundRobinCounter.Add(1) - 1
	chosenNode := nodes[nextIndex%uint64(len(nodes))]
	managedConn := nodeSubscriber.nodeKey2ConnMap[nodeConnKey{kind: nodeKind, routingID: chosenNode.RoutingID()}]
	nodeSubscriber.mu.RUnlock()

	if managedConn == nil || managedConn.grpcConn == nil {
		return etcd.NodeInfo{}, nil, fmt.Errorf("grpc connection missing for %s-%d", nodeKind, chosenNode.RoutingID())
	}
	return chosenNode, managedConn.grpcConn, nil
}

/*
功能: ListHealthyNodes 返回本地缓存的指定类型健康节点快照
*/
func (nodeSubscriber *NodeSubscriber) ListHealthyNodes(nodeKind etcd.NodeKind) []etcd.NodeInfo {
	nodeSubscriber.mu.RLock()
	defer nodeSubscriber.mu.RUnlock()
	nodes := nodeSubscriber.kind2NodeListMap[nodeKind]
	copiedNodes := make([]etcd.NodeInfo, len(nodes))
	copy(copiedNodes, nodes)
	return copiedNodes
}

/*
功能: PickHealthyNodeInfo 轮询选取指定类型的健康节点元数据
*/
func (nodeSubscriber *NodeSubscriber) PickHealthyNodeInfo(nodeKind etcd.NodeKind) (etcd.NodeInfo, error) {
	nodeSubscriber.mu.RLock()
	defer nodeSubscriber.mu.RUnlock()
	nodes := nodeSubscriber.kind2NodeListMap[nodeKind]
	if len(nodes) == 0 {
		return etcd.NodeInfo{}, fmt.Errorf("no healthy %s node available", nodeKind)
	}
	nextIndex := nodeSubscriber.roundRobinCounter.Add(1) - 1
	return nodes[nextIndex%uint64(len(nodes))], nil
}
