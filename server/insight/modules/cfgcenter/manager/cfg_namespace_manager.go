package manager

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/configcenter"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/cfgcenter/model"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

const cfgEtcdOpTimeout = 5 * time.Second //配置中心单次 etcd 操作超时时长

var namespaceIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

/*
配置中心命名空间管理器：负责默认 public 命名空间引导、CRUD 及实时统计各命名空间配置数
*/
type CfgNamespaceManager struct {
	etcdService *etcd.EtcdService `inject:""` //读取 etcd 配置目录统计各命名空间下的实时配置数量
	authService *auth.AuthService `inject:""` //记录命名空间增改删关键操作审计日志
}

/*
功能: BootstrapDefaultNamespace 启动期幂等引导系统内置 public 命名空间
*/
func (cfgNamespaceManager *CfgNamespaceManager) BootstrapDefaultNamespace() error {
	if mongo.Db.DbCfgNamespace == nil {
		return nil
	}
	existing, err := mongo.Db.DbCfgNamespace.FindOne(config.DefaultConfigNamespace)
	if err != nil {
		return fmt.Errorf("query default namespace failed: %w", err)
	}
	if existing != nil {
		return nil
	}
	nowMillis := time.Now().UnixMilli()
	defaultNamespace := &db.DbCfgNamespace{
		ID:          config.DefaultConfigNamespace,
		Name:        "默认命名空间 (public)",
		Description: "系统内置全局默认命名空间，承载全集群常规配置",
		BuiltIn:     true,
		CreatedBy:   "system",
		CreatedAt:   nowMillis,
		UpdatedAt:   nowMillis,
	}
	if _, insertErr := mongo.Db.DbCfgNamespace.Insert(defaultNamespace); insertErr != nil {
		return fmt.Errorf("bootstrap default namespace failed: %w", insertErr)
	}
	return nil
}

/*
功能: EnsureNamespaceExists 校验目标命名空间存在（public 始终合法）
*/
func (cfgNamespaceManager *CfgNamespaceManager) EnsureNamespaceExists(namespaceID string) error {
	trimmedID := strings.TrimSpace(namespaceID)
	if trimmedID == "" {
		return httputil.BadRequest("namespace 不能为空")
	}
	if !namespaceIDPattern.MatchString(trimmedID) {
		return httputil.BadRequest("namespace 格式非法（仅允许小写字母、数字与短横线，长度 1~32）")
	}
	if trimmedID == config.DefaultConfigNamespace {
		return nil
	}
	if mongo.Db.DbCfgNamespace == nil {
		return httputil.ServiceUnavailable("配置中心命名空间数据库未就绪")
	}
	doc, err := mongo.Db.DbCfgNamespace.FindOne(trimmedID)
	if err != nil {
		return httputil.ServiceUnavailable(fmt.Sprintf("查询命名空间 %s 失败: %v", trimmedID, err))
	}
	if doc == nil {
		return httputil.NotFound(fmt.Sprintf("命名空间 %s 不存在", trimmedID))
	}
	return nil
}

/*
功能: HandleListNamespaces 查询全部命名空间并实时融合 etcd 统计生效配置数与默认模板数
*/
func (cfgNamespaceManager *CfgNamespaceManager) HandleListNamespaces() ([]model.CfgNamespaceItem, error) {
	// 1. 从 MongoDB 加载全部已登记命名空间
	if mongo.Db.DbCfgNamespace == nil {
		return nil, httputil.ServiceUnavailable("配置中心命名空间数据库未就绪")
	}
	docs, err := mongo.Db.DbCfgNamespace.FindMany(mongo.All[db.DbCfgNamespace](), mongo.Sort[db.DbCfgNamespace]{}, 0)
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("查询命名空间列表失败: %v", err))
	}

	// 2. 扫描 etcd 配置根前缀，实时统计各命名空间的生效配置数与模板数
	activeCounts := make(map[string]int)
	templateCounts := make(map[string]int)
	if cfgNamespaceManager.etcdService != nil && cfgNamespaceManager.etcdService.Client() != nil {
		keyPrefix := cfgNamespaceManager.etcdService.KeyPrefix()
		rootPrefix := keyPrefix + "/config/"
		opCtx, cancel := context.WithTimeout(context.Background(), cfgEtcdOpTimeout)
		getResp, getErr := cfgNamespaceManager.etcdService.Client().Get(opCtx, rootPrefix, clientv3.WithPrefix(), clientv3.WithKeysOnly())
		cancel()
		if getErr == nil && getResp != nil {
			for _, entryKV := range getResp.Kvs {
				ns, _, dataID, ok := configcenter.ParseConfigKey(keyPrefix, string(entryKV.Key))
				if !ok {
					continue
				}
				if configcenter.IsDefaultTemplateDataID(dataID) {
					templateCounts[ns]++
				} else {
					activeCounts[ns]++
				}
			}
		}
	}

	// 3. 组装视图并按内置优先、创建时间升序排序返回
	items := make([]model.CfgNamespaceItem, 0, len(docs))
	for _, doc := range docs {
		items = append(items, model.CfgNamespaceItem{
			ID:            doc.ID,
			Name:          doc.Name,
			Description:   doc.Description,
			BuiltIn:       doc.BuiltIn,
			ConfigCount:   activeCounts[doc.ID],
			TemplateCount: templateCounts[doc.ID],
			CreatedBy:     doc.CreatedBy,
			CreatedAt:     doc.CreatedAt,
			UpdatedAt:     doc.UpdatedAt,
		})
	}
	sort.Slice(items, func(leftIndex, rightIndex int) bool {
		if items[leftIndex].BuiltIn != items[rightIndex].BuiltIn {
			return items[leftIndex].BuiltIn
		}
		if items[leftIndex].CreatedAt != items[rightIndex].CreatedAt {
			return items[leftIndex].CreatedAt < items[rightIndex].CreatedAt
		}
		return items[leftIndex].ID < items[rightIndex].ID
	})
	return items, nil
}

/*
功能: HandleCreateNamespace 创建新的配置中心命名空间并记录审计日志
*/
func (cfgNamespaceManager *CfgNamespaceManager) HandleCreateNamespace(
	principal *httputil.AdminPrincipal,
	request *model.SaveNamespaceRequest,
	remoteIP string,
) (*model.CfgNamespaceItem, error) {
	// 1. 校验命名空间 ID、展示名与唯一性
	if mongo.Db.DbCfgNamespace == nil {
		return nil, httputil.ServiceUnavailable("配置中心命名空间数据库未就绪")
	}
	namespaceID := strings.TrimSpace(request.ID)
	if !namespaceIDPattern.MatchString(namespaceID) {
		return nil, httputil.BadRequest("命名空间 ID 仅允许小写字母、数字和短横线，且以字母或数字开头（1~32位）")
	}
	name := strings.TrimSpace(request.Name)
	if name == "" {
		name = namespaceID
	}
	existing, err := mongo.Db.DbCfgNamespace.FindOne(namespaceID)
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("校验命名空间失败: %v", err))
	}
	if existing != nil {
		return nil, httputil.Conflict(fmt.Sprintf("命名空间 %s 已存在", namespaceID))
	}

	// 2. 写入 MongoDB 并落库审计日志
	nowMillis := time.Now().UnixMilli()
	doc := &db.DbCfgNamespace{
		ID:          namespaceID,
		Name:        name,
		Description: strings.TrimSpace(request.Description),
		BuiltIn:     false,
		CreatedBy:   principal.Username,
		CreatedAt:   nowMillis,
		UpdatedAt:   nowMillis,
	}
	if _, insertErr := mongo.Db.DbCfgNamespace.Insert(doc); insertErr != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("创建命名空间失败: %v", insertErr))
	}
	cfgNamespaceManager.authService.RecordAuditLog(
		principal.Username,
		"config",
		"config.namespace.create",
		namespaceID,
		fmt.Sprintf("name=%s desc=%s", doc.Name, doc.Description),
		true,
		"ok",
		remoteIP,
	)

	return &model.CfgNamespaceItem{
		ID:          doc.ID,
		Name:        doc.Name,
		Description: doc.Description,
		BuiltIn:     doc.BuiltIn,
		CreatedBy:   doc.CreatedBy,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
	}, nil
}

/*
功能: HandleUpdateNamespace 修改指定命名空间的展示名称与用途说明
*/
func (cfgNamespaceManager *CfgNamespaceManager) HandleUpdateNamespace(
	principal *httputil.AdminPrincipal,
	namespaceID string,
	request *model.SaveNamespaceRequest,
	remoteIP string,
) (*model.CfgNamespaceItem, error) {
	if mongo.Db.DbCfgNamespace == nil {
		return nil, httputil.ServiceUnavailable("配置中心命名空间数据库未就绪")
	}
	trimmedID := strings.TrimSpace(namespaceID)
	existing, err := mongo.Db.DbCfgNamespace.FindOne(trimmedID)
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("查询命名空间失败: %v", err))
	}
	if existing == nil {
		return nil, httputil.NotFound(fmt.Sprintf("命名空间 %s 不存在", trimmedID))
	}

	name := strings.TrimSpace(request.Name)
	if name == "" {
		return nil, httputil.BadRequest("命名空间名称不能为空")
	}
	existing.Name = name
	existing.Description = strings.TrimSpace(request.Description)
	existing.UpdatedAt = time.Now().UnixMilli()
	if err := mongo.Db.DbCfgNamespace.Replace(existing.ID, existing); err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("更新命名空间失败: %v", err))
	}

	cfgNamespaceManager.authService.RecordAuditLog(
		principal.Username,
		"config",
		"config.namespace.update",
		existing.ID,
		fmt.Sprintf("name=%s desc=%s", existing.Name, existing.Description),
		true,
		"ok",
		remoteIP,
	)
	return &model.CfgNamespaceItem{
		ID:          existing.ID,
		Name:        existing.Name,
		Description: existing.Description,
		BuiltIn:     existing.BuiltIn,
		CreatedBy:   existing.CreatedBy,
		CreatedAt:   existing.CreatedAt,
		UpdatedAt:   existing.UpdatedAt,
	}, nil
}

/*
功能: HandleDeleteNamespace 删除空命名空间（禁止删除内置 public 或仍有配置项的命名空间）
*/
func (cfgNamespaceManager *CfgNamespaceManager) HandleDeleteNamespace(
	principal *httputil.AdminPrincipal,
	namespaceID string,
	remoteIP string,
) error {
	// 1. 校验命名空间存在且非内置命名空间
	if mongo.Db.DbCfgNamespace == nil {
		return httputil.ServiceUnavailable("配置中心命名空间数据库未就绪")
	}
	trimmedID := strings.TrimSpace(namespaceID)
	existing, err := mongo.Db.DbCfgNamespace.FindOne(trimmedID)
	if err != nil {
		return httputil.ServiceUnavailable(fmt.Sprintf("查询命名空间失败: %v", err))
	}
	if existing == nil {
		return httputil.NotFound(fmt.Sprintf("命名空间 %s 不存在", trimmedID))
	}
	if existing.BuiltIn || existing.ID == config.DefaultConfigNamespace {
		return httputil.Forbidden("系统内置默认命名空间 public 禁止删除")
	}

	// 2. 校验该命名空间下在 etcd 中已无任何残留配置键
	if cfgNamespaceManager.etcdService != nil && cfgNamespaceManager.etcdService.Client() != nil {
		nsPrefix := configcenter.BuildNamespacePrefix(cfgNamespaceManager.etcdService.KeyPrefix(), trimmedID)
		opCtx, cancel := context.WithTimeout(context.Background(), cfgEtcdOpTimeout)
		countResp, countErr := cfgNamespaceManager.etcdService.Client().Get(opCtx, nsPrefix, clientv3.WithPrefix(), clientv3.WithCountOnly())
		cancel()
		if countErr != nil {
			return httputil.ServiceUnavailable(fmt.Sprintf("检查命名空间下配置失败: %v", countErr))
		}
		if countResp != nil && countResp.Count > 0 {
			return httputil.Conflict(fmt.Sprintf("命名空间 %s 下仍有 %d 个配置/模板，请先清空后再删除", trimmedID, countResp.Count))
		}
	}

	// 3. 删除命名空间元数据并记录审计日志
	if _, err := mongo.Db.DbCfgNamespace.DeleteOne(trimmedID); err != nil {
		return httputil.ServiceUnavailable(fmt.Sprintf("删除命名空间失败: %v", err))
	}
	cfgNamespaceManager.authService.RecordAuditLog(
		principal.Username,
		"config",
		"config.namespace.delete",
		trimmedID,
		"delete empty namespace",
		true,
		"ok",
		remoteIP,
	)
	return nil
}
