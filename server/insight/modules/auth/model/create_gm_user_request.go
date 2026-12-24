package model

/*
超级管理员创建新 GM 账号请求参数
*/
type CreateGmUserRequest struct {
	Username string `json:"username"` //新 GM 用户名
	Password string `json:"password"` //初始登录密码（不少于 6 位）
	Role     string `json:"role"`     //分配角色（operator / viewer / super_admin）
	UsedBy   string `json:"usedBy"`   //使用人备注
}
