package model

/*
etcd 单个 Key 的完整值与租约元数据详情
*/
type EtcdKeyDetail struct {
	Endpoint       string `json:"endpoint"`       //目标 etcd 端点
	Key            string `json:"key"`            //完整 Key 路径
	Value          string `json:"value"`          //当前存储的字符串值
	CreateRevision int64  `json:"createRevision"` //创建版本号
	ModRevision    int64  `json:"modRevision"`    //最近修改版本号
	Version        int64  `json:"version"`        //修改次数
	Lease          int64  `json:"lease"`          //租约 ID（0=无租约）
	TTL            int64  `json:"ttl"`            //剩余存活秒数（0=永久或无租约）
	IsDangerPath   bool   `json:"isDangerPath"`   //是否属于集群核心运行路径（修改/删除需二次确认）
}
