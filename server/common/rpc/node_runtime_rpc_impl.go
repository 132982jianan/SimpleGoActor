package rpc

import (
	"context"
	"runtime"
	"time"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
全集群通用节点运行时状态与 Actor 监控 gRPC 服务实现（5 类节点自动挂载）
*/
type NodeRuntimeRpcImpl struct {
	rpcpb.UnimplementedNodeRuntimeRpcServiceServer                     //gRPC 生成的默认未实现通用节点监控服务基类
	appConfig                                      *config.AppConfig   //当前节点身份与服号配置
	actorManager                                   *actor.ActorManager //当前节点 Actor 调度核心（采集各 ActorGroup 实时指标）
	startTimeMs                                    int64               //当前进程启动时间戳（毫秒）
}

/*
功能: NewNodeRuntimeRpcImpl 构造通用节点运行态监控 gRPC 服务实例
*/
func NewNodeRuntimeRpcImpl(appConfig *config.AppConfig, actorManager *actor.ActorManager) *NodeRuntimeRpcImpl {
	return &NodeRuntimeRpcImpl{
		appConfig:    appConfig,
		actorManager: actorManager,
		startTimeMs:  time.Now().UnixMilli(),
	}
}

/*
功能: GetRuntimeStats 采集当前进程的堆内存、Goroutine 数量与全部 ActorGroup 运行统计快照
*/
func (nodeRuntimeRpcImpl *NodeRuntimeRpcImpl) GetRuntimeStats(_ context.Context, _ *rpcpb.NodeGetRuntimeStatsAsk) (*rpcpb.NodeGetRuntimeStatsAnswer, error) {
	// 1. 采集 Go 运行时堆内存与活跃 Goroutine 数量
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	// 2. 汇总当前节点各 ActorGroup 的存活实例数、邮箱积压与消息处理耗时
	groupSnapshots := nodeRuntimeRpcImpl.actorManager.SnapshotGroupStats()
	pbGroups := make([]*rpcpb.ActorGroupRuntimeStat, 0, len(groupSnapshots))
	var totalActors int32
	var totalMailboxDepth int64
	for _, groupStat := range groupSnapshots {
		totalActors += groupStat.ActiveCount
		totalMailboxDepth += groupStat.MailboxDepth
		pbGroups = append(pbGroups, &rpcpb.ActorGroupRuntimeStat{
			ActorType:      groupStat.ActorType,
			ActiveCount:    groupStat.ActiveCount,
			MailboxDepth:   groupStat.MailboxDepth,
			ProcessedCount: groupStat.ProcessedCount,
			TotalCostUs:    groupStat.TotalCostUs,
			MaxCostUs:      groupStat.MaxCostUs,
		})
	}

	// 3. 组装并返回通用节点运行态监控应答
	nowMillis := time.Now().UnixMilli()
	return &rpcpb.NodeGetRuntimeStatsAnswer{
		NodeKind:          nodeRuntimeRpcImpl.appConfig.Node.Kind,
		NodeId:            nodeRuntimeRpcImpl.appConfig.Node.ID,
		ServerId:          nodeRuntimeRpcImpl.appConfig.Node.EffectiveServerID(),
		ServerMode:        nodeRuntimeRpcImpl.appConfig.Node.ServerMode,
		StartTimeMs:       nodeRuntimeRpcImpl.startTimeMs,
		UptimeMs:          nowMillis - nodeRuntimeRpcImpl.startTimeMs,
		AllocBytes:        memStats.Alloc,
		SysBytes:          memStats.Sys,
		Goroutines:        int32(runtime.NumGoroutine()),
		TotalActors:       totalActors,
		TotalMailboxDepth: totalMailboxDepth,
		ActorGroups:       pbGroups,
	}, nil
}
