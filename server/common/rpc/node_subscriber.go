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

type nodeConnKey struct {
	kind   etcd.NodeKind
	nodeID int32
}

type managedNodeConn struct {
	nodeInfo etcd.NodeInfo
	grpcConn *grpc.ClientConn
}

// NodeSubscriber 订阅 etcd 节点实例列表并维护 gRPC 长连接池
// 若节点的 privateIp、privateRpcPort 与 startInstant 均未变化则复用已有连接；
// 节点重启（startInstant 变化）或地址变更时自动重建连接，节点下线时关闭旧连接。
type NodeSubscriber struct {
	etcdService *etcd.EtcdService `inject:""`
	watchKinds  []etcd.NodeKind

	mu                sync.RWMutex
	nodeKey2ConnMap   map[nodeConnKey]*managedNodeConn
	kind2NodeListMap  map[etcd.NodeKind][]etcd.NodeInfo
	roundRobinCounter atomic.Uint64
	stopCh            chan struct{}
}

// Name 返回服务名称
func (nodeSubscriber *NodeSubscriber) Name() string {
	return "NodeSubscriber"
}

// Order 返回连接池订阅器启动优先级（在 Etcd 之后启动、在 Cluster 之后关闭）
func (nodeSubscriber *NodeSubscriber) Order() int {
	return di.OrderSubscriber
}

// Init 初始化本地连接映射与默认监听节点类型列表
func (nodeSubscriber *NodeSubscriber) Init() error {
	if len(nodeSubscriber.watchKinds) == 0 {
		nodeSubscriber.watchKinds = []etcd.NodeKind{
			etcd.NodeKindGame,
			etcd.NodeKindCenter,
			etcd.NodeKindRoom,
		}
	}
	nodeSubscriber.nodeKey2ConnMap = make(map[nodeConnKey]*managedNodeConn)
	nodeSubscriber.kind2NodeListMap = make(map[etcd.NodeKind][]etcd.NodeInfo)
	nodeSubscriber.stopCh = make(chan struct{})
	return nil
}

// Start 拉取初始节点快照、注册 etcd Watch 并启动周期补偿刷新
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

// Stop 停止补偿刷新并关闭连接池中所有 gRPC 连接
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

func (nodeSubscriber *NodeSubscriber) reconcileKind(nodeKind etcd.NodeKind, nodes []etcd.NodeInfo) {
	desiredByKey := make(map[nodeConnKey]etcd.NodeInfo, len(nodes))
	for _, nodeInfo := range nodes {
		desiredByKey[nodeConnKey{kind: nodeKind, nodeID: nodeInfo.NodeID}] = nodeInfo
	}

	var staleConns []*grpc.ClientConn

	nodeSubscriber.mu.Lock()
	// 关闭下线节点或地址/启动时间已变更的旧连接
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

	// 为新增或重启后的节点建立连接
	for connKey, desiredNode := range desiredByKey {
		if _, exists := nodeSubscriber.nodeKey2ConnMap[connKey]; exists {
			continue
		}
		targetAddr := fmt.Sprintf("%s:%d", desiredNode.PrivateIP, desiredNode.PrivateRPCPort)
		grpcConn, err := grpc.NewClient(targetAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			slog.Error("create grpc client failed", "kind", nodeKind, "nodeId", desiredNode.NodeID, "addr", targetAddr, "error", err)
			continue
		}
		nodeSubscriber.nodeKey2ConnMap[connKey] = &managedNodeConn{
			nodeInfo: desiredNode,
			grpcConn: grpcConn,
		}
		slog.Info("grpc connection ready", "kind", nodeKind, "nodeId", desiredNode.NodeID, "addr", targetAddr)
	}

	sortedNodes := make([]etcd.NodeInfo, 0, len(nodes))
	sortedNodes = append(sortedNodes, nodes...)
	sort.Slice(sortedNodes, func(leftIndex, rightIndex int) bool {
		return sortedNodes[leftIndex].NodeID < sortedNodes[rightIndex].NodeID
	})
	nodeSubscriber.kind2NodeListMap[nodeKind] = sortedNodes
	nodeSubscriber.mu.Unlock()

	for _, oldConn := range staleConns {
		_ = oldConn.Close()
	}
}

func isSameEndpoint(firstNode etcd.NodeInfo, secondNode etcd.NodeInfo) bool {
	return firstNode.PrivateIP == secondNode.PrivateIP &&
		firstNode.PrivateRPCPort == secondNode.PrivateRPCPort &&
		firstNode.StartInstant == secondNode.StartInstant
}

// GetConn 获取指定节点类型与节点 ID 的 gRPC 连接
func (nodeSubscriber *NodeSubscriber) GetConn(nodeKind etcd.NodeKind, nodeID int32) (*grpc.ClientConn, error) {
	connKey := nodeConnKey{kind: nodeKind, nodeID: nodeID}
	nodeSubscriber.mu.RLock()
	managedConn, exists := nodeSubscriber.nodeKey2ConnMap[connKey]
	nodeSubscriber.mu.RUnlock()
	if exists && managedConn.grpcConn != nil {
		return managedConn.grpcConn, nil
	}
	return nil, fmt.Errorf("no active grpc connection for %s-%d", nodeKind, nodeID)
}

// PickConn 轮询选取指定类型的一个健康节点及其 gRPC 连接
func (nodeSubscriber *NodeSubscriber) PickConn(nodeKind etcd.NodeKind) (etcd.NodeInfo, *grpc.ClientConn, error) {
	nodeSubscriber.mu.RLock()
	nodes := nodeSubscriber.kind2NodeListMap[nodeKind]
	if len(nodes) == 0 {
		nodeSubscriber.mu.RUnlock()
		return etcd.NodeInfo{}, nil, fmt.Errorf("no healthy %s node available", nodeKind)
	}
	nextIndex := nodeSubscriber.roundRobinCounter.Add(1) - 1
	chosenNode := nodes[nextIndex%uint64(len(nodes))]
	managedConn := nodeSubscriber.nodeKey2ConnMap[nodeConnKey{kind: nodeKind, nodeID: chosenNode.NodeID}]
	nodeSubscriber.mu.RUnlock()

	if managedConn == nil || managedConn.grpcConn == nil {
		return etcd.NodeInfo{}, nil, fmt.Errorf("grpc connection missing for %s-%d", nodeKind, chosenNode.NodeID)
	}
	return chosenNode, managedConn.grpcConn, nil
}

// ListHealthyNodes 返回本地缓存的指定类型健康节点快照
func (nodeSubscriber *NodeSubscriber) ListHealthyNodes(nodeKind etcd.NodeKind) []etcd.NodeInfo {
	nodeSubscriber.mu.RLock()
	defer nodeSubscriber.mu.RUnlock()
	nodes := nodeSubscriber.kind2NodeListMap[nodeKind]
	copiedNodes := make([]etcd.NodeInfo, len(nodes))
	copy(copiedNodes, nodes)
	return copiedNodes
}

// PickHealthyNodeInfo 轮询选取指定类型的健康节点元数据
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
