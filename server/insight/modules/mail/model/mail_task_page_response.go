package model

/*
管理后台邮件调度任务分页响应
*/
type MailTaskPageResponse struct {
	Total    int64          `json:"total"`    //总任务数
	Page     int            `json:"page"`     //当前页码
	PageSize int            `json:"pageSize"` //每页条数
	Items    []MailTaskItem `json:"items"`    //当前页任务列表
}
