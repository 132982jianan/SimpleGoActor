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
	"simplegoactor/server/common/di"
)

/*
封装 etcd v3 客户端底层连接、键值读写与 Prefix Watch（Order=-600 最先连接、最后关闭；节点健康租约注册由 EtcdRegisterService 在 Order=80 执行）
*/
type EtcdService struct {
	appConfig *config.AppConfig `inject:""` //读取当前节点身份、etcd 接入地址与加载后的网络端口配置

	etcdConfig config.EtcdConfig //etcd 连接配置副本
	selfInfo   NodeInfo          //当前进程注册至 etcd 的自身节点元数据
	etcdClient *clientv3.Client  //官方 etcd v3 客户端连接实例

	mu           sync.Mutex           //保护内部并发结构读写的互斥锁或读写锁
	leaseID      clientv3.LeaseID     //当前节点在 etcd 上持有的租约 ID
	cancelKeep   context.CancelFunc   //取消 etcd 租约自动续约协程的回调句柄
	watchCancels []context.CancelFunc //各节点类型 etcd Watch 协程的取消函数映射
}

/*
功能: Name 返回服务名称
*/
func (etcdService *EtcdService) Name() string {
	return "EtcdClientService"
}

/*
功能: Order 返回 etcd 客户端连接启动优先级（-600：先于配置中心、MongoDB 与 gRPC 建立连接）
*/
func (etcdService *EtcdService) Order() int {
	return di.OrderEtcdClient
}

/*
功能: SelfInfo 返回本节点的注册信息
*/
func (etcdService *EtcdService) SelfInfo() NodeInfo {
	return etcdService.selfInfo
}

/*
功能: Client 返回当前进程已连接的底层 etcd v3 客户端实例（供配置中心与 Insight 复用长连接）
*/
func (etcdService *EtcdService) Client() *clientv3.Client {
	return etcdService.etcdClient
}

/*
功能: Endpoints 返回当前集群配置的 etcd 端点地址列表副本
*/
func (etcdService *EtcdService) Endpoints() []string {
	copiedEndpoints := make([]string, len(etcdService.etcdConfig.Endpoints))
	copy(copiedEndpoints, etcdService.etcdConfig.Endpoints)
	return copiedEndpoints
}

/*
功能: KeyPrefix 返回归一化后的 etcd 统一键路径前缀（默认 /simplegoactor）
*/
func (etcdService *EtcdService) KeyPrefix() string {
	return etcdService.keyPrefix()
}

/*
功能: keyPrefix 返回当前 etcd 注册前缀路径
*/
func (etcdService *EtcdService) keyPrefix() string {
	prefix := strings.TrimRight(strings.TrimSpace(etcdService.etcdConfig.KeyPrefix), "/")
	if prefix == "" {
		return "/simplegoactor"
	}
	return prefix
}

/*
功能: kindPrefix 返回指定节点类型在 etcd 中的服务发现目录前缀
*/
func (etcdService *EtcdService) kindPrefix(nodeKind NodeKind) string {
	return fmt.Sprintf("%s/nodes/%s/", etcdService.keyPrefix(), nodeKind)
}

/*
功能: selfKey 生成当前节点在 etcd 中的完整服务注册路径键
*/
func (etcdService *EtcdService) selfKey() string {
	return fmt.Sprintf("%s%d", etcdService.kindPrefix(etcdService.selfInfo.Kind), etcdService.selfInfo.RoutingID())
}

/*
功能: Init 连接 etcd v3 客户端并探活（此时尚未注册本节点服务租约，供配置中心优先读取远程 YAML）
*/
func (etcdService *EtcdService) Init() error {
	// 1. 校验节点类型并刷新初始节点元数据与 etcd 连接参数
	if err := etcdService.RefreshSelfInfo(); err != nil {
		return err
	}
	etcdService.etcdConfig = etcdService.appConfig.Etcd
	if len(etcdService.etcdConfig.Endpoints) == 0 {
		return fmt.Errorf("etcd endpoints cannot be empty")
	}

	// 2. 创建 etcd v3 客户端连接实例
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

	// 3. 带重试执行 etcd 连通性探测（应对容器启动顺序窗口）
	var lastErr error
	for attempt := 1; attempt <= 15; attempt++ {
		pingCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_, err = etcdService.etcdClient.Status(pingCtx, etcdService.etcdConfig.Endpoints[0])
		cancel()
		if err == nil {
			slog.Info("etcd connected", "endpoints", etcdService.etcdConfig.Endpoints)
			return nil
		}
		lastErr = err
		slog.Warn("waiting for etcd ready", "attempt", attempt, "error", err)
		time.Sleep(1 * time.Second)
	}
	return fmt.Errorf("connect etcd failed after retries: %w", lastErr)
}

/*
功能: RefreshSelfInfo 基于最新 AppConfig（已合并 net.yml 端口基准与偏移）刷新本进程服务注册元数据
*/
func (etcdService *EtcdService) RefreshSelfInfo() error {
	appConfig := etcdService.appConfig
	nodeKind, err := ParseNodeKind(appConfig.Node.Kind)
	if err != nil {
		return err
	}
	serverID := appConfig.Node.EffectiveServerID()
	startInstant := etcdService.selfInfo.StartInstant
	if startInstant <= 0 {
		startInstant = time.Now().UnixMilli()
	}
	etcdService.selfInfo = NodeInfo{
		Kind:           nodeKind,
		NodeID:         appConfig.Node.ID,
		ServerID:       serverID,
		ServerMode:     appConfig.Node.ServerMode,
		PrivateIP:      appConfig.Node.PrivateIP,
		PrivateRPCPort: appConfig.Node.ListenRPCPort(),
		PublicIP:       appConfig.Node.PublicIP,
		PublicWSPort:   appConfig.Node.PublicWSPort(),
		PublicHTTPPort: appConfig.Node.PublicHTTPPort(),
		PortOffset:     appConfig.Node.PortOffset,
		StartInstant:   startInstant,
		ProcessName:    fmt.Sprintf("%s-%d", nodeKind, serverID),
	}
	return nil
}

/*
功能: Start etcd 客户端已在 Init 阶段就绪（节点健康租约注册延迟至 EtcdRegisterService Order=80 执行）
*/
func (etcdService *EtcdService) Start() error {
	return nil
}

/*
功能: RegisterSelf 刷新节点端口元数据并通过 Lease + KeepAlive 将本节点注册至 etcd 服务发现
*/
func (etcdService *EtcdService) RegisterSelf() error {
	if err := etcdService.RefreshSelfInfo(); err != nil {
		return err
	}
	return etcdService.registerWithLease()
}

/*
功能: UnregisterSelf 立即停止租约续约并撤销本节点 etcd 租约实现停服前快速摘流
*/
func (etcdService *EtcdService) UnregisterSelf() error {
	etcdService.mu.Lock()
	cancelKeep := etcdService.cancelKeep
	etcdService.cancelKeep = nil
	leaseID := etcdService.leaseID
	etcdService.leaseID = 0
	etcdService.mu.Unlock()

	if cancelKeep != nil {
		cancelKeep()
	}
	if etcdService.etcdClient != nil && leaseID != 0 {
		revokeCtx, cancelRevoke := context.WithTimeout(context.Background(), 5*time.Second)
		if _, err := etcdService.etcdClient.Revoke(revokeCtx, leaseID); err != nil {
			slog.Warn("revoke etcd lease failed", "leaseId", leaseID, "error", err)
		}
		cancelRevoke()
	}
	return nil
}

/*
功能: registerWithLease 向 etcd 申请 TTL 租约并写入当前节点健康注册元数据
*/
func (etcdService *EtcdService) registerWithLease() error {
	// 1. 申请 TTL 租约并将本节点元数据绑定租约写入 etcd
	leaseTTL := etcdService.etcdConfig.LeaseTTLSec
	if leaseTTL <= 0 {
		leaseTTL = 10
	}

	grantCtx, cancelGrant := context.WithTimeout(context.Background(), 5*time.Second)
	leaseResp, err := etcdService.etcdClient.Grant(grantCtx, leaseTTL)
	cancelGrant()
	if err != nil {
		return fmt.Errorf("grant etcd lease failed: %w", err)
	}

	payloadBytes, err := json.Marshal(etcdService.selfInfo)
	if err != nil {
		return fmt.Errorf("marshal node info failed: %w", err)
	}

	putCtx, cancelPut := context.WithTimeout(context.Background(), 5*time.Second)
	_, err = etcdService.etcdClient.Put(putCtx, etcdService.selfKey(), string(payloadBytes), clientv3.WithLease(leaseResp.ID))
	cancelPut()
	if err != nil {
		return fmt.Errorf("put etcd node key failed: %w", err)
	}

	// 2. 开启租约自动续约通道并替换当前租约控制句柄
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

	// 3. 记录节点注册日志并启动后台续约与断线重连协程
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

/*
功能: maintainLeaseLoop 后台续约 etcd 节点健康租约，租约失效时自动重新注册
*/
func (etcdService *EtcdService) maintainLeaseLoop(keepCtx context.Context, keepAliveCh <-chan *clientv3.LeaseKeepAliveResponse) {
	// 1. 持续消费 etcd 租约续约回包并响应上下文取消
	for {
		select {
		case <-keepCtx.Done():
			return
		case keepResp, ok := <-keepAliveCh:
			// 2. 续约通道异常关闭时每隔 2 秒重试重新申请租约注册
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
					if err := etcdService.registerWithLease(); err != nil {
						slog.Warn("etcd re-register failed", "error", err)
						continue
					}
					return
				}
			}
		}
	}
}

/*
功能: Stop 停止全部 Watch、兜底撤销租约并关闭 etcd 客户端连接
*/
func (etcdService *EtcdService) Stop() error {
	// 1. 摘取全部 Watch 取消函数并逐一取消
	etcdService.mu.Lock()
	watchCancels := etcdService.watchCancels
	etcdService.watchCancels = nil
	etcdService.mu.Unlock()

	for _, cancelWatch := range watchCancels {
		cancelWatch()
	}

	// 2. 兜底撤销尚未注销的节点租约并关闭 etcd 客户端
	_ = etcdService.UnregisterSelf()
	if etcdService.etcdClient == nil {
		return nil
	}
	return etcdService.etcdClient.Close()
}

/*
功能: SelectHealthyNodes 查询指定 NodeKind 当前在 etcd 中存活的全部节点（按 NodeID 升序）
*/
func (etcdService *EtcdService) SelectHealthyNodes(nodeKind NodeKind) ([]NodeInfo, error) {
	// 1. 按节点类型前缀从 etcd 拉取当前全部在线节点键值
	if etcdService.etcdClient == nil {
		return nil, fmt.Errorf("etcd client is not initialized")
	}
	queryCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	getResp, err := etcdService.etcdClient.Get(queryCtx, etcdService.kindPrefix(nodeKind), clientv3.WithPrefix())
	if err != nil {
		return nil, fmt.Errorf("etcd get prefix %s failed: %w", etcdService.kindPrefix(nodeKind), err)
	}

	// 2. 反序列化节点元数据并按路由ID升序排序返回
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
		return nodes[leftIndex].RoutingID() < nodes[rightIndex].RoutingID()
	})
	return nodes, nil
}

/*
功能: AllianceReplaceRoutingKey 返回联盟服热备替换路由表在 etcd 中的完整键路径（对齐 LF replace_server）
*/
func (etcdService *EtcdService) AllianceReplaceRoutingKey() string {
	return fmt.Sprintf("%s/routing/alliance_replace", etcdService.keyPrefix())
}

/*
功能: GetValue 读取 etcd 指定键的字符串值（键不存在时返回空串且无错误）
*/
func (etcdService *EtcdService) GetValue(key string) (string, error) {
	// 1. 校验 etcd 客户端就绪并带超时查询目标键
	if etcdService.etcdClient == nil {
		return "", fmt.Errorf("etcd client is not initialized")
	}
	queryCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	getResp, err := etcdService.etcdClient.Get(queryCtx, key)
	if err != nil {
		return "", fmt.Errorf("etcd get key %s failed: %w", key, err)
	}

	// 2. 键不存在时返回空串，否则返回首个键值字符串
	if len(getResp.Kvs) == 0 {
		return "", nil
	}
	return string(getResp.Kvs[0].Value), nil
}

/*
功能: PutValue 向 etcd 指定键写入持久化配置值（不绑定节点临时租约）
*/
func (etcdService *EtcdService) PutValue(key string, value string) error {
	if etcdService.etcdClient == nil {
		return fmt.Errorf("etcd client is not initialized")
	}
	putCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := etcdService.etcdClient.Put(putCtx, key, value); err != nil {
		return fmt.Errorf("etcd put key %s failed: %w", key, err)
	}
	return nil
}

/*
功能: DeleteKey 从 etcd 删除指定键
*/
func (etcdService *EtcdService) DeleteKey(key string) error {
	if etcdService.etcdClient == nil {
		return fmt.Errorf("etcd client is not initialized")
	}
	delCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := etcdService.etcdClient.Delete(delCtx, key); err != nil {
		return fmt.Errorf("etcd delete key %s failed: %w", key, err)
	}
	return nil
}

/*
功能: WatchKey 监听 etcd 指定单键的变更或删除事件，并在每次变更时回调最新字符串值
*/
func (etcdService *EtcdService) WatchKey(key string, onChange func(string)) error {
	// 1. 校验客户端并注册可取消的 Watch 上下文句柄
	if etcdService.etcdClient == nil {
		return fmt.Errorf("etcd client is not initialized")
	}
	watchCtx, cancelWatch := context.WithCancel(context.Background())
	etcdService.mu.Lock()
	etcdService.watchCancels = append(etcdService.watchCancels, cancelWatch)
	etcdService.mu.Unlock()

	// 2. 启动后台协程监听单键变更事件（断流自动重连并回调最新值）
	go func() {
		watchCh := etcdService.etcdClient.Watch(watchCtx, key)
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
					watchCh = etcdService.etcdClient.Watch(watchCtx, key)
					continue
				}
				if watchResp.Err() != nil {
					slog.Warn("etcd watch key error", "key", key, "error", watchResp.Err())
					continue
				}
				if len(watchResp.Events) == 0 {
					continue
				}
				latestValue, err := etcdService.GetValue(key)
				if err != nil {
					slog.Warn("refresh value after etcd key watch event failed", "key", key, "error", err)
					continue
				}
				onChange(latestValue)
			}
		}
	}()
	return nil
}

/*
功能: WatchKind 监听指定 NodeKind 前缀下的节点上下线事件，并在每次变更时回调最新全量节点列表
*/
func (etcdService *EtcdService) WatchKind(nodeKind NodeKind, onChange func([]NodeInfo)) error {
	// 1. 校验客户端并登记节点前缀 Watch 取消句柄
	if etcdService.etcdClient == nil {
		return fmt.Errorf("etcd client is not initialized")
	}
	watchCtx, cancelWatch := context.WithCancel(context.Background())
	etcdService.mu.Lock()
	etcdService.watchCancels = append(etcdService.watchCancels, cancelWatch)
	etcdService.mu.Unlock()

	// 2. 启动后台协程监听前缀事件（断流重连并拉取最新健康节点列表回调）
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
				nodes, err := etcdService.SelectHealthyNodes(nodeKind)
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
