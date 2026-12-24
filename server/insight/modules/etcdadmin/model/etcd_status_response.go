package model

/*
etcd 集群健康与元数据状态视图
*/
type EtcdStatusResponse struct {
	Endpoint        string `json:"endpoint"`        //当前查询的目标 etcd 端点地址
	DefaultEndpoint string `json:"defaultEndpoint"` //集群默认内置 etcd 端点地址
	UsingDefault    bool   `json:"usingDefault"`    //当前是否复用本集群内置 EtcdService 连接
	Version         string `json:"version"`         //etcd 服务端版本号
	MemberName      string `json:"memberName"`      //Leader 成员名称
	DbSizeBytes     int64  `json:"dbSizeBytes"`     //etcd 存储文件字节数
	DbSizeHuman     string `json:"dbSizeHuman"`     //格式化后的存储大小字符串
	KeyCount        int64  `json:"keyCount"`        //当前存储的 Key 总数
}
