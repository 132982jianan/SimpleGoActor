package etcd

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"sync"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"

	"simplegoactor/server/common/config"
)

// EtcdService 封装 etcd v3 节点级临时租约注册（Lease + KeepAlive）与 Prefix Watch 服务发现
type EtcdService struct {
	etcdConfig config.EtcdConfig
	selfInfo   NodeInfo
	etcdClient *clientv3.Client

	mu           sync.Mutex
	leaseID      clientv3.LeaseID
	cancelKeep   context.CancelFunc
	watchCancels []context.CancelFunc
}

// NewEtcdService 创建 etcd 服务发现组件
func NewEtcdService(appConfig *config.AppConfig) (*EtcdService, error) {
	nodeKind, err := ParseNodeKind(appConfig.Node.Kind)
	if err != nil {
		return nil, err
	}

	selfInfo := NodeInfo{
		Kind:           nodeKind,
		NodeID:         appConfig.Node.ID,
		PrivateIP:      appConfig.Node.PrivateIP,
		PrivateRPCPort: appConfig.Node.ListenRPCPort(),
		PublicIP:       appConfig.Node.PublicIP,
		PublicWSPort:   appConfig.Node.PublicWSPort(),
		PublicHTTPPort: appConfig.Node.PublicHTTPPort(),
		PortOffset:     appConfig.Node.PortOffset,
		StartInstant:   time.Now().UnixMilli(),
		ProcessName:    fmt.Sprintf("%s-%d", nodeKind, appConfig.Node.ID),
	}

	return &EtcdService{
		etcdConfig: appConfig.Etcd,
		selfInfo:   selfInfo,
	}, nil
}

// Name 返回服务名称
func (etcdService *EtcdService) Name() string {
	return "EtcdService"
}

// SelfInfo 返回本节点的注册信息
func (etcdService *EtcdService) SelfInfo() NodeInfo {
	return etcdService.selfInfo
}

func (etcdService *EtcdService) keyPrefix() string {
	prefix := strings.TrimRight(strings.TrimSpace(etcdService.etcdConfig.KeyPrefix), "/")
	if prefix == "" {
		return "/simplegoactor"
	}
	return prefix
}

func (etcdService *EtcdService) kindPrefix(nodeKind NodeKind) string {
	return fmt.Sprintf("%s/nodes/%s/", etcdService.keyPrefix(), nodeKind)
}

func (etcdService *EtcdService) selfKey() string {
	return fmt.Sprintf("%s%d", etcdService.kindPrefix(etcdService.selfInfo.Kind), etcdService.selfInfo.NodeID)
}

// Init 初始化并连接 etcd v3 客户端
func (etcdService *EtcdService) Init(ctx context.Context) error {
	dialTimeout := etcdService.etcdConfig.DialTimeoutSec
	if dialTimeout <= 0 {
		dialTimeout = 5
	}
	etcdClient, err := clientv3.New(clientv3.Config{
		Endpoints:   etcdService.etcdConfig.Endpoints,
		DialTimeout: time.Duration(dialTimeout) * time.Second,
		Username:    etcdService.etcdConfig.Username,
		Password:    etcdService.etcdConfig.Password,
	})
	if err != nil {
		return fmt.Errorf("create etcd client failed: %w", err)
	}
	etcdService.etcdClient = etcdClient

	// 连通性检查（带重试应对容器启动顺序窗口）
	var lastErr error
	for attempt := 1; attempt <= 15; attempt++ {
		pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		_, err = etcdService.etcdClient.Status(pingCtx, etcdService.etcdConfig.Endpoints[0])
		cancel()
		if err == nil {
			slog.Info("etcd connected", "endpoints", etcdService.etcdConfig.Endpoints)
			return nil
		}
		lastErr = err
		slog.Warn("waiting for etcd ready", "attempt", attempt, "error", err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(1 * time.Second):
		}
	}
	return fmt.Errorf("connect etcd failed after retries: %w", lastErr)
}

// Start 通过 Lease + KeepAlive 向 etcd 注册本节点，并启动断线自动续租协程
func (etcdService *EtcdService) Start(ctx context.Context) error {
	return etcdService.registerWithLease(ctx)
}

func (etcdService *EtcdService) registerWithLease(ctx context.Context) error {
	leaseTTL := etcdService.etcdConfig.LeaseTTLSec
	if leaseTTL <= 0 {
		leaseTTL = 10
	}

	grantCtx, cancelGrant := context.WithTimeout(ctx, 5*time.Second)
	leaseResp, err := etcdService.etcdClient.Grant(grantCtx, leaseTTL)
	cancelGrant()
	if err != nil {
		return fmt.Errorf("grant etcd lease failed: %w", err)
	}

	payloadBytes, err := json.Marshal(etcdService.selfInfo)
	if err != nil {
		return fmt.Errorf("marshal node info failed: %w", err)
	}

	putCtx, cancelPut := context.WithTimeout(ctx, 5*time.Second)
	_, err = etcdService.etcdClient.Put(putCtx, etcdService.selfKey(), string(payloadBytes), clientv3.WithLease(leaseResp.ID))
	cancelPut()
	if err != nil {
		return fmt.Errorf("put etcd node key failed: %w", err)
	}

	keepCtx, cancelKeep := context.WithCancel(context.Background())
	keepAliveCh, err := etcdService.etcdClient.KeepAlive(keepCtx, leaseResp.ID)
	if err != nil {
		cancelKeep()
		return fmt.Errorf("start etcd keepalive failed: %w", err)
	}

	etcdService.mu.Lock()
	if etcdService.cancelKeep != nil {
		etcdService.cancelKeep()
	}
	etcdService.leaseID = leaseResp.ID
	etcdService.cancelKeep = cancelKeep
	etcdService.mu.Unlock()

	slog.Info("node registered to etcd",
		"key", etcdService.selfKey(),
		"leaseId", leaseResp.ID,
		"privateAddr", fmt.Sprintf("%s:%d", etcdService.selfInfo.PrivateIP, etcdService.selfInfo.PrivateRPCPort),
		"publicWsPort", etcdService.selfInfo.PublicWSPort,
		"publicHttpPort", etcdService.selfInfo.PublicHTTPPort,
	)

	go etcdService.maintainLeaseLoop(keepCtx, keepAliveCh)
	return nil
}

func (etcdService *EtcdService) maintainLeaseLoop(keepCtx context.Context, keepAliveCh <-chan *clientv3.LeaseKeepAliveResponse) {
	for {
		select {
		case <-keepCtx.Done():
			return
		case keepResp, ok := <-keepAliveCh:
			if !ok || keepResp == nil {
				if keepCtx.Err() != nil {
					return
				}
				slog.Warn("etcd keepalive channel closed, attempting re-register", "key", etcdService.selfKey())
				for {
					select {
					case <-keepCtx.Done():
						return
					case <-time.After(2 * time.Second):
					}
					if err := etcdService.registerWithLease(context.Background()); err != nil {
						slog.Warn("etcd re-register failed", "error", err)
						continue
					}
					return
				}
			}
		}
	}
}

// Stop 撤销租约立即下线本节点，停止全部 Watch 并关闭 etcd 客户端
func (etcdService *EtcdService) Stop(ctx context.Context) error {
	etcdService.mu.Lock()
	cancelKeep := etcdService.cancelKeep
	etcdService.cancelKeep = nil
	leaseID := etcdService.leaseID
	etcdService.leaseID = 0
	watchCancels := etcdService.watchCancels
	etcdService.watchCancels = nil
	etcdService.mu.Unlock()

	for _, cancelWatch := range watchCancels {
		cancelWatch()
	}
	if cancelKeep != nil {
		cancelKeep()
	}
	if etcdService.etcdClient == nil {
		return nil
	}
	if leaseID != 0 {
		revokeCtx, cancelRevoke := context.WithTimeout(ctx, 5*time.Second)
		if _, err := etcdService.etcdClient.Revoke(revokeCtx, leaseID); err != nil {
			slog.Warn("revoke etcd lease failed", "leaseId", leaseID, "error", err)
		}
		cancelRevoke()
	}
	return etcdService.etcdClient.Close()
}

// SelectHealthyNodes 查询指定 NodeKind 当前在 etcd 中存活的全部节点（按 NodeID 升序）
func (etcdService *EtcdService) SelectHealthyNodes(ctx context.Context, nodeKind NodeKind) ([]NodeInfo, error) {
	if etcdService.etcdClient == nil {
		return nil, fmt.Errorf("etcd client is not initialized")
	}
	queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	getResp, err := etcdService.etcdClient.Get(queryCtx, etcdService.kindPrefix(nodeKind), clientv3.WithPrefix())
	if err != nil {
		return nil, fmt.Errorf("etcd get prefix %s failed: %w", etcdService.kindPrefix(nodeKind), err)
	}

	nodes := make([]NodeInfo, 0, len(getResp.Kvs))
	for _, entryKV := range getResp.Kvs {
		var nodeInfo NodeInfo
		if unmarshalErr := json.Unmarshal(entryKV.Value, &nodeInfo); unmarshalErr != nil {
			slog.Warn("unmarshal etcd node info failed", "key", string(entryKV.Key), "error", unmarshalErr)
			continue
		}
		if nodeInfo.NodeID > 0 {
			nodes = append(nodes, nodeInfo)
		}
	}
	sort.Slice(nodes, func(leftIndex, rightIndex int) bool {
		return nodes[leftIndex].NodeID < nodes[rightIndex].NodeID
	})
	return nodes, nil
}

// WatchKind 监听指定 NodeKind 前缀下的节点上下线事件，并在每次变更时回调最新全量节点列表
func (etcdService *EtcdService) WatchKind(nodeKind NodeKind, onChange func([]NodeInfo)) error {
	if etcdService.etcdClient == nil {
		return fmt.Errorf("etcd client is not initialized")
	}
	watchCtx, cancelWatch := context.WithCancel(context.Background())
	etcdService.mu.Lock()
	etcdService.watchCancels = append(etcdService.watchCancels, cancelWatch)
	etcdService.mu.Unlock()

	watchPrefix := etcdService.kindPrefix(nodeKind)
	go func() {
		watchCh := etcdService.etcdClient.Watch(watchCtx, watchPrefix, clientv3.WithPrefix())
		for {
			select {
			case <-watchCtx.Done():
				return
			case watchResp, ok := <-watchCh:
				if !ok {
					if watchCtx.Err() != nil {
						return
					}
					time.Sleep(1 * time.Second)
					watchCh = etcdService.etcdClient.Watch(watchCtx, watchPrefix, clientv3.WithPrefix())
					continue
				}
				if watchResp.Err() != nil {
					slog.Warn("etcd watch error", "kind", nodeKind, "error", watchResp.Err())
					continue
				}
				if len(watchResp.Events) == 0 {
					continue
				}
				nodes, err := etcdService.SelectHealthyNodes(watchCtx, nodeKind)
				if err != nil {
					slog.Warn("refresh nodes after etcd watch event failed", "kind", nodeKind, "error", err)
					continue
				}
				onChange(nodes)
			}
		}
	}()
	return nil
}
