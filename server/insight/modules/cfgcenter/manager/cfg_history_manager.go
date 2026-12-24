package manager

import (
	"fmt"
	"strings"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/db"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/insight/modules/cfgcenter/model"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

/*
配置变更历史管理器：负责分页检索永久留存的发布快照、查看单条历史前后文及一键回滚/误删恢复
*/
type CfgHistoryManager struct {
	cfgItemManager *CfgItemManager `inject:""` //复用标准化配置发布管线执行版本回滚与误删恢复
}

/*
功能: HandleListHistory 分页查询指定配置项（或整个命名空间）的全部历史变更快照
*/
func (cfgHistoryManager *CfgHistoryManager) HandleListHistory(
	rawNamespace string,
	rawGroup string,
	rawDataID string,
	page int,
	pageSize int,
) (*model.CfgHistoryPageResponse, error) {
	// 1. 校验数据库句柄与归一化分页参数
	if mongo.Db.DbCfgHistory == nil {
		return nil, httputil.ServiceUnavailable("配置历史数据库未就绪")
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// 2. 组装过滤条件
	schema := mongo.Schema[db.DbCfgHistory]()
	filters := make([]mongo.Filter[db.DbCfgHistory], 0, 3)
	namespace := strings.TrimSpace(rawNamespace)
	if namespace == "" {
		namespace = config.DefaultConfigNamespace
	}
	filters = append(filters, mongo.Eq(schema, &schema.Namespace, namespace))
	if group := strings.TrimSpace(rawGroup); group != "" {
		filters = append(filters, mongo.Eq(schema, &schema.Group, group))
	}
	if dataID := strings.TrimSpace(rawDataID); dataID != "" {
		filters = append(filters, mongo.Eq(schema, &schema.DataID, dataID))
	}
	combinedFilter := mongo.And(filters...)

	// 3. 统计总数并按创建时间倒序分页拉取历史快照
	totalCount, err := mongo.Db.DbCfgHistory.Count(combinedFilter)
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("统计配置历史总数失败: %v", err))
	}
	skip := int64((page - 1) * pageSize)
	docs, err := mongo.Db.DbCfgHistory.FindPage(
		combinedFilter,
		mongo.SortBy(mongo.Desc(schema, &schema.CreatedAt), mongo.Desc(schema, &schema.Version)),
		skip,
		int64(pageSize),
	)
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("查询配置历史列表失败: %v", err))
	}

	items := make([]model.CfgHistoryItem, 0, len(docs))
	for _, doc := range docs {
		items = append(items, toHistoryItemView(doc))
	}
	return &model.CfgHistoryPageResponse{
		Total:    totalCount,
		Page:     page,
		PageSize: pageSize,
		Items:    items,
	}, nil
}

/*
功能: HandleGetHistoryDetail 按历史记录 ID 获取完整变更前后正文快照
*/
func (cfgHistoryManager *CfgHistoryManager) HandleGetHistoryDetail(historyID int64) (*model.CfgHistoryItem, error) {
	if mongo.Db.DbCfgHistory == nil {
		return nil, httputil.ServiceUnavailable("配置历史数据库未就绪")
	}
	if historyID <= 0 {
		return nil, httputil.BadRequest("historyId 必须为正整数")
	}
	doc, err := mongo.Db.DbCfgHistory.FindOne(historyID)
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("查询历史版本失败: %v", err))
	}
	if doc == nil {
		return nil, httputil.NotFound(fmt.Sprintf("历史版本 #%d 不存在", historyID))
	}
	view := toHistoryItemView(doc)
	return &view, nil
}

/*
功能: HandleRollback 将目标配置一键回滚至指定历史快照版本（同样支持从 DELETE 快照恢复已删配置）
*/
func (cfgHistoryManager *CfgHistoryManager) HandleRollback(
	principal *httputil.AdminPrincipal,
	request *model.RollbackCfgRequest,
	remoteIP string,
) (*model.CfgItemDetail, error) {
	if mongo.Db.DbCfgHistory == nil {
		return nil, httputil.ServiceUnavailable("配置历史数据库未就绪")
	}
	if request.HistoryID <= 0 {
		return nil, httputil.BadRequest("historyId 必须为正整数")
	}
	historyDoc, err := mongo.Db.DbCfgHistory.FindOne(request.HistoryID)
	if err != nil {
		return nil, httputil.ServiceUnavailable(fmt.Sprintf("查询历史快照失败: %v", err))
	}
	if historyDoc == nil {
		return nil, httputil.NotFound(fmt.Sprintf("历史版本 #%d 不存在", request.HistoryID))
	}

	remark := strings.TrimSpace(request.Remark)
	if remark == "" {
		remark = fmt.Sprintf("回滚至历史版本 v%d (#%d)", historyDoc.Version, historyDoc.ID)
	}
	return cfgHistoryManager.cfgItemManager.PublishInternal(principal, &model.PublishCfgRequest{
		Namespace: historyDoc.Namespace,
		Group:     historyDoc.Group,
		DataID:    historyDoc.DataID,
		Format:    "yaml",
		Content:   historyDoc.Content,
		Remark:    remark,
	}, CfgOpRollback, remoteIP)
}

/*
功能: toHistoryItemView 将 DbCfgHistory 文档转换为前端 JSON 视图结构
*/
func toHistoryItemView(doc *db.DbCfgHistory) model.CfgHistoryItem {
	return model.CfgHistoryItem{
		ID:              doc.ID,
		Namespace:       doc.Namespace,
		Group:           doc.Group,
		DataID:          doc.DataID,
		Version:         doc.Version,
		OpType:          doc.OpType,
		Content:         doc.Content,
		PrevContent:     doc.PrevContent,
		ContentMD5:      doc.ContentMD5,
		EtcdModRevision: doc.EtcdModRevision,
		Remark:          doc.Remark,
		Operator:        doc.Operator,
		RemoteIP:        doc.RemoteIP,
		CreatedAt:       doc.CreatedAt,
	}
}
