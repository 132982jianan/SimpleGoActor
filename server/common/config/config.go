package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// AppConfig 全局节点与业务配置
type AppConfig struct {
	Node   NodeConfig   `yaml:"node"`
	Log    LogConfig    `yaml:"log"`
	Etcd   EtcdConfig   `yaml:"etcd"`
	Mongo  MongoConfig  `yaml:"mongo"`
	Gomoku GomokuConfig `yaml:"gomoku"`
}

// NodeConfig 节点角色、ID、地址与端口基准配置
type NodeConfig struct {
	Kind               string `yaml:"kind"`
	ID                 int32  `yaml:"id"`
	PrivateIP          string `yaml:"private_ip"`
	PublicIP           string `yaml:"public_ip"`
	PortOffset         int32  `yaml:"port_offset"`
	PortalBaseHTTPPort int32  `yaml:"portal_base_http_port"`
	PortalBaseRPCPort  int32  `yaml:"portal_base_rpc_port"`
	GameBaseWSPort     int32  `yaml:"game_base_ws_port"`
	GameBaseRPCPort    int32  `yaml:"game_base_rpc_port"`
	CenterBaseRPCPort  int32  `yaml:"center_base_rpc_port"`
	RoomBaseRPCPort    int32  `yaml:"room_base_rpc_port"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

// EtcdConfig etcd v3 服务注册与发现配置
type EtcdConfig struct {
	Endpoints      []string `yaml:"endpoints"`
	KeyPrefix      string   `yaml:"key_prefix"`
	DialTimeoutSec int      `yaml:"dial_timeout_sec"`
	LeaseTTLSec    int64    `yaml:"lease_ttl_sec"`
	Username       string   `yaml:"username"`
	Password       string   `yaml:"password"`
}

// MongoConfig MongoDB 数据库配置
type MongoConfig struct {
	URI               string `yaml:"uri"`
	Database          string `yaml:"database"`
	ConnectTimeoutSec int    `yaml:"connect_timeout_sec"`
}

// GomokuConfig 五子棋经济与运行时参数配置
type GomokuConfig struct {
	InitBeans             int64 `yaml:"init_beans"`
	InitScore             int32 `yaml:"init_score"`
	DailyClaimBeans       int64 `yaml:"daily_claim_beans"`
	MatchEntryFee         int64 `yaml:"match_entry_fee"`
	ScoreWinDelta         int32 `yaml:"score_win_delta"`
	ScoreLoseDelta        int32 `yaml:"score_lose_delta"`
	PlayerSaveIntervalSec int   `yaml:"player_save_interval_sec"`
	StaleAccountExpireSec int   `yaml:"stale_account_expire_sec"`
	WSReadTimeoutSec      int   `yaml:"ws_read_timeout_sec"`
	WSWriteTimeoutSec     int   `yaml:"ws_write_timeout_sec"`
	RPCCallTimeoutSec     int   `yaml:"rpc_call_timeout_sec"`
}

// DefaultConfig 返回默认配置值
func DefaultConfig() *AppConfig {
	return &AppConfig{
		Node: NodeConfig{
			Kind:               "game",
			ID:                 1,
			PrivateIP:          "127.0.0.1",
			PublicIP:           "127.0.0.1",
			PortOffset:         0,
			PortalBaseHTTPPort: 20000,
			PortalBaseRPCPort:  21000,
			GameBaseWSPort:     20100,
			GameBaseRPCPort:    21200,
			CenterBaseRPCPort:  21300,
			RoomBaseRPCPort:    21400,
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
			Database:          "simple_go_actor",
			ConnectTimeoutSec: 10,
		},
		Gomoku: GomokuConfig{
			InitBeans:             1000,
			InitScore:             1000,
			DailyClaimBeans:       200,
			MatchEntryFee:         50,
			ScoreWinDelta:         10,
			ScoreLoseDelta:        10,
			PlayerSaveIntervalSec: 300,
			StaleAccountExpireSec: 60,
			WSReadTimeoutSec:      30,
			WSWriteTimeoutSec:     20,
			RPCCallTimeoutSec:     10,
		},
	}
}

// Load 加载 YAML 配置文件并应用环境变量和命令行参数覆盖
func Load(configPath string, overrideKind string, overrideID int32) (*AppConfig, error) {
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
	if appConfig.Node.ID <= 0 {
		return nil, fmt.Errorf("node id must be positive integer, got %d", appConfig.Node.ID)
	}
	appConfig.Node.Kind = strings.ToLower(strings.TrimSpace(appConfig.Node.Kind))
	return appConfig, nil
}

func applyEnvOverrides(appConfig *AppConfig) {
	overrideString(&appConfig.Node.Kind, "NODE_KIND")
	overrideInt32(&appConfig.Node.ID, "NODE_ID")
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
	overrideString(&appConfig.Mongo.Database, "MONGO_DATABASE")

	overrideInt64(&appConfig.Gomoku.InitBeans, "GOMOKU_INIT_BEANS")
	overrideInt32(&appConfig.Gomoku.InitScore, "GOMOKU_INIT_SCORE")
	overrideInt64(&appConfig.Gomoku.DailyClaimBeans, "GOMOKU_DAILY_CLAIM_BEANS")
	overrideInt64(&appConfig.Gomoku.MatchEntryFee, "GOMOKU_MATCH_ENTRY_FEE")
	overrideInt(&appConfig.Gomoku.PlayerSaveIntervalSec, "GOMOKU_PLAYER_SAVE_INTERVAL_SEC")
}

// ListenRPCPort 计算当前节点内部 gRPC 监听端口：baseRpcPort + id - 1
func (nodeConfig NodeConfig) ListenRPCPort() int32 {
	offset := nodeConfig.ID - 1
	switch nodeConfig.Kind {
	case "portal":
		return nodeConfig.PortalBaseRPCPort + offset
	case "game":
		return nodeConfig.GameBaseRPCPort + offset
	case "center":
		return nodeConfig.CenterBaseRPCPort + offset
	case "room":
		return nodeConfig.RoomBaseRPCPort + offset
	default:
		return 0
	}
}

// ListenHTTPPort 计算 Portal 对外 HTTP 监听端口：basePublicPort + id - 1
func (nodeConfig NodeConfig) ListenHTTPPort() int32 {
	if nodeConfig.Kind != "portal" {
		return 0
	}
	return nodeConfig.PortalBaseHTTPPort + (nodeConfig.ID - 1)
}

// PublicHTTPPort 计算 etcd 注册的 Portal 对外暴露端口：basePublicPort + portOffset + id - 1
func (nodeConfig NodeConfig) PublicHTTPPort() int32 {
	if nodeConfig.Kind != "portal" {
		return 0
	}
	return nodeConfig.PortalBaseHTTPPort + nodeConfig.PortOffset + (nodeConfig.ID - 1)
}

// ListenWSPort 计算 Game 对外 WebSocket 监听端口：basePublicPort + id - 1
func (nodeConfig NodeConfig) ListenWSPort() int32 {
	if nodeConfig.Kind != "game" {
		return 0
	}
	return nodeConfig.GameBaseWSPort + (nodeConfig.ID - 1)
}

// PublicWSPort 计算 etcd 注册的 Game 对外暴露 WS 端口：basePublicPort + portOffset + id - 1
func (nodeConfig NodeConfig) PublicWSPort() int32 {
	if nodeConfig.Kind != "game" {
		return 0
	}
	return nodeConfig.GameBaseWSPort + nodeConfig.PortOffset + (nodeConfig.ID - 1)
}

func overrideString(target *string, envKey string) {
	if envValue, exists := os.LookupEnv(envKey); exists && strings.TrimSpace(envValue) != "" {
		*target = strings.TrimSpace(envValue)
	}
}

func overrideInt(target *int, envKey string) {
	if envValue, exists := os.LookupEnv(envKey); exists && strings.TrimSpace(envValue) != "" {
		if parsed, err := strconv.Atoi(strings.TrimSpace(envValue)); err == nil {
			*target = parsed
		}
	}
}

func overrideInt32(target *int32, envKey string) {
	if envValue, exists := os.LookupEnv(envKey); exists && strings.TrimSpace(envValue) != "" {
		if parsed, err := strconv.ParseInt(strings.TrimSpace(envValue), 10, 32); err == nil {
			*target = int32(parsed)
		}
	}
}

func overrideInt64(target *int64, envKey string) {
	if envValue, exists := os.LookupEnv(envKey); exists && strings.TrimSpace(envValue) != "" {
		if parsed, err := strconv.ParseInt(strings.TrimSpace(envValue), 10, 64); err == nil {
			*target = parsed
		}
	}
}
