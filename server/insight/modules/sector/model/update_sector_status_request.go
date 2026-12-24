package model

/*
更新区服状态与迁入开关请求参数
*/
type UpdateSectorStatusRequest struct {
	Name           *string `json:"name"`           //可选修改区服名称
	Status         *int32  `json:"status"`         //区服状态（1=流畅 2=繁忙 3=维护）
	AllowMigrateIn *bool   `json:"allowMigrateIn"` //是否允许外服玩家永久迁入
}
