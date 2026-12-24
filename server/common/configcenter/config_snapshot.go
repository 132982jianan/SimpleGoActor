package configcenter

/*
单份配置在当前节点的运行态生效快照（供 NodeRuntimeRpcService.GetConfigSnapshots 实时上报）
*/
type ConfigSnapshot struct {
	Namespace     string //配置所属命名空间
	Group         string //实际生效分组（DEFAULT_GROUP 或单节点/单服覆写分组）
	DataID        string //配置文件名（如 debug.yml）
	Source        string //当前生效来源：etcd | local | embed
	ActiveMD5     string //当前生效正文 32 位小写 MD5
	ModRevision   int64  //etcd ModRevision（本地兜底时为 0）
	HotReloadable bool   //是否已订阅 Watch 热更新
	LastReloadMs  int64  //最后一次加载或热更时间戳（毫秒）
	LastError     string //最近一次热更解析或校验失败原因（正常为空）
}
