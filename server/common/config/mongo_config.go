package config

/*
MongoDB 严格逻辑分库配置（dbPrefix_global / dbPrefix_alliance / dbPrefix_s<serverId>）
*/
type MongoConfig struct {
	URI               string `yaml:"uri"`                 //MongoDB 连接 URI 地址
	DatabasePrefix    string `yaml:"database_prefix"`     //三层逻辑分库统一前缀名
	ConnectTimeoutSec int    `yaml:"connect_timeout_sec"` //MongoDB 建连与 Ping 超时秒数
}
