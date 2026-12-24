package model

/*
GM 后台登录请求参数
*/
type LoginRequest struct {
	Username string `json:"username"` //GM 登录用户名
	Password string `json:"password"` //GM 登录明文密码
}
