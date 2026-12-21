package config

/*
etcd v3 服务注册与发现配置
*/
type EtcdConfig struct {
	Endpoints      []string `yaml:"endpoints"`        //etcd 集群节点接入地址列表
	KeyPrefix      string   `yaml:"key_prefix"`       //etcd 服务注册统一路径前缀
	DialTimeoutSec int      `yaml:"dial_timeout_sec"` //etcd 客户端建连超时秒数
	LeaseTTLSec    int64    `yaml:"lease_ttl_sec"`    //etcd 节点健康租约超时时长（秒）
	Username       string   `yaml:"username"`         //etcd 鉴权用户名（可选）
	Password       string   `yaml:"password"`         //etcd 鉴权密码（可选）
}
