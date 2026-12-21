package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	// ServerModeNormal 常规区服模式（1服/2服）
	ServerModeNormal = "normal"
	// ServerModeKvk KvK 跨服战场模式（1001服）
	ServerModeKvk = "kvk"
)

/*
全局节点部署配置（纯基础设施与网络参数，游戏数值配置统一由 Luban 策划表托管）
*/
type AppConfig struct {
	Node  NodeConfig  `yaml:"node"`  //当前进程节点身份、端口与服号配置段
	Log   LogConfig   `yaml:"log"`   //日志级别与输出配置段
	Etcd  EtcdConfig  `yaml:"etcd"`  //etcd 服务发现相关配置段
	Mongo MongoConfig `yaml:"mongo"` //MongoDB 数据库连接与分库配置段
}

/*
节点角色、端口槽位 ID、业务服号 ServerID、运行模式与端口基准配置
*/
type NodeConfig struct {
	Kind                string `yaml:"kind"`                   //节点类型或对象分类标识
	ID                  int32  `yaml:"id"`                     //实体或 Actor 唯一标识
	ServerID            int32  `yaml:"server_id"`              //游戏服业务服号（1~5 或 1001）
	ServerMode          string `yaml:"server_mode"`            //游戏服运行模式（normal=常规服，kvk=跨服战场服）
	PrivateIP           string `yaml:"private_ip"`             //集群内网 RPC 通信 IP 或容器主机名
	PublicIP            string `yaml:"public_ip"`              //面向客户端展示的公网或宿主机访问 IP
	PortOffset          int32  `yaml:"port_offset"`            //宿主机统一端口偏移量（默认 10000）
	PortalBaseHTTPPort  int32  `yaml:"portal_base_http_port"`  //Portal 入口服基础 HTTP 监听端口
	PortalBaseRPCPort   int32  `yaml:"portal_base_rpc_port"`   //Portal 入口服基础 RPC 监听端口
	GameBaseWSPort      int32  `yaml:"game_base_ws_port"`      //Game 节点基础 WebSocket 对外端口
	GameBaseRPCPort     int32  `yaml:"game_base_rpc_port"`     //Game 节点基础 RPC 监听端口
	CenterBaseRPCPort   int32  `yaml:"center_base_rpc_port"`   //Center 跨服协调服基础 RPC 监听端口
	AllianceBaseRPCPort int32  `yaml:"alliance_base_rpc_port"` //独立联盟服基础 RPC 监听端口
}

/*
日志配置
*/
type LogConfig struct {
	Level  string `yaml:"level"`  //当前等级
	Format string `yaml:"format"` //Format 字段数据
}

/*
etcd v3 服务注册与发现配置
*/
type EtcdConfig struct {
	Endpoints      []string `yaml:"endpoints"`        //etcd 集群节点接入地址列表
	KeyPrefix      string   `yaml:"key_prefix"`       //etcd 服务注册统一路径前缀
	DialTimeoutSec int      `yaml:"dial_timeout_sec"` //DialTimeoutSec 字段数据
	LeaseTTLSec    int64    `yaml:"lease_ttl_sec"`    //etcd 节点健康租约超时时长（秒）
	Username       string   `yaml:"username"`         //玩家登录账号用户名
	Password       string   `yaml:"password"`         //账号登录密码（测试/演示环境使用）
}

/*
MongoDB 严格逻辑分库配置（dbPrefix_global / dbPrefix_alliance / dbPrefix_s<serverId>）
*/
type MongoConfig struct {
	URI               string `yaml:"uri"`                 //MongoDB 连接 URI 地址
	DatabasePrefix    string `yaml:"database_prefix"`     //DatabasePrefix 字段数据
	ConnectTimeoutSec int    `yaml:"connect_timeout_sec"` //ConnectTimeoutSec 字段数据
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
	if strings.TrimSpace(appConfig.Mongo.DatabasePrefix) == "" {
		appConfig.Mongo.DatabasePrefix = "simplegoactor"
	}
	return appConfig, nil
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
}

/*
功能: EffectiveServerID 返回有效业务服号（未指定时回退等于槽位 ID）
*/
func (nodeConfig NodeConfig) EffectiveServerID() int32 {
	if nodeConfig.ServerID > 0 {
		return nodeConfig.ServerID
	}
	return nodeConfig.ID
}

/*
功能: IsKvkMode 返回当前 game 节点是否为 KvK 跨服战场模式
*/
func (nodeConfig NodeConfig) IsKvkMode() bool {
	return strings.EqualFold(strings.TrimSpace(nodeConfig.ServerMode), ServerModeKvk)
}

/*
功能: ListenRPCPort 计算当前节点内部 gRPC 监听端口：baseRpcPort + id - 1（严格使用槽位 ID 防止 serverId=1001 端口撞段）
*/
func (nodeConfig NodeConfig) ListenRPCPort() int32 {
	offset := nodeConfig.ID - 1
	switch nodeConfig.Kind {
	case "portal":
		return nodeConfig.PortalBaseRPCPort + offset
	case "game":
		return nodeConfig.GameBaseRPCPort + offset
	case "center":
		return nodeConfig.CenterBaseRPCPort + offset
	case "alliance":
		return nodeConfig.AllianceBaseRPCPort + offset
	default:
		return 0
	}
}

/*
功能: ListenHTTPPort 计算 Portal 对外 HTTP 监听端口：basePublicPort + id - 1
*/
func (nodeConfig NodeConfig) ListenHTTPPort() int32 {
	if nodeConfig.Kind != "portal" {
		return 0
	}
	return nodeConfig.PortalBaseHTTPPort + (nodeConfig.ID - 1)
}

/*
功能: PublicHTTPPort 计算 etcd 注册的 Portal 对外暴露端口：basePublicPort + portOffset + id - 1
*/
func (nodeConfig NodeConfig) PublicHTTPPort() int32 {
	if nodeConfig.Kind != "portal" {
		return 0
	}
	return nodeConfig.PortalBaseHTTPPort + nodeConfig.PortOffset + (nodeConfig.ID - 1)
}

/*
功能: ListenWSPort 计算 Game 对外 WebSocket 监听端口：basePublicPort + id - 1
*/
func (nodeConfig NodeConfig) ListenWSPort() int32 {
	if nodeConfig.Kind != "game" {
		return 0
	}
	return nodeConfig.GameBaseWSPort + (nodeConfig.ID - 1)
}

/*
功能: PublicWSPort 计算 etcd 注册的 Game 对外暴露 WS 端口：basePublicPort + portOffset + id - 1
*/
func (nodeConfig NodeConfig) PublicWSPort() int32 {
	if nodeConfig.Kind != "game" {
		return 0
	}
	return nodeConfig.GameBaseWSPort + nodeConfig.PortOffset + (nodeConfig.ID - 1)
}

/*
功能: PublicWSURL 返回对外暴露的 WebSocket 直连 URL
*/
func (nodeConfig NodeConfig) PublicWSURL() string {
	return fmt.Sprintf("ws://%s:%d/ws", nodeConfig.PublicIP, nodeConfig.PublicWSPort())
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
