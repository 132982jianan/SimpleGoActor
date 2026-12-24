package model

/*
GM 用户修改个人密码请求参数
*/
type ChangePasswordRequest struct {
	OldPassword string `json:"oldPassword"` //当前旧密码
	NewPassword string `json:"newPassword"` //新密码（不少于 6 位）
}
