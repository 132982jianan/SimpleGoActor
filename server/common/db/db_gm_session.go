package db

/*
GM 运维后台在线会话文档（位于 simplegoactor_insight.db_gm_session，配合 JWT 实现服务端强吊销）
*/
type DbGmSession struct {
	SessionID      string `bson:"_id"` //JWT 唯一标识 jti
	Username       string //关联的 GM 登录用户名
	SessionVersion int64  //签发时账号对应的会话版本号
	RemoteIP       string //登录来源客户端 IP
	ExpiresAt      int64  //会话过期时间戳（毫秒）
	CreatedAt      int64  //会话签发时间戳（毫秒）
}
