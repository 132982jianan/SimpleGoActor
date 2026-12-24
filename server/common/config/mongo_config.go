package config

import (
	"fmt"
	"strings"
)

const DataIDMongo = "mongo.yml" //MongoDB 连接与分库配置文件名

/*
MongoDB 严格逻辑分库配置（dbPrefix_global / dbPrefix_alliance / dbPrefix_s<serverId> / dbPrefix_insight）
*/
type MongoConfig struct {
	URI               string `yaml:"uri"`                 //MongoDB 连接 URI 地址
	DatabasePrefix    string `yaml:"database_prefix"`     //四层逻辑分库统一前缀名
	ConnectTimeoutSec int    `yaml:"connect_timeout_sec"` //MongoDB 建连与 Ping 超时秒数
}

/*
功能: DataID 返回对应的配置中心 DataID 文件名
*/
func (mongoConfig MongoConfig) DataID() string {
	return DataIDMongo
}

/*
功能: ApplyDefaults 在反序列化前填充合理默认配置值
*/
func (mongoConfig *MongoConfig) ApplyDefaults() {
	mongoConfig.URI = "mongodb://127.0.0.1:47017"
	mongoConfig.DatabasePrefix = "simplegoactor"
	mongoConfig.ConnectTimeoutSec = 10
}

/*
功能: Validate 校验 MongoDB 配置项合法性
*/
func (mongoConfig MongoConfig) Validate() error {
	if strings.TrimSpace(mongoConfig.URI) == "" {
		return fmt.Errorf("mongo.yml: uri 不能为空")
	}
	if strings.TrimSpace(mongoConfig.DatabasePrefix) == "" {
		return fmt.Errorf("mongo.yml: database_prefix 不能为空")
	}
	if mongoConfig.ConnectTimeoutSec <= 0 || mongoConfig.ConnectTimeoutSec > 120 {
		return fmt.Errorf("mongo.yml: connect_timeout_sec 必须在 1~120 之间，当前值=%d", mongoConfig.ConnectTimeoutSec)
	}
	return nil
}
