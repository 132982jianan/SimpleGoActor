package model

/*
Portal 账号登录校验接口请求载荷
*/
type AccountLoginRequest struct {
	Account string `json:"account"` //玩家登录账号名
}
