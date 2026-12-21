package model

/*
Portal GM 联盟服热备路由覆写请求载荷（对齐 LF replace_server，如 "1;99|3;1"，传空串表示恢复默认槽位）
*/
type GmAllianceReplaceRequest struct {
	ReplaceSpec string `json:"replaceSpec"` //LF 风格槽位覆写表达式（格式 "slot;targetNodeId|..."，空串表示清空恢复）
}
