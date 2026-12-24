package model

/*
配置历史版本分页响应视图
*/
type CfgHistoryPageResponse struct {
	Total    int64            `json:"total"`    //总记录条数
	Page     int              `json:"page"`     //当前页码
	PageSize int              `json:"pageSize"` //每页条数
	Items    []CfgHistoryItem `json:"items"`    //历史版本列表
}
