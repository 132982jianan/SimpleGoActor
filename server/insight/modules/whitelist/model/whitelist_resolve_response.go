package model

/*
按账号名或角色 ID 反查白名单目标账号结果
*/
type WhitelistResolveResponse struct {
	Account string               `json:"account"` //反查命中的真实账号名
	Roles   []WhitelistRoleBrief `json:"roles"`   //该账号下全部角色摘要
}
