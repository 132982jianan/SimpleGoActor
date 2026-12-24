package model

/*
更新或清空联盟服热备路由覆写表请求参数
*/
type AllianceReplaceRequest struct {
	ReplaceSpec string `json:"replaceSpec"` //覆写规则（如 "0;99|1;3"，空串表示清空恢复默认槽位）
}
