package model

/*
GM 后台登录成功响应数据
*/
type LoginResponse struct {
	Token     string     `json:"token"`     //JWT Bearer 认证令牌
	ExpiresAt int64      `json:"expiresAt"` //令牌过期时间戳（毫秒）
	User      GmUserView `json:"user"`      //当前登录 GM 账号信息
}
