package db

/*
维护期放行白名单文档（位于 simplegoactor_global.db_gm_whitelist，Insight 维护、Portal 与 Game 登录放行校验）
*/
type DbGmWhitelist struct {
	WhitelistID int64  `bson:"_id"` //白名单记录唯一 ID
	TargetType  string //白名单类型（account / ip）
	TargetValue string //目标账号名或 IP 地址
	Remark      string //备注说明（用途/归属人）
	Enabled     bool   //是否启用生效
	ExpireAt    int64  //过期时间戳（毫秒，0 表示永久有效）
	Operator    string //最后操作人 GM 账号
	CreatedAt   int64  //创建时间戳（毫秒）
	UpdatedAt   int64  //最近更新时间戳（毫秒）
}
