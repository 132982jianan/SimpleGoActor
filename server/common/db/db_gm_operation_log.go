package db

/*
GM 运维后台关键操作审计日志文档（位于 simplegoactor_insight.db_gm_operation_log）
*/
type DbGmOperationLog struct {
	LogID          int64  `bson:"_id"` //审计日志全局唯一自增 ID
	Operator       string //执行操作的 GM 用户名
	Module         string //业务模块标识（auth / etcd / clock / kvk / alliance_routing / player / sector / user）
	Action         string //具体操作动作（如 etcd.put / etcd.delete / player.grant）
	Target         string //操作目标标识（如 etcd Key 路径、玩家 ID、区服号）
	RequestSummary string //脱敏后的请求摘要文本
	Success        bool   //本次操作是否执行成功
	Message        string //操作结果摘要或错误原因
	RemoteIP       string //操作来源客户端 IP
	CreatedAt      int64  //操作发生时间戳（毫秒）
}
