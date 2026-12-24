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
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/insight/modules/auth"
	"simplegoactor/server/insight/modules/cfgcenter/model"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

const (
	SyncSourceManaged  = "managed"  //已纳管生效配置（etcd 与 Mongo MD5 一致）
	SyncSourceTemplate = "template" //节点自动上报的 *_default.yml 默认模板
	SyncSourceExternal = "external" //外部直接写入或变更的未同步配置

	CfgOpCreate         = "CREATE"          //新建发布配置
	CfgOpUpdate         = "UPDATE"          //更新发布配置
	CfgOpRollback       = "ROLLBACK"        //历史版本一键回滚
	CfgOpDelete         = "DELETE"          //删除配置（历史留存删前快照）
	CfgOpImport         = "IMPORT"          //批量导入或跨命名空间克隆
	CfgOpPromoteDefault = "PROMOTE_DEFAULT" //基于默认模板一键启用生效配置
)

var (
	cfgGroupPattern  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)
	cfgDataIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
)

/*
配置项核心管理器：实现以 etcd 为唯一事实源的读时融合查询、Schema 强校验、CAS 乐观锁发布、默认模板一键启用与删除
*/
type CfgItemManager struct {
	etcdService         *etcd.EtcdService    `inject:""` //读写配置中心生效态 etcd 键值并执行 CAS 事务
	idService           *id.IDService        `inject:""` //分配全局唯一配置历史快照自增 ID
	authService         *auth.AuthService    `inject:""` //记录每次发布、启用模板与删除操作的审计日志
	cfgNamespaceManager *CfgNamespaceManager `inject:""` //校验目标命名空间存在性
}

/*
功能: cfgItemDocID 生成 db_cfg_item 集合的组合唯一主键 "{namespace}::{group}::{dataId}"
*/
func cfgItemDocID(namespace string, group string, dataID string) string {
	return namespace + "::" + group + "::" + dataID
}

/*
功能: ValidateTriplet 严格校验命名空间、分组与 DataID（要求 .yml/.yaml 后缀）合法性
*/
func ValidateTriplet(namespace string, group string, dataID string) (string, string, string, error) {
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = config.DefaultConfigNamespace
	}
	if !namespaceIDPattern.MatchString(ns) {
		return "", "", "", httputil.BadRequest("namespace 格式非法（仅允许小写字母、数字与短横线）")
	}
	grp := strings.TrimSpace(group)
	if grp == "" {
		grp = config.DefaultConfigGroup
	}
	if !cfgGroupPattern.MatchString(grp) {
		return "", "", "", httputil.BadRequest("group 格式非法（仅允许字母、数字、下划线与短横线，长度 1~64）")
	}
	idVal := strings.TrimSpace(dataID)
	if !cfgDataIDPattern.MatchString(idVal) {
		return "", "", "", httputil.BadRequest("dataId 格式非法（仅允许字母、数字、点、下划线与短横线）")
	}
	lowerID := strings.ToLower(idVal)
	if !strings.HasSuffix(lowerID, ".yml") && !strings.HasSuffix(lowerID, ".yaml") {
		return "", "", "", httputil.BadRequest("dataId 必须统一以 .yml 或 .yaml 结尾")
	}
	return ns, grp, idVal, nil
}

/*
功能: HandleListItems 读时融合（Merge-on-Read）查询指定命名空间的配置列表，自动识别默认模板与外部变更
*/
func (cfgItemManager *CfgItemManager) HandleListItems(
	rawNamespace string,
	rawGroup string,
	rawKeyword string,
	rawTag string,
	includeDefaultTemplates bool,
) ([]model.CfgItemSummary, error) {
	// 1. 归一化查询参数并确认 etcd 客户端可用
	namespace := strings.TrimSpace(rawNamespace)
	if namespace == "" {
		namespace = config.DefaultConfigNamespace
	}
	if cfgItemManager.etcdService == nil || cfgItemManager.etcdService.Client() == nil {
		return nil, httputil.ServiceUnavailable("内置 etcd 客户端未就绪")
	}
	groupFilter := strings.TrimSpace(rawGroup)
	keywordFilter := strings.ToLower(strings.TrimSpace(rawKeyword))
	tagFilter := strings.ToLower(strings.TrimSpace(rawTag))

	// 2. 实时从 etcd 拉取该命名空间下全量配置 KV（唯一事实源）
	keyPrefix := cfgItemManager.etcdService.KeyPrefix()
	nsPrefix := configcenter.BuildNamespacePrefix(keyPrefix, namespace)
	opCtx, cancel := context.WithTimeout(context.Background(), cfgEtcdOpTimeout)
	getResp, err := cfgItemManager.etcdService.Client().Get(
		opCtx,
		nsPrefix,
		clientv3.WithPrefix(),
		clientv3.WithSort(clientv3.SortByKey, clientv3.SortAscend),
	)
	cancel()
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("从 etcd 读取命名空间 %s 配置失败: %v", namespace, err))
	}

	// 3. 批量读取 MongoDB 中该命名空间的元数据文档建立左连接索引
	metaByKey := make(map[string]*db.DbCfgItem)
	if mongo.Db.DbCfgItem != nil {
		schema := mongo.Schema[db.DbCfgItem]()
		metaDocs, mongoErr := mongo.Db.DbCfgItem.FindMany(mongo.Eq(schema, &schema.Namespace, namespace), mongo.Sort[db.DbCfgItem]{}, 0)
		if mongoErr == nil {
			for _, metaDoc := range metaDocs {
				metaByKey[metaDoc.Group+"::"+metaDoc.DataID] = metaDoc
			}
		}
	}

	// 4. 预扫描非模板生效配置集合，用于标记每条 *_default.yml 模板是否已启用生效配置
	activeConfigSet := make(map[string]bool)
	for _, entryKV := range getResp.Kvs {
		_, grp, dataID, ok := configcenter.ParseConfigKey(keyPrefix, string(entryKV.Key))
		if !ok || configcenter.IsDefaultTemplateDataID(dataID) {
			continue
		}
		activeConfigSet[grp+"::"+dataID] = true
	}

	// 5. 逐条执行读时融合并按筛选条件过滤
	items := make([]model.CfgItemSummary, 0, len(getResp.Kvs))
	for _, entryKV := range getResp.Kvs {
		ns, grp, dataID, ok := configcenter.ParseConfigKey(keyPrefix, string(entryKV.Key))
		if !ok {
			continue
		}
		isTemplate := configcenter.IsDefaultTemplateDataID(dataID)
		if isTemplate && !includeDefaultTemplates {
			continue
		}

		liveMD5 := configcenter.ComputeMD5(string(entryKV.Value))
		metaDoc := metaByKey[grp+"::"+dataID]
		schemaInfo, schemaKnown := configcenter.GetSchemaInfo(dataID)

		syncSource := SyncSourceExternal
		var version int64
		format := "yaml"
		description := ""
		tags := make([]string, 0)
		updatedBy := ""
		var updatedAt int64
		hasActiveConfig := false

		if isTemplate {
			syncSource = SyncSourceTemplate
			baseDataID := configcenter.BaseDataIDFromTemplate(dataID)
			hasActiveConfig = activeConfigSet[grp+"::"+baseDataID]
			if schemaKnown {
				description = "[节点上报默认模板] " + schemaInfo.Description
			} else {
				description = "节点启动自动上报的默认配置模板"
			}
		} else if metaDoc != nil {
			if metaDoc.ContentMD5 == liveMD5 {
				syncSource = SyncSourceManaged
			} else {
				syncSource = SyncSourceExternal
			}
			version = metaDoc.Version
			if metaDoc.Format != "" {
				format = metaDoc.Format
			}
			description = metaDoc.Description
			if len(metaDoc.Tags) > 0 {
				tags = append(tags, metaDoc.Tags...)
			}
			updatedBy = metaDoc.UpdatedBy
			updatedAt = metaDoc.UpdatedAt
		} else if schemaKnown {
			description = schemaInfo.Description
		}

		if groupFilter != "" && !strings.EqualFold(grp, groupFilter) {
			continue
		}
		if keywordFilter != "" &&
			!strings.Contains(strings.ToLower(dataID), keywordFilter) &&
			!strings.Contains(strings.ToLower(grp), keywordFilter) &&
			!strings.Contains(strings.ToLower(description), keywordFilter) {
			continue
		}
		if tagFilter != "" && !containsTagIgnoreCase(tags, tagFilter) {
			continue
		}

		items = append(items, model.CfgItemSummary{
			Namespace:         ns,
			Group:             grp,
			DataID:            dataID,
			Format:            format,
			Description:       description,
			Tags:              tags,
			ContentMD5:        liveMD5,
			Version:           version,
			EtcdModRevision:   entryKV.ModRevision,
			HotReloadable:     configcenter.IsHotReloadable(dataID),
			RequireSuperAdmin: configcenter.RequiresSuperAdmin(dataID),
			IsDefaultTemplate: isTemplate,
			HasActiveConfig:   hasActiveConfig,
			SyncSource:        syncSource,
			UpdatedBy:         updatedBy,
			UpdatedAt:         updatedAt,
		})
	}

	// 6. 排序：生效配置优先于默认模板，其次按 Group、DataID 升序
	sort.Slice(items, func(leftIndex, rightIndex int) bool {
		if items[leftIndex].IsDefaultTemplate != items[rightIndex].IsDefaultTemplate {
			return !items[leftIndex].IsDefaultTemplate
		}
		if items[leftIndex].Group != items[rightIndex].Group {
			if items[leftIndex].Group == config.DefaultConfigGroup {
				return true
			}
			if items[rightIndex].Group == config.DefaultConfigGroup {
				return false
			}
			return items[leftIndex].Group < items[rightIndex].Group
		}
		return items[leftIndex].DataID < items[rightIndex].DataID
	})
	return items, nil
}

/*
功能: HandleGetItem 读取单条配置的实时 etcd 正文并与 MongoDB 元数据、Schema 注册表融合返回
*/
func (cfgItemManager *CfgItemManager) HandleGetItem(rawNamespace string, rawGroup string, rawDataID string) (*model.CfgItemDetail, error) {
	namespace, group, dataID, err := ValidateTriplet(rawNamespace, rawGroup, rawDataID)
	if err != nil {
		return nil, err
	}
	if cfgItemManager.etcdService == nil || cfgItemManager.etcdService.Client() == nil {
		return nil, httputil.ServiceUnavailable("内置 etcd 客户端未就绪")
	}

	fullKey := configcenter.BuildConfigKey(cfgItemManager.etcdService.KeyPrefix(), namespace, group, dataID)
	opCtx, cancel := context.WithTimeout(context.Background(), cfgEtcdOpTimeout)
	getResp, err := cfgItemManager.etcdService.Client().Get(opCtx, fullKey)
	cancel()
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("读取 etcd 配置失败: %v", err))
	}
	if len(getResp.Kvs) == 0 {
		return nil, httputil.NotFound(fmt.Sprintf("配置 %s/%s/%s 不存在", namespace, group, dataID))
	}

	entryKV := getResp.Kvs[0]
	content := string(entryKV.Value)
	liveMD5 := configcenter.ComputeMD5(content)
	isTemplate := configcenter.IsDefaultTemplateDataID(dataID)
	schemaInfo, schemaKnown := configcenter.GetSchemaInfo(dataID)

	detail := &model.CfgItemDetail{
		Namespace:         namespace,
		Group:             group,
		DataID:            dataID,
		Format:            "yaml",
		Content:           content,
		Tags:              make([]string, 0),
		ContentMD5:        liveMD5,
		EtcdModRevision:   entryKV.ModRevision,
		HotReloadable:     configcenter.IsHotReloadable(dataID),
		RequireSuperAdmin: configcenter.RequiresSuperAdmin(dataID),
		IsDefaultTemplate: isTemplate,
		SyncSource:        SyncSourceExternal,
		SchemaKnown:       schemaKnown,
		SchemaDescription: schemaInfo.Description,
	}

	if isTemplate {
		detail.SyncSource = SyncSourceTemplate
		if schemaKnown {
			detail.Description = "[节点上报默认模板] " + schemaInfo.Description
		}
		return detail, nil
	}

	if mongo.Db.DbCfgItem != nil {
		metaDoc, metaErr := mongo.Db.DbCfgItem.FindOne(cfgItemDocID(namespace, group, dataID))
		if metaErr == nil && metaDoc != nil {
			detail.Version = metaDoc.Version
			if metaDoc.Format != "" {
				detail.Format = metaDoc.Format
			}
			detail.Description = metaDoc.Description
			if len(metaDoc.Tags) > 0 {
				detail.Tags = append(detail.Tags, metaDoc.Tags...)
			}
			detail.UpdatedBy = metaDoc.UpdatedBy
			detail.UpdatedAt = metaDoc.UpdatedAt
			if metaDoc.ContentMD5 == liveMD5 {
				detail.SyncSource = SyncSourceManaged
			}
		} else if schemaKnown {
			detail.Description = schemaInfo.Description
		}
	}
	return detail, nil
}

/*
功能: HandleValidate 仅执行 YAML 语法与已知 Schema（KnownFields + Validate）预校验，不落盘
*/
func (cfgItemManager *CfgItemManager) HandleValidate(request *model.ValidateCfgRequest) (*model.ValidateCfgResponse, error) {
	dataID := strings.TrimSpace(request.DataID)
	if dataID == "" {
		return nil, httputil.BadRequest("dataId 不能为空")
	}
	schemaInfo, schemaKnown := configcenter.GetSchemaInfo(dataID)
	_, err := configcenter.ValidateYAMLContent(dataID, request.Content, request.ValidateSchema)
	resp := &model.ValidateCfgResponse{
		Valid:             err == nil,
		SchemaKnown:       schemaKnown,
		HotReloadable:     schemaKnown && schemaInfo.HotReloadable,
		RequireSuperAdmin: schemaKnown && schemaInfo.RequireSuperAdmin,
		SchemaDescription: schemaInfo.Description,
	}
	if err != nil {
		resp.ErrorMessage = err.Error()
	}
	return resp, nil
}

/*
功能: HandlePublish 执行配置新建或更新发布（含 RBAC、Schema 强校验、CAS 乐观锁、先写 etcd 后落库 Mongo 与审计）
*/
func (cfgItemManager *CfgItemManager) HandlePublish(
	principal *httputil.AdminPrincipal,
	request *model.PublishCfgRequest,
	remoteIP string,
) (*model.CfgItemDetail, error) {
	return cfgItemManager.PublishInternal(principal, request, "", remoteIP)
}

/*
功能: PublishInternal 供发布、模板启用、回滚、导入与克隆共用的标准化发布管线（etcd 优先，唯一事实源）
*/
func (cfgItemManager *CfgItemManager) PublishInternal(
	principal *httputil.AdminPrincipal,
	request *model.PublishCfgRequest,
	explicitOpType string,
	remoteIP string,
) (*model.CfgItemDetail, error) {
	// 1. 校验三元组、命名空间存在性并禁止直接向 *_default.yml 模板写入
	namespace, group, dataID, err := ValidateTriplet(request.Namespace, request.Group, request.DataID)
	if err != nil {
		return nil, err
	}
	if err := cfgItemManager.cfgNamespaceManager.EnsureNamespaceExists(namespace); err != nil {
		return nil, err
	}
	if configcenter.IsDefaultTemplateDataID(dataID) {
		return nil, httputil.BadRequest("禁止直接编辑 *_default.yml 默认模板，请使用『启用为生效配置』创建对应正式配置")
	}

	// 2. RBAC 权限细分：修改 mongo.yml / insight.yml 等核心基础设施配置强制要求 super_admin
	if configcenter.RequiresSuperAdmin(dataID) && !principal.IsSuperAdmin() {
		return nil, httputil.Forbidden(fmt.Sprintf("修改核心基础设施配置 %s 需要超级管理员（super_admin）权限", dataID))
	}

	// 3. YAML 语法与已知 Schema（KnownFields + Validate）强校验
	validateSchema := true
	if request.ValidateSchema != nil {
		validateSchema = *request.ValidateSchema
	}
	if _, validateErr := configcenter.ValidateYAMLContent(dataID, request.Content, validateSchema); validateErr != nil {
		return nil, httputil.BadRequest(fmt.Sprintf("配置校验失败: %v", validateErr))
	}

	if cfgItemManager.etcdService == nil || cfgItemManager.etcdService.Client() == nil {
		return nil, httputil.ServiceUnavailable("内置 etcd 客户端未就绪")
	}

	// 4. 读取 etcd 与 MongoDB 当前状态，执行 CAS 乐观锁防并发覆盖校验
	fullKey := configcenter.BuildConfigKey(cfgItemManager.etcdService.KeyPrefix(), namespace, group, dataID)
	opCtx, cancel := context.WithTimeout(context.Background(), cfgEtcdOpTimeout)
	getResp, err := cfgItemManager.etcdService.Client().Get(opCtx, fullKey)
	cancel()
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("读取 etcd 当前配置状态失败: %v", err))
	}

	var prevContent string
	var prevEtcdMD5 string
	var prevModRev int64
	etcdExisted := len(getResp.Kvs) > 0
	if etcdExisted {
		prevContent = string(getResp.Kvs[0].Value)
		prevEtcdMD5 = configcenter.ComputeMD5(prevContent)
		prevModRev = getResp.Kvs[0].ModRevision
	}

	var existingMeta *db.DbCfgItem
	if mongo.Db.DbCfgItem != nil {
		existingMeta, _ = mongo.Db.DbCfgItem.FindOne(cfgItemDocID(namespace, group, dataID))
	}
	currentVersion := int64(0)
	if existingMeta != nil {
		currentVersion = existingMeta.Version
	}

	if request.ExpectedVersion != nil && *request.ExpectedVersion != currentVersion {
		return nil, httputil.Conflict(fmt.Sprintf("版本冲突：期望版本 v%d，当前最新版本 v%d，请刷新对比后再发布", *request.ExpectedVersion, currentVersion))
	}
	expectedMD5 := strings.TrimSpace(request.ExpectedMD5)
	if expectedMD5 != "" && etcdExisted && !strings.EqualFold(expectedMD5, prevEtcdMD5) {
		return nil, httputil.Conflict("配置正文已被他人或外部工具修改（MD5 不一致），请刷新获取最新内容后重试")
	}

	// 5. 先写 etcd（使用 ModRevision CAS 事务保证原子性，失败绝不污染 MongoDB）
	putCtx, cancelPut := context.WithTimeout(context.Background(), cfgEtcdOpTimeout)
	var newModRevision int64
	if etcdExisted {
		txnResp, txnErr := cfgItemManager.etcdService.Client().Txn(putCtx).
			If(clientv3.Compare(clientv3.ModRevision(fullKey), "=", prevModRev)).
			Then(clientv3.OpPut(fullKey, request.Content)).
			Commit()
		cancelPut()
		if txnErr != nil {
			return nil, httputil.ServiceUnavailable(fmt.Sprintf("写入 etcd 失败: %v", txnErr))
		}
		if !txnResp.Succeeded {
			return nil, httputil.Conflict("并发写入冲突：etcd 配置在提交瞬间已被更新，请刷新重试")
		}
		newModRevision = txnResp.Header.Revision
	} else {
		putResp, putErr := cfgItemManager.etcdService.Client().Put(putCtx, fullKey, request.Content)
		cancelPut()
		if putErr != nil {
			return nil, httputil.ServiceUnavailable(fmt.Sprintf("写入 etcd 失败: %v", putErr))
		}
		newModRevision = putResp.Header.Revision
	}

	// 6. 写入 MongoDB 元数据（db_cfg_item）、完整历史快照（db_cfg_history）与审计日志
	nowMillis := time.Now().UnixMilli()
	nextVersion := currentVersion + 1
	newMD5 := configcenter.ComputeMD5(request.Content)
	opType := explicitOpType
	if opType == "" {
		if !etcdExisted && existingMeta == nil {
			opType = CfgOpCreate
		} else {
			opType = CfgOpUpdate
		}
	}

	format := strings.TrimSpace(request.Format)
	if format == "" {
		format = "yaml"
	}
	description := strings.TrimSpace(request.Description)
	if description == "" && existingMeta != nil {
		description = existingMeta.Description
	}
	tags := normalizeTags(request.Tags)
	if request.Tags == nil && existingMeta != nil {
		tags = existingMeta.Tags
	}
	createdAt := nowMillis
	if existingMeta != nil && existingMeta.CreatedAt > 0 {
		createdAt = existingMeta.CreatedAt
	}

	if mongo.Db.DbCfgItem != nil {
		metaDoc := &db.DbCfgItem{
			ID:              cfgItemDocID(namespace, group, dataID),
			Namespace:       namespace,
			Group:           group,
			DataID:          dataID,
			Format:          format,
			Description:     description,
			Tags:            tags,
			ContentMD5:      newMD5,
			Version:         nextVersion,
			EtcdModRevision: newModRevision,
			HotReloadable:   configcenter.IsHotReloadable(dataID),
			UpdatedBy:       principal.Username,
			UpdatedAt:       nowMillis,
			CreatedAt:       createdAt,
		}
		if saveErr := mongo.Db.DbCfgItem.Replace(metaDoc.ID, metaDoc); saveErr != nil {
			return nil, httputil.ServiceUnavailable(fmt.Sprintf("etcd 已生效，但写入配置元数据失败: %v", saveErr))
		}
	}

	if mongo.Db.DbCfgHistory != nil {
		historyID, idErr := cfgItemManager.idService.NextCfgHistoryID()
		if idErr == nil {
			historyDoc := &db.DbCfgHistory{
				ID:              historyID,
				Namespace:       namespace,
				Group:           group,
				DataID:          dataID,
				Version:         nextVersion,
				OpType:          opType,
				Content:         request.Content,
				PrevContent:     prevContent,
				ContentMD5:      newMD5,
				EtcdModRevision: newModRevision,
				Remark:          strings.TrimSpace(request.Remark),
				Operator:        principal.Username,
				RemoteIP:        remoteIP,
				CreatedAt:       nowMillis,
			}
			_, _ = mongo.Db.DbCfgHistory.Insert(historyDoc)
		}
	}

	target := fmt.Sprintf("%s/%s/%s", namespace, group, dataID)
	summary := fmt.Sprintf("op=%s version=v%d md5=%s modRev=%d remark=%s", opType, nextVersion, newMD5, newModRevision, strings.TrimSpace(request.Remark))
	cfgItemManager.authService.RecordAuditLog(
		principal.Username,
		"config",
		"config."+strings.ToLower(opType),
		target,
		summary,
		true,
		"ok",
		remoteIP,
	)

	return cfgItemManager.HandleGetItem(namespace, group, dataID)
}

/*
功能: HandlePromoteDefault 基于节点自动上报的 *_default.yml 默认模板一键创建/启用对应生效配置
*/
func (cfgItemManager *CfgItemManager) HandlePromoteDefault(
	principal *httputil.AdminPrincipal,
	request *model.PromoteDefaultRequest,
	remoteIP string,
) (*model.CfgItemDetail, error) {
	// 1. 校验模板三元组并从 etcd 读取模板原文
	namespace, group, templateDataID, err := ValidateTriplet(request.Namespace, request.Group, request.TemplateDataID)
	if err != nil {
		return nil, err
	}
	if !configcenter.IsDefaultTemplateDataID(templateDataID) {
		return nil, httputil.BadRequest("templateDataId 必须是 *_default.yml / *_default.yaml 模板文件")
	}
	if cfgItemManager.etcdService == nil || cfgItemManager.etcdService.Client() == nil {
		return nil, httputil.ServiceUnavailable("内置 etcd 客户端未就绪")
	}

	templateKey := configcenter.BuildConfigKey(cfgItemManager.etcdService.KeyPrefix(), namespace, group, templateDataID)
	opCtx, cancel := context.WithTimeout(context.Background(), cfgEtcdOpTimeout)
	getResp, err := cfgItemManager.etcdService.Client().Get(opCtx, templateKey)
	cancel()
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("读取默认模板失败: %v", err))
	}
	if len(getResp.Kvs) == 0 {
		return nil, httputil.NotFound(fmt.Sprintf("默认模板 %s/%s/%s 不存在", namespace, group, templateDataID))
	}

	// 2. 推导正式生效配置 DataID 并复用标准化发布管线落盘
	activeDataID := configcenter.BaseDataIDFromTemplate(templateDataID)
	targetGroup := strings.TrimSpace(request.TargetGroup)
	if targetGroup == "" {
		targetGroup = group
	}
	content := request.Content
	if strings.TrimSpace(content) == "" {
		content = string(getResp.Kvs[0].Value)
	}
	remark := strings.TrimSpace(request.Remark)
	if remark == "" {
		remark = fmt.Sprintf("基于默认模板 %s 一键启用", templateDataID)
	}
	description := strings.TrimSpace(request.Description)
	if description == "" {
		if schemaInfo, ok := configcenter.GetSchemaInfo(activeDataID); ok {
			description = schemaInfo.Description
		}
	}

	return cfgItemManager.PublishInternal(principal, &model.PublishCfgRequest{
		Namespace:   namespace,
		Group:       targetGroup,
		DataID:      activeDataID,
		Format:      "yaml",
		Content:     content,
		Description: description,
		Tags:        request.Tags,
		Remark:      remark,
	}, CfgOpPromoteDefault, remoteIP)
}

/*
功能: HandleDeleteItem 删除指定配置（删前在 MongoDB 历史表留存 DELETE 快照以支持误删一键恢复）
*/
func (cfgItemManager *CfgItemManager) HandleDeleteItem(
	principal *httputil.AdminPrincipal,
	request *model.DeleteCfgRequest,
	remoteIP string,
) error {
	// 1. 校验三元组并读取删前 etcd 实时正文
	namespace, group, dataID, err := ValidateTriplet(request.Namespace, request.Group, request.DataID)
	if err != nil {
		return err
	}
	if cfgItemManager.etcdService == nil || cfgItemManager.etcdService.Client() == nil {
		return httputil.ServiceUnavailable("内置 etcd 客户端未就绪")
	}

	fullKey := configcenter.BuildConfigKey(cfgItemManager.etcdService.KeyPrefix(), namespace, group, dataID)
	opCtx, cancel := context.WithTimeout(context.Background(), cfgEtcdOpTimeout)
	getResp, err := cfgItemManager.etcdService.Client().Get(opCtx, fullKey)
	cancel()
	if err != nil {
		return httputil.ServiceUnavailable(fmt.Sprintf("查询待删除配置失败: %v", err))
	}
	if len(getResp.Kvs) == 0 {
		return httputil.NotFound(fmt.Sprintf("配置 %s/%s/%s 不存在", namespace, group, dataID))
	}

	prevContent := string(getResp.Kvs[0].Value)
	prevMD5 := configcenter.ComputeMD5(prevContent)
	prevModRev := getResp.Kvs[0].ModRevision

	var currentVersion int64
	if mongo.Db.DbCfgItem != nil {
		if existingMeta, metaErr := mongo.Db.DbCfgItem.FindOne(cfgItemDocID(namespace, group, dataID)); metaErr == nil && existingMeta != nil {
			currentVersion = existingMeta.Version
		}
	}

	// 2. 先删除 etcd 生效键
	delCtx, cancelDel := context.WithTimeout(context.Background(), cfgEtcdOpTimeout)
	_, err = cfgItemManager.etcdService.Client().Delete(delCtx, fullKey)
	cancelDel()
	if err != nil {
		return httputil.ServiceUnavailable(fmt.Sprintf("删除 etcd 配置失败: %v", err))
	}

	// 3. 记录 DELETE 类型历史快照（保留删前正文，支持在历史抽屉一键恢复）并清理元数据
	nowMillis := time.Now().UnixMilli()
	if !configcenter.IsDefaultTemplateDataID(dataID) && mongo.Db.DbCfgHistory != nil {
		if historyID, idErr := cfgItemManager.idService.NextCfgHistoryID(); idErr == nil {
			remark := strings.TrimSpace(request.Remark)
			if remark == "" {
				remark = "删除配置（已留存删前快照用于误删恢复）"
			}
			_, _ = mongo.Db.DbCfgHistory.Insert(&db.DbCfgHistory{
				ID:              historyID,
				Namespace:       namespace,
				Group:           group,
				DataID:          dataID,
				Version:         currentVersion + 1,
				OpType:          CfgOpDelete,
				Content:         prevContent,
				PrevContent:     prevContent,
				ContentMD5:      prevMD5,
				EtcdModRevision: prevModRev,
				Remark:          remark,
				Operator:        principal.Username,
				RemoteIP:        remoteIP,
				CreatedAt:       nowMillis,
			})
		}
	}
	if mongo.Db.DbCfgItem != nil {
		_, _ = mongo.Db.DbCfgItem.DeleteOne(cfgItemDocID(namespace, group, dataID))
	}

	target := fmt.Sprintf("%s/%s/%s", namespace, group, dataID)
	cfgItemManager.authService.RecordAuditLog(
		principal.Username,
		"config",
		"config.delete",
		target,
		fmt.Sprintf("prevMd5=%s remark=%s", prevMD5, strings.TrimSpace(request.Remark)),
		true,
		"ok",
		remoteIP,
	)
	return nil
}

/*
功能: containsTagIgnoreCase 判断标签切片中是否包含目标标签（忽略大小写）
*/
func containsTagIgnoreCase(tags []string, targetTag string) bool {
	for _, item := range tags {
		if strings.EqualFold(strings.TrimSpace(item), targetTag) {
			return true
		}
	}
	return false
}

/*
功能: normalizeTags 清洗并去重配置标签数组
*/
func normalizeTags(rawTags []string) []string {
	if len(rawTags) == 0 {
		return make([]string, 0)
	}
	seen := make(map[string]bool, len(rawTags))
	cleaned := make([]string, 0, len(rawTags))
	for _, rawTag := range rawTags {
		trimmed := strings.TrimSpace(rawTag)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		cleaned = append(cleaned, trimmed)
	}
	return cleaned
}
