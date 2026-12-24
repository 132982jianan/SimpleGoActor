package model

/*
etcd 平铺列表模式单条 Key 摘要
*/
type EtcdNodeItem struct {
	Key            string `json:"key"`            //完整 Key 路径
	CreateRevision int64  `json:"createRevision"` //创建版本号
	ModRevision    int64  `json:"modRevision"`    //最近修改版本号
	Version        int64  `json:"version"`        //该 Key 累计修改次数
	Lease          int64  `json:"lease"`          //绑定的租约 ID（0 表示永久无租约）
}
