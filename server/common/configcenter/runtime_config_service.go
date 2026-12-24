package configcenter

import (
	"fmt"
	"log/slog"
	"sync/atomic"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/logging"
)

/*
动态热更新业务配置托管中心（对标参考版 GameConfigService/GameConfigManager）：
通过 atomic.Pointer[T] 为全进程各 Actor 提供纳秒级无锁只读快照访问，并联动 slog.LevelVar 实现全集群秒级切换日志级别。
*/
type RuntimeConfigService struct {
	configCenterService *ConfigCenterService `inject:""` //加载与 Watch 订阅 log.yml / debug.yml / deploy.yml
	appConfig           *config.AppConfig    `inject:""` //同步初始热更新配置至 AppConfig 并读取本节点身份信息

	logConfig    atomic.Pointer[config.LogConfig]    //最新生效的 log.yml 无锁快照
	debugConfig  atomic.Pointer[config.DebugConfig]  //最新生效的 debug.yml 无锁快照
	deployConfig atomic.Pointer[config.DeployConfig] //最新生效的 deploy.yml 无锁快照
}

/*
功能: NewRuntimeConfigServiceForTest 构造单测用 RuntimeConfigService 实例
*/
func NewRuntimeConfigServiceForTest(configCenterService *ConfigCenterService, appConfig *config.AppConfig) *RuntimeConfigService {
	return &RuntimeConfigService{
		configCenterService: configCenterService,
		appConfig:           appConfig,
	}
}

/*
功能: Name 返回服务名称
*/
func (runtimeConfigService *RuntimeConfigService) Name() string {
	return "RuntimeConfigService"
}

/*
功能: Order 返回热更新配置层启动优先级（-560：紧随 ConfigCenterService(-580) 之后，早于 Luban/Mongo）
*/
func (runtimeConfigService *RuntimeConfigService) Order() int {
	return di.OrderRuntimeConfig
}

/*
功能: Init 首次加载并启动 Watch 订阅 log.yml、debug.yml、deploy.yml，立即应用全局日志级别与输出格式
*/
func (runtimeConfigService *RuntimeConfigService) Init() error {
	// 1. 加载并 Watch log.yml，立即按配置初始化全局 slog（支持后续 LevelVar 热切换）
	logCfg, err := Watch[config.LogConfig](runtimeConfigService.configCenterService, runtimeConfigService.onLogConfigUpdated)
	if err != nil {
		return fmt.Errorf("watch log.yml failed: %w", err)
	}
	runtimeConfigService.logConfig.Store(logCfg)
	if runtimeConfigService.appConfig != nil {
		runtimeConfigService.appConfig.Log = *logCfg
		logging.InitLoggerWithOptions(
			logCfg.Level,
			logCfg.Format,
			logCfg.AddSource,
			runtimeConfigService.appConfig.Node.Kind,
			runtimeConfigService.appConfig.Node.ID,
		)
	} else {
		_ = logging.SetLevel(logCfg.Level)
	}

	// 2. 加载并 Watch debug.yml
	debugCfg, err := Watch[config.DebugConfig](runtimeConfigService.configCenterService, runtimeConfigService.onDebugConfigUpdated)
	if err != nil {
		return fmt.Errorf("watch debug.yml failed: %w", err)
	}
	runtimeConfigService.debugConfig.Store(debugCfg)
	if runtimeConfigService.appConfig != nil {
		runtimeConfigService.appConfig.Debug = *debugCfg
	}

	// 3. 加载并 Watch deploy.yml
	deployCfg, err := Watch[config.DeployConfig](runtimeConfigService.configCenterService, runtimeConfigService.onDeployConfigUpdated)
	if err != nil {
		return fmt.Errorf("watch deploy.yml failed: %w", err)
	}
	runtimeConfigService.deployConfig.Store(deployCfg)
	if runtimeConfigService.appConfig != nil {
		runtimeConfigService.appConfig.Deploy = *deployCfg
	}

	return nil
}

/*
功能: Start 热更新监听已在 Init 阶段就绪
*/
func (runtimeConfigService *RuntimeConfigService) Start() error {
	return nil
}

/*
功能: Stop 热更新 Watch 协程由 ConfigCenterService 统一取消
*/
func (runtimeConfigService *RuntimeConfigService) Stop() error {
	return nil
}

/*
功能: Log 无锁返回当前生效的 LogConfig 快照
*/
func (runtimeConfigService *RuntimeConfigService) Log() *config.LogConfig {
	snapshot := runtimeConfigService.logConfig.Load()
	if snapshot != nil {
		return snapshot
	}
	var fallback config.LogConfig
	fallback.ApplyDefaults()
	return &fallback
}

/*
功能: Debug 无锁返回当前生效的 DebugConfig 快照
*/
func (runtimeConfigService *RuntimeConfigService) Debug() *config.DebugConfig {
	snapshot := runtimeConfigService.debugConfig.Load()
	if snapshot != nil {
		return snapshot
	}
	var fallback config.DebugConfig
	fallback.ApplyDefaults()
	return &fallback
}

/*
功能: Deploy 无锁返回当前生效的 DeployConfig 快照
*/
func (runtimeConfigService *RuntimeConfigService) Deploy() *config.DeployConfig {
	snapshot := runtimeConfigService.deployConfig.Load()
	if snapshot != nil {
		return snapshot
	}
	var fallback config.DeployConfig
	fallback.ApplyDefaults()
	return &fallback
}

/*
功能: onLogConfigUpdated 处理 log.yml 热更新事件，通过 slog.LevelVar 无锁秒级切换全局日志级别
*/
func (runtimeConfigService *RuntimeConfigService) onLogConfigUpdated(nextLogCfg *config.LogConfig) {
	if nextLogCfg == nil {
		return
	}
	runtimeConfigService.logConfig.Store(nextLogCfg)
	if err := logging.SetLevel(nextLogCfg.Level); err != nil {
		slog.Warn("apply hot-reloaded log level failed", "level", nextLogCfg.Level, "error", err)
	}
	slog.Debug("log.yml hot-reload debug probe active", "level", nextLogCfg.Level, "format", nextLogCfg.Format)
}

/*
功能: onDebugConfigUpdated 处理 debug.yml 热更新事件并原子发布新快照
*/
func (runtimeConfigService *RuntimeConfigService) onDebugConfigUpdated(nextDebugCfg *config.DebugConfig) {
	if nextDebugCfg == nil {
		return
	}
	runtimeConfigService.debugConfig.Store(nextDebugCfg)
	slog.Info("debug.yml snapshot updated",
		"gmApiEnable", nextDebugCfg.GmAPIEnable,
		"gmCmdEnable", nextDebugCfg.GmCmdEnable,
		"protocolDetailLogEnable", nextDebugCfg.ProtocolDetailLogEnable,
		"battleDebugLogEnable", nextDebugCfg.BattleDebugLogEnable,
	)
}

/*
功能: onDeployConfigUpdated 处理 deploy.yml 热更新事件并原子发布新快照
*/
func (runtimeConfigService *RuntimeConfigService) onDeployConfigUpdated(nextDeployCfg *config.DeployConfig) {
	if nextDeployCfg == nil {
		return
	}
	runtimeConfigService.deployConfig.Store(nextDeployCfg)
	slog.Info("deploy.yml snapshot updated",
		"sectorNameTemplate", nextDeployCfg.SectorNameTemplate,
		"platformId", nextDeployCfg.PlatformID,
		"minClientVersion", nextDeployCfg.MinClientVersion,
	)
}
