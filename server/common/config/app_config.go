package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	ServerModeNormal = "normal" //常规区服模式（1服~5服）
	ServerModeKvk    = "kvk"    //KvK 跨服战场模式（1001服）
)

/*
全局节点部署配置（纯基础设施与网络参数，游戏数值配置统一由 Luban 策划表托管）
*/
type AppConfig struct {
	Node    NodeConfig    `yaml:"node"`    //当前进程节点身份、端口与服号配置段
	Log     LogConfig     `yaml:"log"`     //日志级别与输出配置段
	Etcd    EtcdConfig    `yaml:"etcd"`    //etcd 服务发现相关配置段
	Mongo   MongoConfig   `yaml:"mongo"`   //MongoDB 数据库连接与分库配置段
	Insight InsightConfig `yaml:"insight"` //Insight 运维后台专属配置段
}

/*
功能: DefaultConfig 返回默认配置值
*/
func DefaultConfig() *AppConfig {
	return &AppConfig{
		Node: NodeConfig{
			Kind:                "game",
			ID:                  1,
			ServerID:            0,
			ServerMode:          ServerModeNormal,
			PrivateIP:           "127.0.0.1",
			PublicIP:            "127.0.0.1",
			PortOffset:          0,
			PortalBaseHTTPPort:  20000,
			PortalBaseRPCPort:   21000,
			GameBaseWSPort:      20100,
			GameBaseRPCPort:     21200,
			CenterBaseRPCPort:   21300,
			AllianceBaseRPCPort: 21400,
			AllianceShardCount:  4,
			InsightBaseHTTPPort: 20500,
			InsightBaseRPCPort:  21500,
		},
		Log: LogConfig{
			Level:  "info",
			Format: "text",
		},
		Etcd: EtcdConfig{
			Endpoints:      []string{"127.0.0.1:42379"},
			KeyPrefix:      "/simplegoactor",
			DialTimeoutSec: 5,
			LeaseTTLSec:    10,
		},
		Mongo: MongoConfig{
			URI:               "mongodb://127.0.0.1:47017",
			DatabasePrefix:    "simplegoactor",
			ConnectTimeoutSec: 10,
		},
		Insight: InsightConfig{
			AdminDistDir:      "/app/admin_dist",
			JWTSecret:         "simplegoactor-insight-dev-secret",
			JWTExpireHours:    24,
			InitAdminPassword: "admin123",
		},
	}
}

/*
功能: Load 加载 YAML 配置文件并应用环境变量和命令行参数覆盖
*/
func Load(configPath string, overrideKind string, overrideID int32, overrideServerID int32, overrideServerMode string) (*AppConfig, error) {
	appConfig := DefaultConfig()

	if strings.TrimSpace(configPath) != "" {
		rawBytes, err := os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("read config file %s failed: %w", configPath, err)
		}
		if err := yaml.Unmarshal(rawBytes, appConfig); err != nil {
			return nil, fmt.Errorf("unmarshal config file %s failed: %w", configPath, err)
		}
	}

	applyEnvOverrides(appConfig)

	if strings.TrimSpace(overrideKind) != "" {
		appConfig.Node.Kind = strings.ToLower(strings.TrimSpace(overrideKind))
	}
	if overrideID > 0 {
		appConfig.Node.ID = overrideID
	}
	if overrideServerID > 0 {
		appConfig.Node.ServerID = overrideServerID
	}
	if strings.TrimSpace(overrideServerMode) != "" {
		appConfig.Node.ServerMode = strings.ToLower(strings.TrimSpace(overrideServerMode))
	}

	if appConfig.Node.ID <= 0 {
		return nil, fmt.Errorf("node id must be positive integer, got %d", appConfig.Node.ID)
	}
	appConfig.Node.Kind = strings.ToLower(strings.TrimSpace(appConfig.Node.Kind))
	if appConfig.Node.ServerID <= 0 {
		appConfig.Node.ServerID = appConfig.Node.ID
	}
	appConfig.Node.ServerMode = strings.ToLower(strings.TrimSpace(appConfig.Node.ServerMode))
	if appConfig.Node.ServerMode == "" {
		appConfig.Node.ServerMode = ServerModeNormal
	}
	if appConfig.Node.ServerMode != ServerModeNormal && appConfig.Node.ServerMode != ServerModeKvk {
		return nil, fmt.Errorf("unsupported server mode %q (allowed: normal | kvk)", appConfig.Node.ServerMode)
	}
	if appConfig.Node.AllianceShardCount <= 0 {
		appConfig.Node.AllianceShardCount = 4
	}
	if !isPowerOfTwoInt32(appConfig.Node.AllianceShardCount) {
		return nil, fmt.Errorf("node.alliance_shard_count must be power of two (e.g. 1, 2, 4, 8), got %d", appConfig.Node.AllianceShardCount)
	}
	if strings.TrimSpace(appConfig.Mongo.DatabasePrefix) == "" {
		appConfig.Mongo.DatabasePrefix = "simplegoactor"
	}
	return appConfig, nil
}

/*
功能: isPowerOfTwoInt32 校验分片槽位数是否为 2 的正整数次幂（保证位运算掩码路由正确）
*/
func isPowerOfTwoInt32(value int32) bool {
	return value > 0 && (value&(value-1)) == 0
}

/*
功能: applyEnvOverrides 读取进程环境变量覆盖默认 YAML 配置中的端口、地址与节点参数
*/
func applyEnvOverrides(appConfig *AppConfig) {
	overrideString(&appConfig.Node.Kind, "NODE_KIND")
	overrideInt32(&appConfig.Node.ID, "NODE_ID")
	overrideInt32(&appConfig.Node.ServerID, "NODE_SERVER_ID")
	overrideString(&appConfig.Node.ServerMode, "NODE_SERVER_MODE")
	overrideString(&appConfig.Node.PrivateIP, "NODE_PRIVATE_IP")
	overrideString(&appConfig.Node.PublicIP, "NODE_PUBLIC_IP")
	overrideInt32(&appConfig.Node.PortOffset, "RPC_CONFIG_PORT_OFFSET")
	overrideInt32(&appConfig.Node.AllianceShardCount, "ALLIANCE_SHARD_COUNT")

	overrideString(&appConfig.Log.Level, "LOG_LEVEL")
	overrideString(&appConfig.Log.Format, "LOG_FORMAT")

	if endpointsRaw, exists := os.LookupEnv("ETCD_ENDPOINTS"); exists && strings.TrimSpace(endpointsRaw) != "" {
		parts := strings.Split(endpointsRaw, ",")
		endpoints := make([]string, 0, len(parts))
		for _, part := range parts {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				endpoints = append(endpoints, trimmed)
			}
		}
		if len(endpoints) > 0 {
			appConfig.Etcd.Endpoints = endpoints
		}
	}
	overrideString(&appConfig.Etcd.KeyPrefix, "ETCD_KEY_PREFIX")
	overrideInt(&appConfig.Etcd.DialTimeoutSec, "ETCD_DIAL_TIMEOUT_SEC")
	overrideInt64(&appConfig.Etcd.LeaseTTLSec, "ETCD_LEASE_TTL_SEC")
	overrideString(&appConfig.Etcd.Username, "ETCD_USERNAME")
	overrideString(&appConfig.Etcd.Password, "ETCD_PASSWORD")

	overrideString(&appConfig.Mongo.URI, "MONGO_URI")
	overrideString(&appConfig.Mongo.DatabasePrefix, "MONGO_DB_PREFIX")

	overrideString(&appConfig.Insight.AdminDistDir, "INSIGHT_ADMIN_DIST")
	overrideString(&appConfig.Insight.JWTSecret, "INSIGHT_JWT_SECRET")
	overrideInt(&appConfig.Insight.JWTExpireHours, "INSIGHT_JWT_EXPIRE_HOURS")
	overrideString(&appConfig.Insight.InitAdminPassword, "INSIGHT_ADMIN_INIT_PASSWORD")
}

/*
功能: overrideString 使用环境变量覆盖字符串配置项
*/
func overrideString(target *string, envKey string) {
	if envValue, exists := os.LookupEnv(envKey); exists && strings.TrimSpace(envValue) != "" {
		*target = strings.TrimSpace(envValue)
	}
}

/*
功能: overrideInt 使用环境变量覆盖整型配置项
*/
func overrideInt(target *int, envKey string) {
	if envValue, exists := os.LookupEnv(envKey); exists && strings.TrimSpace(envValue) != "" {
		if parsed, err := strconv.Atoi(strings.TrimSpace(envValue)); err == nil {
			*target = parsed
		}
	}
}

/*
功能: overrideInt32 使用环境变量覆盖 32 位整型配置项
*/
func overrideInt32(target *int32, envKey string) {
	if envValue, exists := os.LookupEnv(envKey); exists && strings.TrimSpace(envValue) != "" {
		if parsed, err := strconv.ParseInt(strings.TrimSpace(envValue), 10, 32); err == nil {
			*target = int32(parsed)
		}
	}
}

/*
功能: overrideInt64 使用环境变量覆盖 64 位整型配置项
*/
func overrideInt64(target *int64, envKey string) {
	if envValue, exists := os.LookupEnv(envKey); exists && strings.TrimSpace(envValue) != "" {
		if parsed, err := strconv.ParseInt(strings.TrimSpace(envValue), 10, 64); err == nil {
			*target = parsed
		}
	}
}
