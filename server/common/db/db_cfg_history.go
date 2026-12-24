package db

/*
配置中心完整发布历史快照文档（位于 simplegoactor_insight.db_cfg_history，永久留存不受 etcd 压缩影响）
*/
type DbCfgHistory struct {
	ID              int64  `bson:"_id"` //全局唯一递增历史记录 ID（来自 DbIdSeq）
	Namespace       string //所属命名空间 ID
	Group           string //所属配置分组
	DataID          string //配置文件名
	Version         int64  //本次变更对应的逻辑版本号
	OpType          string //操作类型（CREATE / UPDATE / ROLLBACK / DELETE / IMPORT / PROMOTE_DEFAULT）
	Content         string //本次变更后的完整 YAML 原文（DELETE 时存删前快照以支持误删恢复）
	PrevContent     string //变更前的完整 YAML 原文（便于直接查看前后 Diff）
	ContentMD5      string //本次快照正文 32 位小写 MD5
	EtcdModRevision int64  //对应 etcd 写入后的 ModRevision
	Remark          string //运维填写的变更说明或回滚来源说明
	Operator        string //执行变更的 GM 用户名
	RemoteIP        string //操作来源客户端 IP
	CreatedAt       int64  //变更发生时间戳（毫秒）
}
