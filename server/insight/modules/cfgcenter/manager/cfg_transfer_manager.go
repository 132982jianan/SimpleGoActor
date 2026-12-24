package manager

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/configcenter"
	"simplegoactor/server/common/etcd"
	"simplegoactor/server/insight/modules/cfgcenter/model"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

const (
	TransferPolicyAbort     = "abort"     //遇重中止（先全量检测冲突，有冲突则整体放弃）
	TransferPolicySkip      = "skip"      //跳过已存在的配置
	TransferPolicyOverwrite = "overwrite" //覆盖已有配置并生成 IMPORT 历史快照
)

/*
配置批量导入、ZIP 导出与跨命名空间克隆管理器
*/
type CfgTransferManager struct {
	etcdService         *etcd.EtcdService    `inject:""` //读取导出/克隆源配置及检测冲突存在性
	cfgNamespaceManager *CfgNamespaceManager `inject:""` //校验导入/克隆目标命名空间存在性
	cfgItemManager      *CfgItemManager      `inject:""` //复用标准化发布管线写入配置并留存历史与审计
}

/*
功能: HandleExportZip 将指定命名空间下符合过滤条件的正式配置打包导出为标准 ZIP 字节流（目录结构 {group}/{dataId}）
*/
func (cfgTransferManager *CfgTransferManager) HandleExportZip(
	rawNamespace string,
	rawGroup string,
	rawDataIDs string,
) ([]byte, string, error) {
	// 1. 校验命名空间与 etcd 可用性
	namespace := strings.TrimSpace(rawNamespace)
	if namespace == "" {
		namespace = config.DefaultConfigNamespace
	}
	if cfgTransferManager.etcdService == nil || cfgTransferManager.etcdService.Client() == nil {
		return nil, "", httputil.ServiceUnavailable("内置 etcd 客户端未就绪")
	}

	groupFilter := strings.TrimSpace(rawGroup)
	dataIDSet := parseCSVSet(rawDataIDs)

	// 2. 拉取该命名空间全部生效配置（排除 *_default.yml 模板）
	keyPrefix := cfgTransferManager.etcdService.KeyPrefix()
	nsPrefix := configcenter.BuildNamespacePrefix(keyPrefix, namespace)
	opCtx, cancel := context.WithTimeout(context.Background(), cfgEtcdOpTimeout)
	getResp, err := cfgTransferManager.etcdService.Client().Get(
		opCtx,
		nsPrefix,
		clientv3.WithPrefix(),
		clientv3.WithSort(clientv3.SortByKey, clientv3.SortAscend),
	)
	cancel()
	if err != nil {
		return nil, "", httputil.ServiceUnavailable(fmt.Sprintf("导出查询 etcd 失败: %v", err))
	}

	// 3. 写入内存 ZIP 归档（结构 {group}/{dataId}）
	var zipBuf bytes.Buffer
	zipWriter := zip.NewWriter(&zipBuf)
	exportedCount := 0
	for _, entryKV := range getResp.Kvs {
		_, grp, dataID, ok := configcenter.ParseConfigKey(keyPrefix, string(entryKV.Key))
		if !ok || configcenter.IsDefaultTemplateDataID(dataID) {
			continue
		}
		if groupFilter != "" && !strings.EqualFold(grp, groupFilter) {
			continue
		}
		if len(dataIDSet) > 0 && !dataIDSet[dataID] && !dataIDSet[grp+"/"+dataID] {
			continue
		}
		entryWriter, createErr := zipWriter.Create(grp + "/" + dataID)
		if createErr != nil {
			_ = zipWriter.Close()
			return nil, "", fmt.Errorf("create zip entry failed: %w", createErr)
		}
		if _, writeErr := entryWriter.Write(entryKV.Value); writeErr != nil {
			_ = zipWriter.Close()
			return nil, "", fmt.Errorf("write zip entry failed: %w", writeErr)
		}
		exportedCount++
	}
	if closeErr := zipWriter.Close(); closeErr != nil {
		return nil, "", fmt.Errorf("close zip archive failed: %w", closeErr)
	}
	if exportedCount == 0 {
		return nil, "", httputil.NotFound("未找到可导出的生效配置（*_default.yml 默认模板不参与导出）")
	}

	fileName := fmt.Sprintf("config-%s-%s.zip", namespace, time.Now().Format("20060102-150405"))
	return zipBuf.Bytes(), fileName, nil
}

/*
功能: HandleImport 批量导入 ZIP 归档或单个 .yml/.yaml 文件至目标命名空间（支持 abort/skip/overwrite 策略）
*/
func (cfgTransferManager *CfgTransferManager) HandleImport(
	principal *httputil.AdminPrincipal,
	rawNamespace string,
	rawDefaultGroup string,
	rawPolicy string,
	fileName string,
	fileBytes []byte,
	remoteIP string,
) (*model.ImportCfgResult, error) {
	// 1. 校验命名空间、默认分组与冲突策略
	namespace := strings.TrimSpace(rawNamespace)
	if namespace == "" {
		namespace = config.DefaultConfigNamespace
	}
	if err := cfgTransferManager.cfgNamespaceManager.EnsureNamespaceExists(namespace); err != nil {
		return nil, err
	}
	defaultGroup := strings.TrimSpace(rawDefaultGroup)
	if defaultGroup == "" {
		defaultGroup = config.DefaultConfigGroup
	}
	policy := normalizeTransferPolicy(rawPolicy)

	// 2. 解析上传文件（支持 .zip 批量包或单 .yml/.yaml 文件）
	candidates, err := parseImportCandidates(fileName, fileBytes, defaultGroup)
	if err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		return nil, httputil.BadRequest("上传文件中未包含可导入的 .yml / .yaml 正式配置")
	}

	// 3. 按策略执行冲突检测与批量导入
	return cfgTransferManager.applyTransferCandidates(principal, namespace, policy, candidates, "批量导入", remoteIP)
}

/*
功能: HandleClone 将选中配置项从来源命名空间批量克隆至目标命名空间（支持 abort/skip/overwrite 策略）
*/
func (cfgTransferManager *CfgTransferManager) HandleClone(
	principal *httputil.AdminPrincipal,
	request *model.CloneCfgRequest,
	remoteIP string,
) (*model.ImportCfgResult, error) {
	// 1. 校验来源与目标命名空间
	sourceNS := strings.TrimSpace(request.SourceNamespace)
	targetNS := strings.TrimSpace(request.TargetNamespace)
	if sourceNS == "" || targetNS == "" {
		return nil, httputil.BadRequest("sourceNamespace 与 targetNamespace 均不能为空")
	}
	if sourceNS == targetNS {
		return nil, httputil.BadRequest("来源命名空间与目标命名空间不能相同")
	}
	if err := cfgTransferManager.cfgNamespaceManager.EnsureNamespaceExists(targetNS); err != nil {
		return nil, err
	}
	if len(request.Items) == 0 {
		return nil, httputil.BadRequest("请选择至少一条待克隆的配置")
	}
	if cfgTransferManager.etcdService == nil || cfgTransferManager.etcdService.Client() == nil {
		return nil, httputil.ServiceUnavailable("内置 etcd 客户端未就绪")
	}
	policy := normalizeTransferPolicy(request.Policy)

	// 2. 从来源命名空间逐条拉取实时 YAML 正文
	keyPrefix := cfgTransferManager.etcdService.KeyPrefix()
	candidates := make([]importCandidateEntry, 0, len(request.Items))
	for _, target := range request.Items {
		_, srcGroup, dataID, err := ValidateTriplet(sourceNS, target.Group, target.DataID)
		if err != nil {
			return nil, err
		}
		if configcenter.IsDefaultTemplateDataID(dataID) {
			continue
		}
		srcKey := configcenter.BuildConfigKey(keyPrefix, sourceNS, srcGroup, dataID)
		opCtx, cancel := context.WithTimeout(context.Background(), cfgEtcdOpTimeout)
		getResp, getErr := cfgTransferManager.etcdService.Client().Get(opCtx, srcKey)
		cancel()
		if getErr != nil {
			return nil, httputil.ServiceUnavailable(fmt.Sprintf("读取来源配置 %s 失败: %v", srcKey, getErr))
		}
		if len(getResp.Kvs) == 0 {
			return nil, httputil.NotFound(fmt.Sprintf("来源配置 %s/%s/%s 不存在", sourceNS, srcGroup, dataID))
		}
		dstGroup := strings.TrimSpace(target.TargetGroup)
		if dstGroup == "" {
			dstGroup = srcGroup
		}
		candidates = append(candidates, importCandidateEntry{
			group:   dstGroup,
			dataID:  dataID,
			content: string(getResp.Kvs[0].Value),
		})
	}
	if len(candidates) == 0 {
		return nil, httputil.BadRequest("没有可克隆的正式配置项（*_default.yml 模板不参与克隆）")
	}

	remarkPrefix := fmt.Sprintf("从命名空间 %s 克隆", sourceNS)
	return cfgTransferManager.applyTransferCandidates(principal, targetNS, policy, candidates, remarkPrefix, remoteIP)
}

/*
功能: applyTransferCandidates 执行导入或克隆的冲突预检（abort）与逐条发布汇总
*/
func (cfgTransferManager *CfgTransferManager) applyTransferCandidates(
	principal *httputil.AdminPrincipal,
	targetNamespace string,
	policy string,
	candidates []importCandidateEntry,
	remarkPrefix string,
	remoteIP string,
) (*model.ImportCfgResult, error) {
	if cfgTransferManager.etcdService == nil || cfgTransferManager.etcdService.Client() == nil {
		return nil, httputil.ServiceUnavailable("内置 etcd 客户端未就绪")
	}
	keyPrefix := cfgTransferManager.etcdService.KeyPrefix()

	// 1. abort 策略：先全量检查目标命名空间是否存在任意冲突，有冲突则整体中止不写入任何配置
	if policy == TransferPolicyAbort {
		conflicts := make([]string, 0)
		for _, item := range candidates {
			exists, err := cfgTransferManager.keyExists(configcenter.BuildConfigKey(keyPrefix, targetNamespace, item.group, item.dataID))
			if err != nil {
				return nil, httputil.ServiceUnavailable(fmt.Sprintf("检测配置冲突失败: %v", err))
			}
			if exists {
				conflicts = append(conflicts, item.group+"/"+item.dataID)
			}
		}
		if len(conflicts) > 0 {
			return nil, httputil.Conflict(fmt.Sprintf("遇重中止（abort）：目标命名空间已存在以下配置: %s", strings.Join(conflicts, ", ")))
		}
	}

	// 2. 逐条执行 skip / overwrite 导入并汇总详细报告
	result := &model.ImportCfgResult{
		Policy:  policy,
		Total:   len(candidates),
		Details: make([]model.ImportCfgDetailItem, 0, len(candidates)),
	}
	for _, item := range candidates {
		targetKey := configcenter.BuildConfigKey(keyPrefix, targetNamespace, item.group, item.dataID)
		if policy == TransferPolicySkip {
			exists, checkErr := cfgTransferManager.keyExists(targetKey)
			if checkErr != nil {
				result.Failed++
				result.Details = append(result.Details, model.ImportCfgDetailItem{
					Group:   item.group,
					DataID:  item.dataID,
					Status:  "failed",
					Message: checkErr.Error(),
				})
				continue
			}
			if exists {
				result.Skipped++
				result.Details = append(result.Details, model.ImportCfgDetailItem{
					Group:   item.group,
					DataID:  item.dataID,
					Status:  "skipped",
					Message: "目标配置已存在，按 skip 策略跳过",
				})
				continue
			}
		}

		_, pubErr := cfgTransferManager.cfgItemManager.PublishInternal(principal, &model.PublishCfgRequest{
			Namespace: targetNamespace,
			Group:     item.group,
			DataID:    item.dataID,
			Format:    "yaml",
			Content:   item.content,
			Remark:    remarkPrefix,
		}, CfgOpImport, remoteIP)
		if pubErr != nil {
			result.Failed++
			result.Details = append(result.Details, model.ImportCfgDetailItem{
				Group:   item.group,
				DataID:  item.dataID,
				Status:  "failed",
				Message: pubErr.Error(),
			})
			continue
		}
		result.Imported++
		result.Details = append(result.Details, model.ImportCfgDetailItem{
			Group:   item.group,
			DataID:  item.dataID,
			Status:  "imported",
			Message: "ok",
		})
	}
	return result, nil
}

/*
功能: keyExists 判断指定 etcd 键是否已存在
*/
func (cfgTransferManager *CfgTransferManager) keyExists(fullKey string) (bool, error) {
	opCtx, cancel := context.WithTimeout(context.Background(), cfgEtcdOpTimeout)
	resp, err := cfgTransferManager.etcdService.Client().Get(opCtx, fullKey, clientv3.WithCountOnly())
	cancel()
	if err != nil {
		return false, err
	}
	return resp != nil && resp.Count > 0, nil
}

/*
功能: parseImportCandidates 从上传的 ZIP 归档或单个 YAML 文件解析待导入配置清单
*/
func parseImportCandidates(fileName string, fileBytes []byte, defaultGroup string) ([]importCandidateEntry, error) {
	lowerName := strings.ToLower(strings.TrimSpace(fileName))
	if strings.HasSuffix(lowerName, ".yml") || strings.HasSuffix(lowerName, ".yaml") {
		baseName := path.Base(strings.ReplaceAll(fileName, "\\", "/"))
		if configcenter.IsDefaultTemplateDataID(baseName) {
			return nil, httputil.BadRequest("不允许直接导入 *_default.yml 默认模板文件")
		}
		return []importCandidateEntry{{
			group:   defaultGroup,
			dataID:  baseName,
			content: string(fileBytes),
		}}, nil
	}
	if !strings.HasSuffix(lowerName, ".zip") {
		return nil, httputil.BadRequest("仅支持上传 .zip 归档或单个 .yml / .yaml 配置文件")
	}

	zipReader, err := zip.NewReader(bytes.NewReader(fileBytes), int64(len(fileBytes)))
	if err != nil {
		return nil, httputil.BadRequest(fmt.Sprintf("解析 ZIP 归档失败: %v", err))
	}

	entries := make([]importCandidateEntry, 0, len(zipReader.File))
	for _, zipFile := range zipReader.File {
		if zipFile.FileInfo().IsDir() {
			continue
		}
		cleanPath := strings.TrimPrefix(path.Clean(strings.ReplaceAll(zipFile.Name, "\\", "/")), "/")
		if strings.HasPrefix(cleanPath, "__MACOSX/") || strings.HasPrefix(path.Base(cleanPath), ".") {
			continue
		}
		parts := strings.Split(cleanPath, "/")
		var grp, dataID string
		if len(parts) == 1 {
			grp = defaultGroup
			dataID = parts[0]
		} else {
			grp = parts[len(parts)-2]
			dataID = parts[len(parts)-1]
		}
		lowerDataID := strings.ToLower(dataID)
		if (!strings.HasSuffix(lowerDataID, ".yml") && !strings.HasSuffix(lowerDataID, ".yaml")) || configcenter.IsDefaultTemplateDataID(dataID) {
			continue
		}
		fileReader, openErr := zipFile.Open()
		if openErr != nil {
			return nil, httputil.BadRequest(fmt.Sprintf("读取 ZIP 内文件 %s 失败: %v", zipFile.Name, openErr))
		}
		rawBytes, readErr := io.ReadAll(io.LimitReader(fileReader, 2*1024*1024))
		_ = fileReader.Close()
		if readErr != nil {
			return nil, httputil.BadRequest(fmt.Sprintf("读取 ZIP 内文件 %s 失败: %v", zipFile.Name, readErr))
		}
		entries = append(entries, importCandidateEntry{
			group:   grp,
			dataID:  dataID,
			content: string(rawBytes),
		})
	}
	return entries, nil
}

/*
功能: normalizeTransferPolicy 归一化批量导入与克隆冲突策略（默认 skip）
*/
func normalizeTransferPolicy(rawPolicy string) string {
	switch strings.ToLower(strings.TrimSpace(rawPolicy)) {
	case TransferPolicyAbort:
		return TransferPolicyAbort
	case TransferPolicyOverwrite:
		return TransferPolicyOverwrite
	default:
		return TransferPolicySkip
	}
}

/*
功能: parseCSVSet 解析逗号分隔的配置标识列表为去重集合
*/
func parseCSVSet(rawCSV string) map[string]bool {
	trimmed := strings.TrimSpace(rawCSV)
	if trimmed == "" {
		return nil
	}
	result := make(map[string]bool)
	for _, part := range strings.Split(trimmed, ",") {
		item := strings.TrimSpace(part)
		if item != "" {
			result[item] = true
		}
	}
	return result
}
