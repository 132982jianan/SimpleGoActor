package manager

import (
	"log/slog"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"simplegoactor/server/common/db"
	"simplegoactor/server/common/id"
	"simplegoactor/server/common/mongo"
	"simplegoactor/server/insight/modules/auth/model"
	"simplegoactor/server/insight/modules/gateway/httputil"
)

/*
GM 后台操作审计日志管理器，负责审计日志持久化与条件分页检索
*/
type GmAuditManager struct {
	idService *id.IDService `inject:""` //分配全局唯一审计日志自增 ID
}

/*
功能: RecordAuditLog 将一次 GM 关键操作异步安全落库至 simplegoactor_insight.db_gm_operation_log
*/
func (gmAuditManager *GmAuditManager) RecordAuditLog(
	operator string,
	module string,
	action string,
	target string,
	requestSummary string,
	success bool,
	message string,
	remoteIP string,
) {
	if mongo.Db.DbGmOperationLog == nil {
		return
	}
	logID, err := gmAuditManager.idService.NextAuditLogID()
	if err != nil {
		slog.Warn("allocate audit log id failed", "error", err)
		return
	}
	auditDoc := &db.DbGmOperationLog{
		LogID:          logID,
		Operator:       strings.TrimSpace(operator),
		Module:         strings.TrimSpace(module),
		Action:         strings.TrimSpace(action),
		Target:         strings.TrimSpace(target),
		RequestSummary: httputil.TruncateSummary(requestSummary),
		Success:        success,
		Message:        httputil.TruncateSummary(message),
		RemoteIP:       strings.TrimSpace(remoteIP),
		CreatedAt:      time.Now().UnixMilli(),
	}
	if _, err := mongo.Db.DbGmOperationLog.Insert(auditDoc); err != nil {
		slog.Warn("insert gm audit log failed", "action", action, "error", err)
	}
}

/*
功能: HandleQueryAuditLogs 按操作人、模块、动作与关键字分页检索 GM 审计日志
*/
func (gmAuditManager *GmAuditManager) HandleQueryAuditLogs(query model.AuditLogQuery) (*model.AuditLogPageResponse, error) {
	// 1. 校验审计集合句柄与归一化分页参数
	if mongo.Db.DbGmOperationLog == nil {
		return nil, httputil.ServiceUnavailable("audit log db unavailable")
	}
	page := query.Page
	if page <= 0 {
		page = 1
	}
	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// 2. 组装过滤条件
	schema := mongo.Schema[db.DbGmOperationLog]()
	filters := make([]mongo.Filter[db.DbGmOperationLog], 0, 4)
	if operator := strings.TrimSpace(query.Operator); operator != "" {
		filters = append(filters, mongo.Eq(schema, &schema.Operator, operator))
	}
	if module := strings.TrimSpace(query.Module); module != "" {
		filters = append(filters, mongo.Eq(schema, &schema.Module, module))
	}
	if action := strings.TrimSpace(query.Action); action != "" {
		filters = append(filters, mongo.Eq(schema, &schema.Action, action))
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		regexPattern := bson.D{{Key: "$regex", Value: keyword}, {Key: "$options", Value: "i"}}
		filters = append(filters, mongo.Filter[db.DbGmOperationLog]{
			Doc: bson.D{{
				Key: "$or",
				Value: bson.A{
					bson.D{{Key: "Target", Value: regexPattern}},
					bson.D{{Key: "RequestSummary", Value: regexPattern}},
					bson.D{{Key: "Message", Value: regexPattern}},
				},
			}},
		})
	}
	combinedFilter := mongo.And(filters...)

	// 3. 统计总数并按创建时间倒序拉取当前页日志
	totalCount, err := mongo.Db.DbGmOperationLog.Count(combinedFilter)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	skip := int64((page - 1) * pageSize)
	items, err := mongo.Db.DbGmOperationLog.FindPage(
		combinedFilter,
		mongo.SortBy(mongo.Desc(schema, &schema.CreatedAt)),
		skip,
		int64(pageSize),
	)
	if err != nil {
		return nil, httputil.ServiceUnavailable(err.Error())
	}
	if items == nil {
		items = make([]*db.DbGmOperationLog, 0)
	}
	return &model.AuditLogPageResponse{
		Total:    totalCount,
		Page:     page,
		PageSize: pageSize,
		Items:    items,
	}, nil
}
