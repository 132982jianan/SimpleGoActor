package manager

import (
	"context"
	"fmt"
	"strings"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/etcdadmin/model"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

const (
	etcdOpTimeout       = 5 * time.Second //单次 etcd 管理请求超时时间
	maxTreeKeysLimit    = 5000            //单次树形/列表查询返回的最大 Key 数上限
	dangerNodeSubPath   = "/nodes/"       //集群节点租约注册敏感路径片段
	dangerRouteSubPath  = "/routing/"     //集群路由覆写敏感路径片段
	dangerConfigSubPath = "/config/"      //配置中心托管 YAML 敏感路径片段
)

/*
etcd 可视化管理领域管理器：默认复用集群内置 EtcdService 长连接，同时支持按需临时切换外部 etcd 端点
*/
type EtcdAdminManager struct {
	appConfig   *config.AppConfig `inject:""` //读取默认 etcd 端点列表与 keyPrefix 配置
	etcdService *etcd.EtcdService `inject:""` //复用当前集群已连接的 etcd v3 客户端长连接
	authService *auth.AuthService `inject:""` //记录每次 etcd 写入与删除的关键操作审计日志
}

/*
功能: HandleGetStatus 查询目标 etcd 端点的版本、Leader 成员名、DB 大小与 Key 总数
*/
func (etcdAdminManager *EtcdAdminManager) HandleGetStatus(rawEndpoint string) (*model.EtcdStatusResponse, error) {
	// 1. 解析目标端点并获取可用 etcd v3 客户端（若为外部端点调用结束后自动释放）
	etcdClient, targetEndpoint, usingDefault, cleanup, err := etcdAdminManager.acquireClient(rawEndpoint)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	// 2. 查询端点状态、集群成员列表与当前总 Key 数
	opCtx, cancel := context.WithTimeout(context.Background(), etcdOpTimeout)
	defer cancel()

	statusResp, err := etcdClient.Status(opCtx, targetEndpoint)
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("连接 etcd(%s) 获取状态失败: %v", targetEndpoint, err))
	}
	memberName := ""
	if memberResp, memErr := etcdClient.MemberList(opCtx); memErr == nil && memberResp != nil {
		for _, member := range memberResp.Members {
			if member.ID == statusResp.Leader {
				memberName = member.Name
				break
			}
		}
	}
	var keyCount int64
	if countResp, countErr := etcdClient.Get(opCtx, "", clientv3.WithPrefix(), clientv3.WithCountOnly()); countErr == nil && countResp != nil {
		keyCount = countResp.Count
	}

	// 3. 组装并返回状态摘要视图
	return &model.EtcdStatusResponse{
		Endpoint:        targetEndpoint,
		DefaultEndpoint: etcdAdminManager.defaultEndpoint(),
		UsingDefault:    usingDefault,
		Version:         statusResp.Version,
		MemberName:      memberName,
		DbSizeBytes:     statusResp.DbSize,
		DbSizeHuman:     formatBytesHuman(statusResp.DbSize),
		KeyCount:        keyCount,
	}, nil
}

/*
功能: HandleGetTree 查询指定前缀下的全部 Key，并按需组装目录树或平铺列表返回
*/
func (etcdAdminManager *EtcdAdminManager) HandleGetTree(rawEndpoint string, rawPrefix string, rawMode string, rawKeyword string) (*model.EtcdTreeResponse, error) {
	// 1. 获取 etcd 客户端并归一化查询参数
	etcdClient, targetEndpoint, _, cleanup, err := etcdAdminManager.acquireClient(rawEndpoint)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	prefix := strings.TrimSpace(rawPrefix)
	if prefix == "" {
		prefix = "/"
	}
	mode := strings.ToLower(strings.TrimSpace(rawMode))
	if mode != "list" {
		mode = "tree"
	}
	keyword := strings.ToLower(strings.TrimSpace(rawKeyword))

	// 2. 使用 WithPrefix + WithKeysOnly 拉取有序键清单（当 prefix=="/" 时查全量以便涵盖所有前缀）
	queryPrefix := prefix
	if queryPrefix == "/" {
		queryPrefix = ""
	}
	opCtx, cancel := context.WithTimeout(context.Background(), etcdOpTimeout)
	defer cancel()

	getResp, err := etcdClient.Get(
		opCtx,
		queryPrefix,
		clientv3.WithPrefix(),
		clientv3.WithKeysOnly(),
		clientv3.WithSort(clientv3.SortByKey, clientv3.SortAscend),
		clientv3.WithLimit(maxTreeKeysLimit),
	)
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("查询 etcd(%s) 键列表失败: %v", targetEndpoint, err))
	}

	// 3. 过滤关键字并构造列表与目录树响应
	items := make([]model.EtcdNodeItem, 0, len(getResp.Kvs))
	for _, entryKV := range getResp.Kvs {
		keyStr := string(entryKV.Key)
		if keyword != "" && !strings.Contains(strings.ToLower(keyStr), keyword) {
			continue
		}
		items = append(items, model.EtcdNodeItem{
			Key:            keyStr,
			CreateRevision: entryKV.CreateRevision,
			ModRevision:    entryKV.ModRevision,
			Version:        entryKV.Version,
			Lease:          entryKV.Lease,
		})
	}

	response := &model.EtcdTreeResponse{
		Endpoint: targetEndpoint,
		Prefix:   prefix,
		Mode:     mode,
		Total:    len(items),
		Items:    items,
	}
	if mode == "tree" {
		response.Tree = BuildEtcdTree(items)
	}
	return response, nil
}

/*
功能: HandleGetKey 查询单个 Key 的完整字符串值、版本号与租约剩余 TTL
*/
func (etcdAdminManager *EtcdAdminManager) HandleGetKey(rawEndpoint string, rawKey string) (*model.EtcdKeyDetail, error) {
	// 1. 校验 Key 非空并获取 etcd 客户端
	key := strings.TrimSpace(rawKey)
	if key == "" {
		return nil, httputil.BadRequest("key 不能为空")
	}
	etcdClient, targetEndpoint, _, cleanup, err := etcdAdminManager.acquireClient(rawEndpoint)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	// 2. 拉取键值详情并按需查询 Lease 剩余 TTL 秒数
	opCtx, cancel := context.WithTimeout(context.Background(), etcdOpTimeout)
	defer cancel()

	getResp, err := etcdClient.Get(opCtx, key)
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("读取 etcd key %s 失败: %v", key, err))
	}
	if len(getResp.Kvs) == 0 {
		return nil, httputil.NotFound(fmt.Sprintf("Key %s 不存在", key))
	}
	entryKV := getResp.Kvs[0]
	var ttlSeconds int64
	if entryKV.Lease != 0 {
		if ttlResp, ttlErr := etcdClient.Lease.TimeToLive(opCtx, clientv3.LeaseID(entryKV.Lease)); ttlErr == nil && ttlResp != nil && ttlResp.TTL > 0 {
			ttlSeconds = ttlResp.TTL
		}
	}

	return &model.EtcdKeyDetail{
		Endpoint:       targetEndpoint,
		Key:            string(entryKV.Key),
		Value:          string(entryKV.Value),
		CreateRevision: entryKV.CreateRevision,
		ModRevision:    entryKV.ModRevision,
		Version:        entryKV.Version,
		Lease:          entryKV.Lease,
		TTL:            ttlSeconds,
		IsDangerPath:   etcdAdminManager.isDangerKey(string(entryKV.Key)),
	}, nil
}

/*
功能: HandlePutKey 写入或更新指定 Key（支持可选 TTL 租约、核心路径二次确认守卫与全量审计日志）
*/
func (etcdAdminManager *EtcdAdminManager) HandlePutKey(
	principal *httputil.AdminPrincipal,
	putRequest *model.EtcdPutRequest,
	remoteIP string,
) (*model.EtcdKeyDetail, error) {
	// 1. 参数校验与敏感核心路径二次确认检查
	key := strings.TrimSpace(putRequest.Key)
	if key == "" {
		return nil, httputil.BadRequest("key 不能为空")
	}
	if putRequest.TTL < 0 {
		return nil, httputil.BadRequest("ttl 不能为负数")
	}
	if etcdAdminManager.isDangerKey(key) && !putRequest.ConfirmDanger {
		return nil, httputil.DangerConfirmRequired(etcdAdminManager.dangerConfirmMessage(key, false))
	}

	// 2. 获取客户端并执行 Put（带 TTL 时先申请 Lease 再绑定写入）
	etcdClient, targetEndpoint, _, cleanup, err := etcdAdminManager.acquireClient(putRequest.Endpoint)
	if err != nil {
		return nil, err
	}
	defer cleanup()

	opCtx, cancel := context.WithTimeout(context.Background(), etcdOpTimeout)
	defer cancel()

	var putErr error
	if putRequest.TTL > 0 {
		leaseResp, grantErr := etcdClient.Grant(opCtx, putRequest.TTL)
		if grantErr != nil {
			putErr = grantErr
		} else {
			_, putErr = etcdClient.Put(opCtx, key, putRequest.Value, clientv3.WithLease(leaseResp.ID))
		}
	} else {
		_, putErr = etcdClient.Put(opCtx, key, putRequest.Value)
	}

	summary := fmt.Sprintf("endpoint=%s ttl=%d valueLen=%d value=%s", targetEndpoint, putRequest.TTL, len(putRequest.Value), putRequest.Value)
	if putErr != nil {
		etcdAdminManager.authService.RecordAuditLog(principal.Username, "etcd", "etcd.put", key, summary, false, putErr.Error(), remoteIP)
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("写入 etcd key %s 失败: %v", key, putErr))
	}

	// 3. 记录操作审计并回查最新 Key 详情返回
	etcdAdminManager.authService.RecordAuditLog(principal.Username, "etcd", "etcd.put", key, summary, true, "ok", remoteIP)
	return etcdAdminManager.HandleGetKey(putRequest.Endpoint, key)
}

/*
功能: HandleDeleteKey 删除单个 Key 或按前缀递归删除目录子树（含核心路径二次确认与审计日志）
*/
func (etcdAdminManager *EtcdAdminManager) HandleDeleteKey(
	principal *httputil.AdminPrincipal,
	deleteRequest *model.EtcdDeleteRequest,
	remoteIP string,
) (int64, error) {
	// 1. 校验目标路径并禁止误删根目录 "/"，检查危险路径二次确认
	key := strings.TrimSpace(deleteRequest.Key)
	if key == "" || key == "/" {
		return 0, httputil.BadRequest("不允许删除空路径或根目录 /")
	}
	if (etcdAdminManager.isDangerKey(key) || deleteRequest.IsPrefix) && !deleteRequest.ConfirmDanger {
		return 0, httputil.DangerConfirmRequired(etcdAdminManager.dangerConfirmMessage(key, deleteRequest.IsPrefix))
	}

	// 2. 获取客户端并执行单键或前缀批量删除
	etcdClient, targetEndpoint, _, cleanup, err := etcdAdminManager.acquireClient(deleteRequest.Endpoint)
	if err != nil {
		return 0, err
	}
	defer cleanup()

	opCtx, cancel := context.WithTimeout(context.Background(), etcdOpTimeout)
	defer cancel()

	var deletedTotal int64
	delResp, delErr := etcdClient.Delete(opCtx, key)
	if delErr == nil && delResp != nil {
		deletedTotal += delResp.Deleted
	}
	if delErr == nil && deleteRequest.IsPrefix {
		prefixKey := key
		if !strings.HasSuffix(prefixKey, "/") {
			prefixKey += "/"
		}
		prefixResp, prefixErr := etcdClient.Delete(opCtx, prefixKey, clientv3.WithPrefix())
		if prefixErr != nil {
			delErr = prefixErr
		} else if prefixResp != nil {
			deletedTotal += prefixResp.Deleted
		}
	}

	// 3. 写入操作审计日志并返回实际删除条数
	summary := fmt.Sprintf("endpoint=%s isPrefix=%v deleted=%d", targetEndpoint, deleteRequest.IsPrefix, deletedTotal)
	if delErr != nil {
		etcdAdminManager.authService.RecordAuditLog(principal.Username, "etcd", "etcd.delete", key, summary, false, delErr.Error(), remoteIP)
		return 0, httputil.ServiceUnavailable(fmt.Sprintf("删除 etcd key %s 失败: %v", key, delErr))
	}
	etcdAdminManager.authService.RecordAuditLog(principal.Username, "etcd", "etcd.delete", key, summary, true, fmt.Sprintf("deleted %d keys", deletedTotal), remoteIP)
	return deletedTotal, nil
}

/*
功能: acquireClient 返回复用集群内置 etcd 客户端或按需创建的临时外部端点客户端及清理函数
*/
func (etcdAdminManager *EtcdAdminManager) acquireClient(rawEndpoint string) (*clientv3.Client, string, bool, func(), error) {
	defaultAddr := etcdAdminManager.defaultEndpoint()
	trimmedEndpoint := strings.TrimSpace(rawEndpoint)
	if trimmedEndpoint == "" || trimmedEndpoint == defaultAddr {
		if etcdAdminManager.etcdService == nil || etcdAdminManager.etcdService.Client() == nil {
			return nil, defaultAddr, true, func() {}, httputil.ServiceUnavailable("内置 etcd 客户端未就绪")
		}
		return etcdAdminManager.etcdService.Client(), defaultAddr, true, func() {}, nil
	}

	externalClient, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{trimmedEndpoint},
		DialTimeout: etcdOpTimeout,
	})
	if err != nil {
		return nil, trimmedEndpoint, false, func() {}, httputil.ServiceUnavailable(fmt.Sprintf("连接外部 etcd(%s) 失败: %v", trimmedEndpoint, err))
	}
	cleanup := func() {
		_ = externalClient.Close()
	}
	return externalClient, trimmedEndpoint, false, cleanup, nil
}

/*
功能: defaultEndpoint 返回当前集群配置的首个默认 etcd 端点地址
*/
func (etcdAdminManager *EtcdAdminManager) defaultEndpoint() string {
	if etcdAdminManager.etcdService != nil {
		endpoints := etcdAdminManager.etcdService.Endpoints()
		if len(endpoints) > 0 && strings.TrimSpace(endpoints[0]) != "" {
			return endpoints[0]
		}
	}
	if etcdAdminManager.appConfig != nil && len(etcdAdminManager.appConfig.Etcd.Endpoints) > 0 {
		return etcdAdminManager.appConfig.Etcd.Endpoints[0]
	}
	return "etcd:2379"
}

/*
功能: isDangerKey 判断目标 Key 是否命中集群核心服务发现、热备路由或配置中心托管路径
*/
func (etcdAdminManager *EtcdAdminManager) isDangerKey(key string) bool {
	return strings.Contains(key, dangerNodeSubPath) ||
		strings.Contains(key, dangerRouteSubPath) ||
		strings.Contains(key, dangerConfigSubPath)
}

/*
功能: dangerConfirmMessage 根据命中路径类型返回针对性的二次确认警告文案
*/
func (etcdAdminManager *EtcdAdminManager) dangerConfirmMessage(key string, isPrefix bool) string {
	if strings.Contains(key, dangerConfigSubPath) {
		return fmt.Sprintf("路径 %s 由配置中心托管，直接修改底层 KV 将绕过 YAML 强校验与历史版本记录，建议前往『配置中心』规范编辑", key)
	}
	if isPrefix {
		return fmt.Sprintf("删除 %s（递归=true）属于高危操作，请二次确认", key)
	}
	return fmt.Sprintf("Key %s 属于集群核心运行路径，请二次确认后再提交修改", key)
}

/*
功能: formatBytesHuman 将字节数格式化为易读的 Byte/KB/MB/GB 字符串
*/
func formatBytesHuman(sizeBytes int64) string {
	const (
		kb int64 = 1024
		mb       = 1024 * kb
		gb       = 1024 * mb
	)
	switch {
	case sizeBytes >= gb:
		return fmt.Sprintf("%.2f GB", float64(sizeBytes)/float64(gb))
	case sizeBytes >= mb:
		return fmt.Sprintf("%.2f MB", float64(sizeBytes)/float64(mb))
	case sizeBytes >= kb:
		return fmt.Sprintf("%.1f KB", float64(sizeBytes)/float64(kb))
	default:
		return fmt.Sprintf("%d B", sizeBytes)
	}
}
