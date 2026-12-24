package manager

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"simplegoactor/server/common/configcenter"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/proto/rpcpb"
	"simplegoactor/server/common/rpc"
	"simplegoactor/server/insight/modules/cfgcenter/model"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

const (
	SyncStatusSynced        = "SYNCED"         //节点内存 MD5 与 etcd 最新完全一致
	SyncStatusOverridden    = "OVERRIDDEN"     //节点正使用更高优先级的专属覆写分组（预期行为）
	SyncStatusOutOfSync     = "OUT_OF_SYNC"    //节点内存 MD5 滞后于 etcd 最新版本（常见于冷配置待重启）
	SyncStatusLocalFallback = "LOCAL_FALLBACK" //节点当前处于本地文件或内嵌默认兜底态
	SyncStatusError         = "ERROR"          //节点最近一次热更解析或校验失败
	SyncStatusUnreachable   = "UNREACHABLE"    //gRPC 拉取节点快照超时或不可达
)

/*
集群监听与生效态采集管理器：对标 Nacos 监听查询，按需经公共 gRPC 并发扇出拉取全部在线节点内存快照
*/
type CfgListenerManager struct {
	etcdService *etcd.EtcdService `inject:""` //读取目标配置在 etcd 中的最新 MD5 与 ModRevision 作为比对基准
}

/*
功能: HandleGetListeners 并发向全 5 类在线节点采集指定配置的实时生效 MD5、来源与同步一致率
*/
func (cfgListenerManager *CfgListenerManager) HandleGetListeners(
	rawNamespace string,
	rawGroup string,
	rawDataID string,
) (*model.CfgListenerResponse, error) {
	// 1. 校验三元组并还原模板名对应的正式 DataID
	namespace, group, dataID, err := ValidateTriplet(rawNamespace, rawGroup, rawDataID)
	if err != nil {
		return nil, err
	}
	targetDataID := configcenter.BaseDataIDFromTemplate(dataID)
	if cfgListenerManager.etcdService == nil || cfgListenerManager.etcdService.Client() == nil {
		return nil, httputil.ServiceUnavailable("内置 etcd 客户端未就绪")
	}

	// 2. 读取 etcd 中目标配置的最新生效态 MD5 与 ModRevision 作为比对基线
	fullKey := configcenter.BuildConfigKey(cfgListenerManager.etcdService.KeyPrefix(), namespace, group, targetDataID)
	opCtx, cancel := context.WithTimeout(context.Background(), cfgEtcdOpTimeout)
	getResp, err := cfgListenerManager.etcdService.Client().Get(opCtx, fullKey)
	cancel()
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("读取 etcd 目标配置基线失败: %v", err))
	}

	etcdExists := len(getResp.Kvs) > 0
	etcdMD5 := ""
	var etcdModRev int64
	if etcdExists {
		etcdMD5 = configcenter.ComputeMD5(string(getResp.Kvs[0].Value))
		etcdModRev = getResp.Kvs[0].ModRevision
	}

	// 3. 收集全集群 5 类健康在线节点并发起并发 gRPC 扇出采集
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

	collected := make([]*model.CfgListenerNodeItem, len(allNodes))
	var waitGroup sync.WaitGroup
	for index, nodeInfo := range allNodes {
		waitGroup.Add(1)
		go cfgListenerManager.collectNodeSnapshot(
			nodeInfo,
			namespace,
			group,
			targetDataID,
			etcdExists,
			etcdMD5,
			&collected[index],
			&waitGroup,
		)
	}
	waitGroup.Wait()

	// 4. 聚合有效节点结果并计算一致率统计
	nodes := make([]model.CfgListenerNodeItem, 0, len(collected))
	syncedNodes := 0
	for _, item := range collected {
		if item == nil {
			continue
		}
		nodes = append(nodes, *item)
		if item.SyncStatus == SyncStatusSynced || item.SyncStatus == SyncStatusOverridden {
			syncedNodes++
		}
	}

	return &model.CfgListenerResponse{
		Namespace:       namespace,
		Group:           group,
		DataID:          targetDataID,
		EtcdExists:      etcdExists,
		EtcdMD5:         etcdMD5,
		EtcdModRevision: etcdModRev,
		HotReloadable:   configcenter.IsHotReloadable(targetDataID),
		TotalNodes:      len(nodes),
		SyncedNodes:     syncedNodes,
		Nodes:           nodes,
	}, nil
}

/*
功能: collectNodeSnapshot 采集单个在线节点的配置快照并判定与目标配置的同步状态
*/
func (cfgListenerManager *CfgListenerManager) collectNodeSnapshot(
	nodeInfo etcd.NodeInfo,
	namespace string,
	targetGroup string,
	targetDataID string,
	etcdExists bool,
	etcdMD5 string,
	targetSlot **model.CfgListenerNodeItem,
	waitGroup *sync.WaitGroup,
) {
	defer waitGroup.Done()

	ask := &rpcpb.NodeGetConfigSnapshotsAsk{
		Namespace: namespace,
		DataId:    targetDataID,
	}
	resp, err := rpc.CallConfigSnapshots(nodeInfo.Kind, nodeInfo.RoutingID(), ask)
	if err != nil || resp == nil {
		errText := "rpc unreachable"
		if err != nil {
			errText = err.Error()
		}
		*targetSlot = &model.CfgListenerNodeItem{
			NodeKind:    string(nodeInfo.Kind),
			NodeID:      nodeInfo.NodeID,
			ServerID:    nodeInfo.ServerID,
			ProcessName: nodeInfo.ProcessName,
			Namespace:   namespace,
			Source:      "none",
			LastError:   errText,
			SyncStatus:  SyncStatusUnreachable,
		}
		return
	}

	// 该节点属于其他命名空间或未加载该配置（例如非 insight 节点不加载 insight.yml）时跳过统计
	if resp.GetNamespace() != "" && resp.GetNamespace() != namespace {
		return
	}
	if len(resp.GetItems()) == 0 {
		return
	}

	// 若查询的是某个单服专属覆写分组（非 DEFAULT_GROUP），仅纳入归属该覆写分组的节点
	isOverrideQuery := targetGroup != resp.GetDefaultGroup()
	if isOverrideQuery && resp.GetOverrideGroup() != targetGroup && resp.GetItems()[0].GetGroup() != targetGroup {
		return
	}

	snap := resp.GetItems()[0]
	syncStatus := evaluateSyncStatus(snap, resp.GetDefaultGroup(), resp.GetOverrideGroup(), targetGroup, etcdExists, etcdMD5)

	*targetSlot = &model.CfgListenerNodeItem{
		NodeKind:      resp.GetNodeKind(),
		NodeID:        resp.GetNodeId(),
		ServerID:      resp.GetServerId(),
		ProcessName:   resp.GetProcessName(),
		Namespace:     resp.GetNamespace(),
		ActiveGroup:   snap.GetGroup(),
		OverrideGroup: resp.GetOverrideGroup(),
		Source:        snap.GetSource(),
		ActiveMD5:     snap.GetActiveMd5(),
		ModRevision:   snap.GetModRevision(),
		HotReloadable: snap.GetHotReloadable(),
		LastReloadMs:  snap.GetLastReloadMs(),
		LastError:     snap.GetLastError(),
		SyncStatus:    syncStatus,
	}
}

/*
功能: evaluateSyncStatus 根据节点快照来源、错误、生效分组与 MD5 判定最终同步状态徽标
*/
func evaluateSyncStatus(
	snap *rpcpb.NodeConfigSnapshotItem,
	nodeDefaultGroup string,
	nodeOverrideGroup string,
	targetGroup string,
	etcdExists bool,
	etcdMD5 string,
) string {
	if strings.TrimSpace(snap.GetLastError()) != "" {
		return SyncStatusError
	}
	if snap.GetSource() != configcenter.ConfigSourceEtcd {
		return SyncStatusLocalFallback
	}
	if targetGroup == nodeDefaultGroup && snap.GetGroup() != targetGroup && snap.GetGroup() == nodeOverrideGroup {
		return SyncStatusOverridden
	}
	if etcdExists && snap.GetGroup() == targetGroup && strings.EqualFold(snap.GetActiveMd5(), etcdMD5) {
		return SyncStatusSynced
	}
	return SyncStatusOutOfSync
}
