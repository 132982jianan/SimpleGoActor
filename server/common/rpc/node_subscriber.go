package rpc

import (
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/etcd"
)

/*
订阅 etcd 节点实例列表、维护 gRPC 长连接池与对齐 LF 的联盟固定槽位路由器
对于 game 节点，使用业务服号 ServerID（1~5/1001）作为连接路由键，支持按 serverId 精准跨服通讯。
*/
type NodeSubscriber struct {
	appConfig   *config.AppConfig `inject:""` //读取联盟服固定分片槽位数（alliance_shard_count）等节点配置
	etcdService *etcd.EtcdService `inject:""` //访问 etcd 客户端进行服务健康注册、节点监听与联盟覆写路由监听
	watchKinds  []etcd.NodeKind   //当前订阅监听的集群节点类型集合

	mu                sync.RWMutex                      //保护内部并发结构读写的互斥锁或读写锁
	nodeKey2ConnMap   map[nodeConnKey]*managedNodeConn  //节点连接键到受管 gRPC 长连接的缓存映射
	kind2NodeListMap  map[etcd.NodeKind][]etcd.NodeInfo //按节点类型分组的健康在线节点缓存列表
	allianceRouter    *AllianceRouter                   //联盟服固定 2^n 槽位与 replace_server 热备路由器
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
			etcd.NodeKindPortal,
			etcd.NodeKindInsight,
		}
	}
	nodeSubscriber.nodeKey2ConnMap = make(map[nodeConnKey]*managedNodeConn)
	nodeSubscriber.kind2NodeListMap = make(map[etcd.NodeKind][]etcd.NodeInfo)
	shardCount := DefaultAllianceShardCount
	if nodeSubscriber.appConfig != nil && nodeSubscriber.appConfig.Node.AllianceShardCount > 0 {
		shardCount = nodeSubscriber.appConfig.Node.AllianceShardCount
	}
	nodeSubscriber.allianceRouter = NewAllianceRouter(shardCount)
	nodeSubscriber.stopCh = make(chan struct{})
	return nil
}

/*
功能: Start 拉取初始节点快照与联盟热备覆写表、注册 etcd Watch 并启动周期补偿刷新
*/
func (nodeSubscriber *NodeSubscriber) Start() error {
	for _, watchKind := range nodeSubscriber.watchKinds {
		targetKind := watchKind
		if nodes, err := nodeSubscriber.etcdService.SelectHealthyNodes(targetKind); err == nil {
			nodeSubscriber.reconcileKind(targetKind, nodes, true)
		}
		if err := nodeSubscriber.etcdService.WatchKind(targetKind, func(nodes []etcd.NodeInfo) {
			nodeSubscriber.reconcileKind(targetKind, nodes, false)
		}); err != nil {
			slog.Warn("watch etcd kind failed, will rely on periodic sync", "kind", targetKind, "error", err)
		}
	}

	// 拉取并监听联盟服热备覆写路由表（对齐 LF replace_server）
	replaceKey := nodeSubscriber.etcdService.AllianceReplaceRoutingKey()
	if rawReplace, err := nodeSubscriber.etcdService.GetValue(replaceKey); err == nil {
		nodeSubscriber.applyAllianceReplaceSpec(rawReplace, true)
	}
	if err := nodeSubscriber.etcdService.WatchKey(replaceKey, func(latestValue string) {
		nodeSubscriber.applyAllianceReplaceSpec(latestValue, false)
	}); err != nil {
		slog.Warn("watch alliance replace routing key failed, will rely on periodic sync", "key", replaceKey, "error", err)
	}

	nodeSubscriber.logDiscoverySummary()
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
					nodeSubscriber.reconcileKind(watchKind, nodes, false)
				}
			}
			replaceKey := nodeSubscriber.etcdService.AllianceReplaceRoutingKey()
			if rawReplace, err := nodeSubscriber.etcdService.GetValue(replaceKey); err == nil {
				nodeSubscriber.applyAllianceReplaceSpec(rawReplace, false)
			}
		}
	}
}

/*
功能: applyAllianceReplaceSpec 应用最新拉取或监听到的联盟热备覆写表达式（仅在首次同步或发生实际变更时打印日志，避免周期刷屏）
*/
func (nodeSubscriber *NodeSubscriber) applyAllianceReplaceSpec(rawSpec string, forceLog bool) {
	if nodeSubscriber.allianceRouter == nil {
		return
	}
	changed, err := nodeSubscriber.allianceRouter.ApplyReplaceSpec(rawSpec)
	if err != nil {
		slog.Warn("apply alliance replace routing spec failed, keeping previous table", "raw", rawSpec, "error", err)
		return
	}
	if !changed && !forceLog {
		return
	}
	snapshot := nodeSubscriber.allianceRouter.Snapshot()
	slog.Info("联盟热备路由表已同步",
		"shardCount", snapshot.ShardCount,
		"replaceSpec", snapshot.ReplaceSpec,
		"slot2Node", formatSlot2NodeMap(snapshot.Slot2Node),
	)
}

/*
功能: logDiscoverySummary 启动时输出当前 etcd 服务发现监听类型与已发现的健康节点清单汇总
*/
func (nodeSubscriber *NodeSubscriber) logDiscoverySummary() {
	kindNames := make([]string, 0, len(nodeSubscriber.watchKinds))
	detailParts := make([]string, 0, len(nodeSubscriber.watchKinds))
	for _, watchKind := range nodeSubscriber.watchKinds {
		kindNames = append(kindNames, string(watchKind))
		healthyNodes := nodeSubscriber.ListHealthyNodes(watchKind)
		nodeLabels := make([]string, 0, len(healthyNodes))
		for _, nodeInfo := range healthyNodes {
			nodeLabels = append(nodeLabels, fmt.Sprintf("%s(%s:%d)", nodeInfo.ProcessName, nodeInfo.PrivateIP, nodeInfo.PrivateRPCPort))
		}
		detailParts = append(detailParts, fmt.Sprintf("%s[%d]=%s", watchKind, len(healthyNodes), strings.Join(nodeLabels, ",")))
	}
	slog.Info("etcd 服务发现启动完成",
		"watchKinds", strings.Join(kindNames, ","),
		"discovered", strings.Join(detailParts, " | "),
	)
}

/*
功能: formatSlot2NodeMap 将联盟分片槽位映射格式化为升序可读字符串
*/
func formatSlot2NodeMap(slot2Node map[int32]int32) string {
	if len(slot2Node) == 0 {
		return "{}"
	}
	slots := make([]int32, 0, len(slot2Node))
	for slot := range slot2Node {
		slots = append(slots, slot)
	}
	sort.Slice(slots, func(leftIndex, rightIndex int) bool {
		return slots[leftIndex] < slots[rightIndex]
	})
	parts := make([]string, 0, len(slots))
	for _, slot := range slots {
		parts = append(parts, fmt.Sprintf("slot%d->alliance%d", slot, slot2Node[slot]))
	}
	return strings.Join(parts, ", ")
}

/*
功能: ResolveAllianceNodeID 按固定 2^n 槽位与 replace_server 覆写表解析目标联盟节点 ID
*/
func (nodeSubscriber *NodeSubscriber) ResolveAllianceNodeID(sectorID int32) (int32, error) {
	if nodeSubscriber.allianceRouter == nil {
		return 0, fmt.Errorf("alliance router is not initialized")
	}
	return nodeSubscriber.allianceRouter.ResolveNodeID(sectorID)
}

/*
功能: GetAllianceRoutingSnapshot 返回当前联盟服固定分片槽位与热备覆写映射快照
*/
func (nodeSubscriber *NodeSubscriber) GetAllianceRoutingSnapshot() AllianceRoutingSnapshot {
	if nodeSubscriber.allianceRouter == nil {
		return AllianceRoutingSnapshot{
			ShardCount: DefaultAllianceShardCount,
			Slot2Node:  make(map[int32]int32),
		}
	}
	return nodeSubscriber.allianceRouter.Snapshot()
}

/*
功能: UpdateAllianceReplaceSpec 校验并向 etcd 持久化新的联盟热备覆写表（空串则删除恢复默认槽位）
*/
func (nodeSubscriber *NodeSubscriber) UpdateAllianceReplaceSpec(rawSpec string) (AllianceRoutingSnapshot, error) {
	if nodeSubscriber.allianceRouter == nil {
		return AllianceRoutingSnapshot{}, fmt.Errorf("alliance router is not initialized")
	}
	shardCount := nodeSubscriber.allianceRouter.ShardCount()
	_, normalized, err := ParseAllianceReplaceSpec(rawSpec, shardCount)
	if err != nil {
		return AllianceRoutingSnapshot{}, err
	}

	if nodeSubscriber.etcdService != nil {
		replaceKey := nodeSubscriber.etcdService.AllianceReplaceRoutingKey()
		if normalized == "" {
			if delErr := nodeSubscriber.etcdService.DeleteKey(replaceKey); delErr != nil {
				return AllianceRoutingSnapshot{}, delErr
			}
		} else {
			if putErr := nodeSubscriber.etcdService.PutValue(replaceKey, normalized); putErr != nil {
				return AllianceRoutingSnapshot{}, putErr
			}
		}
	}
	if _, applyErr := nodeSubscriber.allianceRouter.ApplyReplaceSpec(normalized); applyErr != nil {
		return AllianceRoutingSnapshot{}, applyErr
	}
	return nodeSubscriber.allianceRouter.Snapshot(), nil
}

/*
功能: reconcileKind 根据 etcd 最新快照增量刷新指定节点类型的本地健康连接池（启动初刷仅记 Debug 避免刷屏）
*/
func (nodeSubscriber *NodeSubscriber) reconcileKind(nodeKind etcd.NodeKind, nodes []etcd.NodeInfo, quietInitial bool) {
	desiredByKey := make(map[nodeConnKey]etcd.NodeInfo, len(nodes))
	for _, nodeInfo := range nodes {
		desiredByKey[nodeConnKey{kind: nodeKind, routingID: nodeInfo.RoutingID()}] = nodeInfo
	}

	type removedConnInfo struct {
		nodeInfo etcd.NodeInfo
		grpcConn *grpc.ClientConn
	}
	var staleConns []removedConnInfo

	nodeSubscriber.mu.Lock()
	for connKey, existingConn := range nodeSubscriber.nodeKey2ConnMap {
		if connKey.kind != nodeKind {
			continue
		}
		desiredNode, stillAlive := desiredByKey[connKey]
		if !stillAlive || !isSameEndpoint(existingConn.nodeInfo, desiredNode) {
			staleConns = append(staleConns, removedConnInfo{
				nodeInfo: existingConn.nodeInfo,
				grpcConn: existingConn.grpcConn,
			})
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
			slog.Error("建立节点 gRPC 连接失败", "kind", nodeKind, "process", desiredNode.ProcessName, "routingId", desiredNode.RoutingID(), "addr", targetAddr, "error", err)
			continue
		}
		nodeSubscriber.nodeKey2ConnMap[connKey] = &managedNodeConn{
			nodeInfo: desiredNode,
			grpcConn: grpcConn,
		}
		if quietInitial {
			slog.Debug("建立节点 gRPC 连接", "kind", nodeKind, "process", desiredNode.ProcessName, "routingId", desiredNode.RoutingID(), "addr", targetAddr)
		} else {
			slog.Info("建立节点 gRPC 连接", "kind", nodeKind, "process", desiredNode.ProcessName, "routingId", desiredNode.RoutingID(), "addr", targetAddr)
		}
	}

	sortedNodes := make([]etcd.NodeInfo, 0, len(nodes))
	sortedNodes = append(sortedNodes, nodes...)
	sort.Slice(sortedNodes, func(leftIndex, rightIndex int) bool {
		return sortedNodes[leftIndex].RoutingID() < sortedNodes[rightIndex].RoutingID()
	})
	nodeSubscriber.kind2NodeListMap[nodeKind] = sortedNodes
	nodeSubscriber.mu.Unlock()

	for _, removed := range staleConns {
		slog.Info("移除已下线节点 gRPC 连接",
			"kind", nodeKind,
			"process", removed.nodeInfo.ProcessName,
			"routingId", removed.nodeInfo.RoutingID(),
			"addr", fmt.Sprintf("%s:%d", removed.nodeInfo.PrivateIP, removed.nodeInfo.PrivateRPCPort),
		)
		_ = removed.grpcConn.Close()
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
