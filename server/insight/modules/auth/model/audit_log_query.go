package model

/*
操作审计日志分页查询条件
*/
type AuditLogQuery struct {
	Operator string //按操作人精确过滤
	Module   string //按业务模块精确过滤
	Action   string //按操作动作精确过滤
	Keyword  string //按目标或摘要子串过滤
	Page     int    //页码（从 1 开始）
	PageSize int    //每页条数（默认 20，最大 100）
}
