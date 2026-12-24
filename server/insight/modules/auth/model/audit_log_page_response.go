package model

import "simplegoactor/server/common/db"

/*
操作审计日志分页响应结构
*/
type AuditLogPageResponse struct {
	Total    int64                  `json:"total"`    //符合条件的日志总条数
	Page     int                    `json:"page"`     //当前页码
	PageSize int                    `json:"pageSize"` //每页条数
	Items    []*db.DbGmOperationLog `json:"items"`    //当前页日志列表
}
