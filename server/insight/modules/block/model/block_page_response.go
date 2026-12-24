package model

/*
管理后台封禁分页响应
*/
type BlockPageResponse struct {
	Total    int64       `json:"total"`    //总记录数
	Page     int         `json:"page"`     //当前页码
	PageSize int         `json:"pageSize"` //每页条数
	Items    []BlockItem `json:"items"`    //当前页封禁记录列表
}
