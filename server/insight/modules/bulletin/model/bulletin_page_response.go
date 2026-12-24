package model

/*
管理后台公告分页查询响应
*/
type BulletinPageResponse struct {
	Total    int64          `json:"total"`    //总条数
	Page     int            `json:"page"`     //当前页码
	PageSize int            `json:"pageSize"` //每页条数
	Items    []BulletinItem `json:"items"`    //当前页公告列表
}
