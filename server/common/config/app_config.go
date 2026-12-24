package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	ServerModeNormal = "normal" //常规区服模式（1服~5服）
	ServerModeKvk    = "kvk"    //KvK 跨服战场模式（1001服）
)

/*
全局节点部署配置（启动前由 bootstrap.yaml 加载身份与 etcd，接入配置中心后再填充冷/热 YAML 托管段）
*/
type AppConfig struct {
	Node         NodeConfig                  `yaml:"node"`          //当前进程节点身份、端口与服号配置段
	Etcd         EtcdConfig                  `yaml:"etcd"`          //etcd 服务发现与配置中心连接段
	ConfigCenter ConfigCenterBootstrapConfig `yaml:"config_center"` //配置中心命名空间、分组与兜底目录引导段
	Log          LogConfig                   `yaml:"log"`           //日志级别与输出配置段（由 log.yml 托管）
	Mongo        MongoConfig                 `yaml:"mongo"`         //MongoDB 数据库连接与分库配置段（由 mongo.yml 托管）
	Insight      InsightConfig               `yaml:"insight"`       //Insight 运维后台专属配置段（由 insight.yml 托管）
	Debug        DebugConfig                 `yaml:"debug"`         //GM 调试与协议日志配置段（由 debug.yml 托管）
	Deploy       DeployConfig                `yaml:"deploy"`        //区服部署元数据与维护文案段（由 deploy.yml 托管）

	portOffsetOverriddenByEnv bool //标记 RPC_CONFIG_PORT_OFFSET 是否由宿主机环境变量显式覆盖（避免被 net.yml 覆盖）
}

/*
功能: DefaultConfig 返回完整默认配置值
*/
func DefaultConfig() *AppConfig {
	var netDefault NetConfig
	netDefault.ApplyDefaults()
	var mongoDefault MongoConfig
	mongoDefault.ApplyDefaults()
	var insightDefault InsightConfig
	insightDefault.ApplyDefaults()
	var logDefault LogConfig
	logDefault.ApplyDefaults()
	var debugDefault DebugConfig
	debugDefault.ApplyDefaults()
	var deployDefault DeployConfig
	deployDefault.ApplyDefaults()

	bootstrapDefault := ConfigCenterBootstrapConfig{
		Namespace:         DefaultConfigNamespace,
		Group:             DefaultConfigGroup,
		OverrideGroup:     "",
		ConfigDir:         "config",
		RequestTimeoutSec: 5,
	}

	appConfig := &AppConfig{
		Node: NodeConfig{
			Kind:                "game",
			ID:                  1,
			ServerID:            0,
			ServerMode:          ServerModeNormal,
			PrivateIP:           "127.0.0.1",
			PublicIP:            "127.0.0.1",
			PortOffset:          netDefault.PortOffset,
			PortalBaseHTTPPort:  netDefault.PortalBaseHTTPPort,
			PortalBaseRPCPort:   netDefault.PortalBaseRPCPort,
			GameBaseWSPort:      netDefault.GameBaseWSPort,
			GameBaseRPCPort:     netDefault.GameBaseRPCPort,
			CenterBaseRPCPort:   netDefault.CenterBaseRPCPort,
			AllianceBaseRPCPort: netDefault.AllianceBaseRPCPort,
			AllianceShardCount:  netDefault.AllianceShardCount,
			InsightBaseHTTPPort: netDefault.InsightBaseHTTPPort,
			InsightBaseRPCPort:  netDefault.InsightBaseRPCPort,
		},
		Etcd: EtcdConfig{
			Endpoints:      []string{"127.0.0.1:42379"},
			KeyPrefix:      "/simplegoactor",
			DialTimeoutSec: 5,
			LeaseTTLSec:    10,
		},
		ConfigCenter: bootstrapDefault,
		Log:          logDefault,
		Mongo:        mongoDefault,
		Insight:      insightDefault,
		Debug:        debugDefault,
		Deploy:       deployDefault,
	}
	return appConfig
}

/*
功能: LoadBootstrap 纯本地加载 bootstrap.yaml 并应用节点身份与引导类环境变量及 CLI 覆盖（绝不遮蔽配置中心托管业务项）
*/
func LoadBootstrap(bootstrapPath string, overrideKind string, overrideID int32, overrideServerID int32, overrideServerMode string) (*AppConfig, error) {
	// 1. 构建默认配置并按需读取本地 bootstrap.yaml 文件
	appConfig := DefaultConfig()
	trimmedPath := strings.TrimSpace(bootstrapPath)
	if trimmedPath != "" {
		rawBytes, err := os.ReadFile(trimmedPath)
		if err != nil {
			return nil, fmt.Errorf("read bootstrap file %s failed: %w", trimmedPath, err)
		}
		if err := yaml.Unmarshal(rawBytes, appConfig); err != nil {
			return nil, fmt.Errorf("unmarshal bootstrap file %s failed: %w", trimmedPath, err)
		}
		// 若未显式配置 config_dir 且引导文件位于某目录下，自动推导同目录作为本地外部兜底目录
		if strings.TrimSpace(appConfig.ConfigCenter.ConfigDir) == "" || appConfig.ConfigCenter.ConfigDir == "config" {
			parentDir := filepath.Dir(trimmedPath)
			if parentDir != "" && parentDir != "." {
				appConfig.ConfigCenter.ConfigDir = parentDir
			}
		}
	}

	// 2. 仅应用本机引导、网络身份与 etcd 接入类环境变量（不遮蔽远程托管的 mongo/log/debug/deploy/insight）
	applyBootstrapEnvOverrides(appConfig)

	// 3. 应用命令行显式参数覆盖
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

	// 4. 校验节点身份、服号、运行模式与引导段基础合法性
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
	appConfig.ConfigCenter.Normalize()
	return appConfig, nil
}

/*
功能: Load 兼容旧入口别名，转发至 LoadBootstrap
*/
func Load(configPath string, overrideKind string, overrideID int32, overrideServerID int32, overrideServerMode string) (*AppConfig, error) {
	return LoadBootstrap(configPath, overrideKind, overrideID, overrideServerID, overrideServerMode)
}

/*
功能: ApplyNetConfig 将配置中心加载的 net.yml 应用到 AppConfig.Node（保留环境变量显式设置的 RPC_CONFIG_PORT_OFFSET）
*/
func (appConfig *AppConfig) ApplyNetConfig(netConfig NetConfig) {
	if !appConfig.portOffsetOverriddenByEnv {
		appConfig.Node.PortOffset = netConfig.PortOffset
	}
	appConfig.Node.PortalBaseHTTPPort = netConfig.PortalBaseHTTPPort
	appConfig.Node.PortalBaseRPCPort = netConfig.PortalBaseRPCPort
	appConfig.Node.GameBaseWSPort = netConfig.GameBaseWSPort
	appConfig.Node.GameBaseRPCPort = netConfig.GameBaseRPCPort
	appConfig.Node.CenterBaseRPCPort = netConfig.CenterBaseRPCPort
	appConfig.Node.AllianceBaseRPCPort = netConfig.AllianceBaseRPCPort
	appConfig.Node.AllianceShardCount = netConfig.AllianceShardCount
	appConfig.Node.InsightBaseHTTPPort = netConfig.InsightBaseHTTPPort
	appConfig.Node.InsightBaseRPCPort = netConfig.InsightBaseRPCPort
}

/*
功能: isPowerOfTwoInt32 校验分片槽位数是否为 2 的正整数次幂（保证位运算掩码路由正确）
*/
func isPowerOfTwoInt32(value int32) bool {
	return value > 0 && (value&(value-1)) == 0
}

/*
功能: applyBootstrapEnvOverrides 仅读取本机引导、网络身份、etcd 与配置中心接入类环境变量
*/
func applyBootstrapEnvOverrides(appConfig *AppConfig) {
	overrideString(&appConfig.Node.Kind, "NODE_KIND")
	overrideInt32(&appConfig.Node.ID, "NODE_ID")
	overrideInt32(&appConfig.Node.ServerID, "NODE_SERVER_ID")
	overrideString(&appConfig.Node.ServerMode, "NODE_SERVER_MODE")
	overrideString(&appConfig.Node.PrivateIP, "NODE_PRIVATE_IP")
	overrideString(&appConfig.Node.PublicIP, "NODE_PUBLIC_IP")
	if overrideInt32(&appConfig.Node.PortOffset, "RPC_CONFIG_PORT_OFFSET") {
		appConfig.portOffsetOverriddenByEnv = true
	}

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

	overrideString(&appConfig.ConfigCenter.Namespace, "CONFIG_NAMESPACE")
	overrideString(&appConfig.ConfigCenter.Group, "CONFIG_GROUP")
	overrideString(&appConfig.ConfigCenter.OverrideGroup, "CONFIG_OVERRIDE_GROUP")
	overrideString(&appConfig.ConfigCenter.ConfigDir, "CONFIG_DIR")
	overrideInt(&appConfig.ConfigCenter.RequestTimeoutSec, "CONFIG_REQUEST_TIMEOUT_SEC")
}

/*
功能: overrideString 使用环境变量覆盖字符串配置项
*/
func overrideString(target *string, envKey string) bool {
	if envValue, exists := os.LookupEnv(envKey); exists && strings.TrimSpace(envValue) != "" {
		*target = strings.TrimSpace(envValue)
		return true
	}
	return false
}

/*
功能: overrideInt 使用环境变量覆盖整型配置项
*/
func overrideInt(target *int, envKey string) bool {
	if envValue, exists := os.LookupEnv(envKey); exists && strings.TrimSpace(envValue) != "" {
		if parsed, err := strconv.Atoi(strings.TrimSpace(envValue)); err == nil {
			*target = parsed
			return true
		}
	}
	return false
}

/*
功能: overrideInt32 使用环境变量覆盖 32 位整型配置项
*/
func overrideInt32(target *int32, envKey string) bool {
	if envValue, exists := os.LookupEnv(envKey); exists && strings.TrimSpace(envValue) != "" {
		if parsed, err := strconv.ParseInt(strings.TrimSpace(envValue), 10, 32); err == nil {
			*target = int32(parsed)
			return true
		}
	}
	return false
}

/*
功能: overrideInt64 使用环境变量覆盖 64 位整型配置项
*/
func overrideInt64(target *int64, envKey string) bool {
	if envValue, exists := os.LookupEnv(envKey); exists && strings.TrimSpace(envValue) != "" {
		if parsed, err := strconv.ParseInt(strings.TrimSpace(envValue), 10, 64); err == nil {
			*target = parsed
			return true
		}
	}
	return false
}
