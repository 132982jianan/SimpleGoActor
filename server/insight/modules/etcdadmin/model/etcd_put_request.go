package model

/*
etcd 写入或更新单个 Key 请求参数
*/
type EtcdPutRequest struct {
	Endpoint      string `json:"endpoint"`      //可选外部 etcd 端点（空则使用集群默认 etcd）
	Key           string `json:"key"`           //目标 Key 路径
	Value         string `json:"value"`         //待写入的字符串值
	TTL           int64  `json:"ttl"`           //可选租约秒数（>0 时申请 Lease 并绑定写入）
	ConfirmDanger bool   `json:"confirmDanger"` //修改集群核心路径时的二次确认标记
}
