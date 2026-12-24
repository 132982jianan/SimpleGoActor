package model

/*
etcd 删除单个 Key 或前缀目录请求参数
*/
type EtcdDeleteRequest struct {
	Endpoint      string `json:"endpoint"`      //可选外部 etcd 端点（空则使用集群默认 etcd）
	Key           string `json:"key"`           //待删除的 Key 或目录前缀
	IsPrefix      bool   `json:"isPrefix"`      //true=按前缀递归删除整个子树
	ConfirmDanger bool   `json:"confirmDanger"` //删除集群核心路径时的二次确认标记
}
