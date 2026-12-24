package model

/*
指定配置在全集群在线节点的监听与生效一致率聚合响应
*/
type CfgListenerResponse struct {
	Namespace       string                `json:"namespace"`       //目标命名空间
	Group           string                `json:"group"`           //目标配置分组
	DataID          string                `json:"dataId"`          //目标配置文件名
	EtcdExists      bool                  `json:"etcdExists"`      //该配置在 etcd 中是否存在生效项
	EtcdMD5         string                `json:"etcdMd5"`         //etcd 中最新生效正文的 MD5
	EtcdModRevision int64                 `json:"etcdModRevision"` //etcd 最新 ModRevision
	HotReloadable   bool                  `json:"hotReloadable"`   //是否支持热更新
	TotalNodes      int                   `json:"totalNodes"`      //纳入统计的在线节点总数
	SyncedNodes     int                   `json:"syncedNodes"`     //与目标配置一致（含合法专属覆写）的节点数
	Nodes           []CfgListenerNodeItem `json:"nodes"`           //各节点监听与生效明细列表
}
