package model

/*
管理后台白名单分页响应
*/
type WhitelistPageResponse struct {
	Total    int64           `json:"total"`    //总记录数
	Page     int             `json:"page"`     //当前页码
	PageSize int             `json:"pageSize"` //每页条数
	Items    []WhitelistItem `json:"items"`    //当前页白名单列表
}
