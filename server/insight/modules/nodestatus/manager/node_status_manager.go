package manager

import (
	"fmt"
	"math"
	"sync"

	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/insight/modules/gateway/httputil"
	"simplegoactor/server/insight/modules/nodestatus/model"
)

/*
全集群节点运行态与 Actor 监控聚合管理器
*/
type NodeStatusManager struct{}

/*
功能: HandleListNodes 汇总 etcd 在线的全 5 类节点并并发采集运行态内存、Goroutine、Actor 与大地图指标
*/
func (nodeStatusManager *NodeStatusManager) HandleListNodes() []model.NodeRuntimeItem {
	// 1. 按固定展示顺序汇总 5 类健康在线节点元数据
	orderedKinds := []etcd.NodeKind{
		etcd.NodeKindPortal,
		etcd.NodeKindInsight,
		etcd.NodeKindCenter,
		etcd.NodeKindAlliance,
		etcd.NodeKindGame,
	}
	allNodes := make([]etcd.NodeInfo, 0, 16)
	for _, nodeKind := range orderedKinds {
		allNodes = append(allNodes, rpc.ListHealthyNodes(nodeKind)...)
	}

	// 2. 并发通过 gRPC 采集每个节点的运行态与游戏服大地图指标
	results := make([]model.NodeRuntimeItem, len(allNodes))
	var waitGroup sync.WaitGroup
	for index, nodeInfo := range allNodes {
		waitGroup.Add(1)
		go nodeStatusManager.collectSingleNode(nodeInfo, &results[index], &waitGroup)
	}
	waitGroup.Wait()
	return results
}

/*
功能: collectSingleNode 采集单个节点的通用运行态统计与可选 Game 业务指标
*/
func (nodeStatusManager *NodeStatusManager) collectSingleNode(
	nodeInfo etcd.NodeInfo,
	targetSlot *model.NodeRuntimeItem,
	waitGroup *sync.WaitGroup,
) {
	defer waitGroup.Done()

	publicAddr := ""
	if nodeInfo.PublicWSPort > 0 {
		publicAddr = nodeInfo.PublicWSURL()
	} else if nodeInfo.PublicHTTPPort > 0 {
		publicAddr = fmt.Sprintf("http://%s:%d", nodeInfo.PublicIP, nodeInfo.PublicHTTPPort)
	}

	item := model.NodeRuntimeItem{
		Kind:        string(nodeInfo.Kind),
		NodeID:      nodeInfo.NodeID,
		RoutingID:   nodeInfo.RoutingID(),
		ServerMode:  nodeInfo.ServerMode,
		ProcessName: nodeInfo.ProcessName,
		RPCAddr:     fmt.Sprintf("%s:%d", nodeInfo.PrivateIP, nodeInfo.PrivateRPCPort),
		PublicAddr:  publicAddr,
		Healthy:     false,
	}

	if runtimeStats, err := rpc.CallRuntimeStats(nodeInfo.Kind, nodeInfo.RoutingID()); err == nil && runtimeStats != nil {
		item.Healthy = true
		item.UptimeMs = runtimeStats.GetUptimeMs()
		item.AllocMB = roundTwoDecimals(float64(runtimeStats.GetAllocBytes()) / (1024 * 1024))
		item.SysMB = roundTwoDecimals(float64(runtimeStats.GetSysBytes()) / (1024 * 1024))
		item.Goroutines = runtimeStats.GetGoroutines()
		item.TotalActors = runtimeStats.GetTotalActors()
		item.TotalMailboxDepth = runtimeStats.GetTotalMailboxDepth()
	}

	if nodeInfo.Kind == etcd.NodeKindGame {
		if gameStats, err := rpc.CallGame(nodeInfo.RoutingID(), rpcpb.GameRpcServiceClient.GetNodeStats, &rpcpb.GameGetNodeStatsAsk{}); err == nil && gameStats != nil {
			item.OnlinePlayers = gameStats.GetOnlinePlayers()
			item.MapObjCount = gameStats.GetMapObjCount()
			item.ActiveTroops = gameStats.GetActiveTroops()
			item.ActiveBattles = gameStats.GetActiveBattles()
			item.ActiveRallies = gameStats.GetActiveRallies()
		}
	}

	*targetSlot = item
}

/*
功能: HandleGetNodeActors 查询指定节点的 ActorGroup 分组明细（实例数、邮箱深度与消息耗时）
*/
func (nodeStatusManager *NodeStatusManager) HandleGetNodeActors(rawKind string, routingID int32) (*model.NodeActorsResponse, error) {
	// 1. 解析节点类型与路由 ID 并通过 gRPC 采集运行态快照
	nodeKind, err := etcd.ParseNodeKind(rawKind)
	if err != nil {
		return nil, httputil.BadRequest(err.Error())
	}
	if routingID <= 0 {
		return nil, httputil.BadRequest("routingId 必须为正整数")
	}
	runtimeStats, err := rpc.CallRuntimeStats(nodeKind, routingID)
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("获取节点 %s-%d Actor 统计失败: %v", nodeKind, routingID, err))
	}

	// 2. 转换微秒耗时为保留两位的毫秒指标返回
	groups := make([]model.ActorGroupStatItem, 0, len(runtimeStats.GetActorGroups()))
	for _, groupStat := range runtimeStats.GetActorGroups() {
		var avgCostMs float64
		if groupStat.GetProcessedCount() > 0 {
			avgCostMs = roundTwoDecimals(float64(groupStat.GetTotalCostUs()) / float64(groupStat.GetProcessedCount()) / 1000.0)
		}
		groups = append(groups, model.ActorGroupStatItem{
			ActorType:      groupStat.GetActorType(),
			ActiveCount:    groupStat.GetActiveCount(),
			MailboxDepth:   groupStat.GetMailboxDepth(),
			ProcessedCount: groupStat.GetProcessedCount(),
			AvgCostMs:      avgCostMs,
			MaxCostMs:      roundTwoDecimals(float64(groupStat.GetMaxCostUs()) / 1000.0),
		})
	}

	return &model.NodeActorsResponse{
		Kind:              string(nodeKind),
		RoutingID:         routingID,
		UptimeMs:          runtimeStats.GetUptimeMs(),
		AllocMB:           roundTwoDecimals(float64(runtimeStats.GetAllocBytes()) / (1024 * 1024)),
		Goroutines:        runtimeStats.GetGoroutines(),
		TotalActors:       runtimeStats.GetTotalActors(),
		TotalMailboxDepth: runtimeStats.GetTotalMailboxDepth(),
		ActorGroups:       groups,
	}, nil
}

/*
功能: roundTwoDecimals 将浮点数四舍五入保留两位小数
*/
func roundTwoDecimals(value float64) float64 {
	return math.Round(value*100) / 100
}
