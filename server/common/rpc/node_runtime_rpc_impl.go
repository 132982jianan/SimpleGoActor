package rpc

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"time"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/config"
	"simplegoactor/server/common/configcenter"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/proto/rpcpb"
)

/*
全集群通用节点运行时状态、Actor 监控与配置中心快照查询 gRPC 服务实现（5 类节点自动挂载）
*/
type NodeRuntimeRpcImpl struct {
	rpcpb.UnimplementedNodeRuntimeRpcServiceServer                                   //gRPC 生成的默认未实现通用节点监控服务基类
	appConfig                                      *config.AppConfig                 //当前节点身份与服号配置
	actorManager                                   *actor.ActorManager               //当前节点 Actor 调度核心（采集各 ActorGroup 实时指标）
	configCenterService                            *configcenter.ConfigCenterService //当前节点配置中心服务（采集实时生效配置快照与 MD5）
	startTimeMs                                    int64                             //当前进程启动时间戳（毫秒）
}

/*
功能: NewNodeRuntimeRpcImpl 构造通用节点运行态与配置快照监控 gRPC 服务实例
*/
func NewNodeRuntimeRpcImpl(
	appConfig *config.AppConfig,
	actorManager *actor.ActorManager,
	configCenterService *configcenter.ConfigCenterService,
) *NodeRuntimeRpcImpl {
	return &NodeRuntimeRpcImpl{
		appConfig:           appConfig,
		actorManager:        actorManager,
		configCenterService: configCenterService,
		startTimeMs:         time.Now().UnixMilli(),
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

/*
功能: GetConfigSnapshots 查询当前节点所有已加载与监听的配置中心快照（支持按命名空间/分组/DataID 过滤）
*/
func (nodeRuntimeRpcImpl *NodeRuntimeRpcImpl) GetConfigSnapshots(
	_ context.Context,
	ask *rpcpb.NodeGetConfigSnapshotsAsk,
) (*rpcpb.NodeGetConfigSnapshotsAnswer, error) {
	// 1. 组装节点基础身份与配置中心归属信息
	serverID := nodeRuntimeRpcImpl.appConfig.Node.EffectiveServerID()
	processName := fmt.Sprintf("%s-%d", nodeRuntimeRpcImpl.appConfig.Node.Kind, serverID)
	if nodeRuntimeRpcImpl.appConfig.Node.Kind == string(etcd.NodeKindGame) {
		processName = fmt.Sprintf("game-%d", serverID)
	}

	answer := &rpcpb.NodeGetConfigSnapshotsAnswer{
		NodeKind:    nodeRuntimeRpcImpl.appConfig.Node.Kind,
		NodeId:      nodeRuntimeRpcImpl.appConfig.Node.ID,
		ServerId:    serverID,
		ProcessName: processName,
	}
	if nodeRuntimeRpcImpl.configCenterService == nil {
		return answer, nil
	}
	answer.Namespace = nodeRuntimeRpcImpl.configCenterService.Namespace()
	answer.DefaultGroup = nodeRuntimeRpcImpl.configCenterService.DefaultGroup()
	answer.OverrideGroup = nodeRuntimeRpcImpl.configCenterService.OverrideGroup()

	// 2. 按可选条件过滤并转换运行态快照列表
	filterNamespace := strings.TrimSpace(ask.GetNamespace())
	filterGroup := strings.TrimSpace(ask.GetGroup())
	filterDataID := strings.TrimSpace(ask.GetDataId())

	snapshots := nodeRuntimeRpcImpl.configCenterService.Snapshots()
	pbItems := make([]*rpcpb.NodeConfigSnapshotItem, 0, len(snapshots))
	for _, snapshot := range snapshots {
		if filterNamespace != "" && snapshot.Namespace != filterNamespace {
			continue
		}
		if filterGroup != "" && snapshot.Group != filterGroup {
			continue
		}
		if filterDataID != "" && snapshot.DataID != filterDataID {
			continue
		}
		pbItems = append(pbItems, &rpcpb.NodeConfigSnapshotItem{
			Namespace:     snapshot.Namespace,
			Group:         snapshot.Group,
			DataId:        snapshot.DataID,
			Source:        snapshot.Source,
			ActiveMd5:     snapshot.ActiveMD5,
			ModRevision:   snapshot.ModRevision,
			HotReloadable: snapshot.HotReloadable,
			LastReloadMs:  snapshot.LastReloadMs,
			LastError:     snapshot.LastError,
		})
	}
	answer.Items = pbItems
	return answer, nil
}
