package model

/*
超级管理员重置指定 GM 用户密码请求参数
*/
type ResetPasswordRequest struct {
	Username    string `json:"username"`    //待重置密码的目标 GM 用户名
	NewPassword string `json:"newPassword"` //重置后的新密码（不少于 6 位）
}
