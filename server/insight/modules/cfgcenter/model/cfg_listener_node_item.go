package model

/*
单个在线节点的配置监听与生效状态视图（对标 Nacos 监听查询）
*/
type CfgListenerNodeItem struct {
	NodeKind      string `json:"nodeKind"`      //节点类型（portal/game/alliance/center/insight）
	NodeID        int32  `json:"nodeId"`        //节点槽位 ID
	ServerID      int32  `json:"serverId"`      //业务服号
	ProcessName   string `json:"processName"`   //可读进程名（如 game-1001）
	Namespace     string `json:"namespace"`     //节点所属命名空间
	ActiveGroup   string `json:"activeGroup"`   //当前节点实际生效的分组（DEFAULT_GROUP 或 overrideGroup）
	OverrideGroup string `json:"overrideGroup"` //节点专属覆写分组标识
	Source        string `json:"source"`        //生效来源（etcd / local / embed / none）
	ActiveMD5     string `json:"activeMd5"`     //当前节点内存生效正文 MD5
	ModRevision   int64  `json:"modRevision"`   //生效时的 etcd ModRevision
	HotReloadable bool   `json:"hotReloadable"` //是否已注册 Watch 热更新
	LastReloadMs  int64  `json:"lastReloadMs"`  //最后加载/热更时间戳（毫秒）
	LastError     string `json:"lastError"`     //最近一次热更解析或校验失败原因
	SyncStatus    string `json:"syncStatus"`    //同步状态（SYNCED / OVERRIDDEN / OUT_OF_SYNC / LOCAL_FALLBACK / ERROR / UNREACHABLE）
}
