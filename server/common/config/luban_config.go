package config

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"simplegoactor/server/common/di"
	"simplegoactor/server/common/xls"
	configdata "simplegoactor/server/config"
)

var globalConfigSnapshot atomic.Pointer[xls.GlobalConfig]

// Global 返回当前已加载的 Luban GlobalConfig 只读快照（对齐 Kotlin / Java 版静态配置模块读取方式）
func Global() *xls.GlobalConfig {
	snapshot := globalConfigSnapshot.Load()
	if snapshot == nil {
		panic("luban global config not loaded: call ConfigService.Load() during startup")
	}
	return snapshot
}

// ConfigService 全局 Luban 策划配置表加载与热重载服务（对齐 Kotlin / Java 版 ConfigService）
type ConfigService struct {
	mu      sync.Mutex
	jsonDir string
	tables  *xls.Tables
}

// NewConfigService 创建 Luban 策划配置服务
func NewConfigService(jsonDir string) *ConfigService {
	return &ConfigService{jsonDir: jsonDir}
}

// Name 返回服务名称
func (configService *ConfigService) Name() string {
	return "ConfigService"
}

// Order 返回最高基础设施启动优先级，确保 Luban 策划配置先于其他组件就绪
func (configService *ConfigService) Order() int {
	return di.OrderConfig
}

// Init 启动期加载并校验全套 Luban 配置表
func (configService *ConfigService) Init() error {
	return configService.Load()
}

// Start 配置服务已在 Init 阶段就绪
func (configService *ConfigService) Start() error {
	return nil
}

// Stop 配置服务无阻塞资源需要释放
func (configService *ConfigService) Stop() error {
	return nil
}

// Load 加载并校验全套 Luban 导出配置表，成功后原子发布全局只读快照
func (configService *ConfigService) Load() error {
	configService.mu.Lock()
	defer configService.mu.Unlock()

	tables, err := xls.NewTables(configService.loadTableJSON)
	if err != nil {
		return fmt.Errorf("load luban tables failed: %w", err)
	}
	globalCfg := tables.TbGlobalConfig.Get()
	if err := validateGlobalConfig(globalCfg); err != nil {
		return fmt.Errorf("validate luban GlobalConfig failed: %w", err)
	}

	configService.tables = tables
	globalConfigSnapshot.Store(globalCfg)

	slog.Info("luban config loaded",
		"initBeans", globalCfg.InitBeans,
		"initScore", globalCfg.InitScore,
		"dailyClaimBeans", globalCfg.DailyClaimBeans,
		"matchEntryFee", globalCfg.MatchEntryFee,
		"boardSize", globalCfg.BoardSize,
		"defaultSectorId", globalCfg.DefaultSectorId,
	)
	return nil
}

// Reload 热重载全套 Luban 策划表（校验失败时保留旧快照不变，杜绝半截生效）
func (configService *ConfigService) Reload() error {
	return configService.Load()
}

// Tables 返回当前已加载的 Luban Tables 实例
func (configService *ConfigService) Tables() *xls.Tables {
	configService.mu.Lock()
	defer configService.mu.Unlock()
	return configService.tables
}

func (configService *ConfigService) loadTableJSON(tableName string) ([]map[string]interface{}, error) {
	fileName := tableName + ".json"
	rawBytes, source, err := configService.readTableBytes(fileName)
	if err != nil {
		return nil, err
	}

	var records []map[string]interface{}
	if err := json.Unmarshal(rawBytes, &records); err != nil {
		return nil, fmt.Errorf("unmarshal luban json %s (%s) failed: %w", fileName, source, err)
	}
	return records, nil
}

func (configService *ConfigService) readTableBytes(fileName string) ([]byte, string, error) {
	candidates := make([]string, 0, 3)
	if configService.jsonDir != "" {
		candidates = append(candidates, filepath.Join(configService.jsonDir, fileName))
	}
	candidates = append(candidates,
		filepath.Join("config", "json", fileName),
		filepath.Join("..", "config", "json", fileName),
	)

	for _, candidate := range candidates {
		if rawBytes, err := os.ReadFile(candidate); err == nil {
			return rawBytes, candidate, nil
		}
	}

	embeddedPath := "json/" + fileName
	rawBytes, err := configdata.EmbeddedJSONFS.ReadFile(embeddedPath)
	if err != nil {
		return nil, "", fmt.Errorf("luban json file %s not found on disk or embedded fs: %w", fileName, err)
	}
	return rawBytes, "embedded:" + embeddedPath, nil
}

func validateGlobalConfig(globalCfg *xls.GlobalConfig) error {
	if globalCfg == nil {
		return fmt.Errorf("GlobalConfig is nil")
	}
	if globalCfg.InitBeans < 0 {
		return fmt.Errorf("initBeans must be >= 0, got %d", globalCfg.InitBeans)
	}
	if globalCfg.InitScore < 0 {
		return fmt.Errorf("initScore must be >= 0, got %d", globalCfg.InitScore)
	}
	if globalCfg.DailyClaimBeans < 0 {
		return fmt.Errorf("dailyClaimBeans must be >= 0, got %d", globalCfg.DailyClaimBeans)
	}
	if globalCfg.MatchEntryFee < 0 {
		return fmt.Errorf("matchEntryFee must be >= 0, got %d", globalCfg.MatchEntryFee)
	}
	if globalCfg.BoardSize <= 0 {
		return fmt.Errorf("boardSize must be > 0, got %d", globalCfg.BoardSize)
	}
	if globalCfg.DefaultSectorId <= 0 {
		return fmt.Errorf("defaultSectorId must be > 0, got %d", globalCfg.DefaultSectorId)
	}
	if globalCfg.PlayerSaveIntervalSec <= 0 {
		return fmt.Errorf("playerSaveIntervalSec must be > 0, got %d", globalCfg.PlayerSaveIntervalSec)
	}
	if globalCfg.StaleAccountExpireSec <= 0 {
		return fmt.Errorf("staleAccountExpireSec must be > 0, got %d", globalCfg.StaleAccountExpireSec)
	}
	if globalCfg.WsReadTimeoutSec <= 0 {
		return fmt.Errorf("wsReadTimeoutSec must be > 0, got %d", globalCfg.WsReadTimeoutSec)
	}
	if globalCfg.WsWriteTimeoutSec <= 0 {
		return fmt.Errorf("wsWriteTimeoutSec must be > 0, got %d", globalCfg.WsWriteTimeoutSec)
	}
	if globalCfg.RpcCallTimeoutSec <= 0 {
		return fmt.Errorf("rpcCallTimeoutSec must be > 0, got %d", globalCfg.RpcCallTimeoutSec)
	}
	return nil
}
