package configcenter

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/di"
	"simplegoactor/server/common/etcd"
	configdata "simplegoactor/server/config"
)

/*
基于 etcd 的 Nacos 风格配置中心客户端服务（Order=-580：在 etcd 连接就绪后冷加载基础设施 YAML，并托管 Watch 热更与运行态快照）
*/
type ConfigCenterService struct {
	appConfig   *config.AppConfig `inject:""`         //读取配置中心命名空间、分组与兜底目录，并将冷加载结果回写至 AppConfig
	etcdService *etcd.EtcdService `inject:"optional"` //复用集群已建立的 etcd v3 长连接（单测可留空并注入 Mock KVStore）

	kvStore       IConfigKVStore                    //底层 KV 读写与 Watch 适配器
	keyPrefix     string                            //etcd 统一前缀（默认 /simplegoactor）
	namespace     string                            //当前节点所属配置中心命名空间
	defaultGroup  string                            //当前节点所属默认共享分组（DEFAULT_GROUP）
	overrideGroup string                            //当前节点专属覆写分组（如 game-1001）
	configDir     string                            //本地外部兜底 YAML 文件目录
	reqTimeout    time.Duration                     //单次 etcd 读取/上报超时时长
	watchCtx      context.Context                   //全部配置热更新 Watch 协程共享上下文
	watchCancel   context.CancelFunc                //停服时一次性取消全部配置 Watch 协程
	snapshots     atomic.Pointer[map[string]ConfigSnapshot] //无锁写时复制快照映射（key 为 dataId）
}

/*
功能: NewConfigCenterServiceForTest 构造可注入内存 Mock KV 存储的配置中心实例（专用于纯单元测试）
*/
func NewConfigCenterServiceForTest(appConfig *config.AppConfig, kvStore IConfigKVStore) *ConfigCenterService {
	service := &ConfigCenterService{
		appConfig: appConfig,
		kvStore:   kvStore,
	}
	service.initMetadata()
	return service
}

/*
功能: Name 返回服务名称
*/
func (configCenterService *ConfigCenterService) Name() string {
	return "ConfigCenterService"
}

/*
功能: Order 返回配置中心启动优先级（-580：在 EtcdClientService(-600) 之后、Mongo/GRPC 之前就绪）
*/
func (configCenterService *ConfigCenterService) Order() int {
	return di.OrderConfigCenter
}

/*
功能: Namespace 返回当前节点所属的配置中心命名空间
*/
func (configCenterService *ConfigCenterService) Namespace() string {
	return configCenterService.namespace
}

/*
功能: DefaultGroup 返回当前节点所属的默认配置分组
*/
func (configCenterService *ConfigCenterService) DefaultGroup() string {
	return configCenterService.defaultGroup
}

/*
功能: OverrideGroup 返回当前节点生效的单节点/单服覆写分组
*/
func (configCenterService *ConfigCenterService) OverrideGroup() string {
	return configCenterService.overrideGroup
}

/*
功能: KeyPrefix 返回配置中心使用的 etcd 根路径前缀
*/
func (configCenterService *ConfigCenterService) KeyPrefix() string {
	return configCenterService.keyPrefix
}

/*
功能: Init 初始化配置中心客户端并冷加载 mongo.yml、net.yml（及 insight 节点的 insight.yml）回写至 AppConfig
*/
func (configCenterService *ConfigCenterService) Init() error {
	// 1. 初始化命名空间/分组元数据与底层 etcd KV 适配器
	configCenterService.initMetadata()
	if configCenterService.kvStore == nil && configCenterService.etcdService != nil && configCenterService.etcdService.Client() != nil {
		configCenterService.kvStore = NewEtcdConfigKVStore(configCenterService.etcdService.Client())
	}

	// 2. 冷加载 mongo.yml 并回填至 AppConfig.Mongo
	mongoCfg, err := Load[config.MongoConfig](configCenterService)
	if err != nil {
		return fmt.Errorf("load mongo.yml failed: %w", err)
	}
	configCenterService.appConfig.Mongo = *mongoCfg

	// 3. 冷加载 net.yml 并回填至 AppConfig.Node（保留宿主机 RPC_CONFIG_PORT_OFFSET 覆盖）
	netCfg, err := Load[config.NetConfig](configCenterService)
	if err != nil {
		return fmt.Errorf("load net.yml failed: %w", err)
	}
	configCenterService.appConfig.ApplyNetConfig(*netCfg)

	// 4. Insight 节点额外冷加载 insight.yml 回填至 AppConfig.Insight
	if strings.EqualFold(strings.TrimSpace(configCenterService.appConfig.Node.Kind), string(etcd.NodeKindInsight)) {
		insightCfg, insightErr := Load[config.InsightConfig](configCenterService)
		if insightErr != nil {
			return fmt.Errorf("load insight.yml failed: %w", insightErr)
		}
		configCenterService.appConfig.Insight = *insightCfg
	}

	slog.Info("config center cold configs loaded",
		"namespace", configCenterService.namespace,
		"group", configCenterService.defaultGroup,
		"overrideGroup", configCenterService.overrideGroup,
		"mongoUri", configCenterService.appConfig.Mongo.URI,
		"allianceShardCount", configCenterService.appConfig.Node.AllianceShardCount,
	)
	return nil
}

/*
功能: Start 配置中心已在 Init 阶段就绪
*/
func (configCenterService *ConfigCenterService) Start() error {
	return nil
}

/*
功能: Stop 优雅取消全部配置中心 Watch 协程
*/
func (configCenterService *ConfigCenterService) Stop() error {
	if configCenterService.watchCancel != nil {
		configCenterService.watchCancel()
	}
	return nil
}

/*
功能: Snapshots 无锁返回当前节点全部已加载配置的运行态快照列表（按 DataID 升序）
*/
func (configCenterService *ConfigCenterService) Snapshots() []ConfigSnapshot {
	snapshotMapPtr := configCenterService.snapshots.Load()
	if snapshotMapPtr == nil || len(*snapshotMapPtr) == 0 {
		return nil
	}
	result := make([]ConfigSnapshot, 0, len(*snapshotMapPtr))
	for _, snapshot := range *snapshotMapPtr {
		result = append(result, snapshot)
	}
	sort.Slice(result, func(leftIndex, rightIndex int) bool {
		return result[leftIndex].DataID < result[rightIndex].DataID
	})
	return result
}

/*
功能: LoadLocal 纯本地加载指定配置文件（优先级：外部目录 > embed.FS 内嵌默认，绝不访问或上报 etcd）
*/
func LoadLocal[T IYamlConfig](configDir string) (*T, string, error) {
	var zeroConfig T
	dataID := zeroConfig.DataID()
	rawYAML, source, err := readLocalOrEmbedYAML(configDir, dataID)
	if err != nil {
		return nil, "", err
	}
	parsed, err := DecodeAndValidate[T](rawYAML)
	if err != nil {
		return nil, source, fmt.Errorf("validate local config %s (%s) failed: %w", dataID, source, err)
	}
	return parsed, source, nil
}

/*
功能: Load 按三层优先级（etcd 专属覆写组 > etcd 默认组 > 本地目录 > embed.FS）加载强类型配置，远程缺失时自动 CAS 上报 *_default.yml 模板
*/
func Load[T IYamlConfig](configCenterService *ConfigCenterService) (*T, error) {
	return loadInternal[T](configCenterService, false)
}

/*
功能: Watch 先加载初始配置并注册 Watch 协程监听默认组与专属覆写组变更（校验失败时严格保留旧快照绝不覆盖）
*/
func Watch[T IYamlConfig](configCenterService *ConfigCenterService, onUpdate func(*T)) (*T, error) {
	// 1. 执行初始加载并标记该配置支持运行期热更新
	initialCfg, err := loadInternal[T](configCenterService, true)
	if err != nil {
		return nil, err
	}

	// 2. 若底层 KV 存储可用，监听默认组与可选专属覆写组对应的 etcd 键
	if configCenterService.kvStore == nil {
		return initialCfg, nil
	}
	var zeroConfig T
	dataID := zeroConfig.DataID()
	callback := buildReloadCallback[T](configCenterService, dataID, onUpdate)

	defaultKey := BuildConfigKey(configCenterService.keyPrefix, configCenterService.namespace, configCenterService.defaultGroup, dataID)
	configCenterService.kvStore.WatchKey(configCenterService.watchCtx, defaultKey, callback)
	if configCenterService.hasDistinctOverrideGroup() {
		overrideKey := BuildConfigKey(configCenterService.keyPrefix, configCenterService.namespace, configCenterService.overrideGroup, dataID)
		configCenterService.kvStore.WatchKey(configCenterService.watchCtx, overrideKey, callback)
	}
	return initialCfg, nil
}

/*
功能: buildReloadCallback 构造指定配置类型与 DataID 的 Watch 重载回调函数
*/
func buildReloadCallback[T IYamlConfig](
	configCenterService *ConfigCenterService,
	dataID string,
	onUpdate func(*T),
) func() {
	return func() {
		reloadWatchedConfig[T](configCenterService, dataID, onUpdate)
	}
}

/*
功能: loadInternal 执行单次按优先级解析与快照记录，并在远程缺失时自动上报 *_default.yml 模板
*/
func loadInternal[T IYamlConfig](configCenterService *ConfigCenterService, hotReloadable bool) (*T, error) {
	var zeroConfig T
	dataID := zeroConfig.DataID()

	rawYAML, activeGroup, source, modRevision, err := configCenterService.resolveRawConfig(dataID)
	if err != nil {
		return nil, err
	}
	parsed, err := DecodeAndValidate[T](rawYAML)
	if err != nil {
		return nil, fmt.Errorf("validate config %s (source=%s, group=%s) failed: %w", dataID, source, activeGroup, err)
	}

	// 命中本地/内嵌兜底时，通过 CAS 事务自动上报 *_default.yml 模板（绝不覆盖已有模板）
	if source != ConfigSourceEtcd {
		configCenterService.uploadDefaultTemplateIfAbsent(dataID, rawYAML)
	}

	configCenterService.storeSnapshot(ConfigSnapshot{
		Namespace:     configCenterService.namespace,
		Group:         activeGroup,
		DataID:        dataID,
		Source:        source,
		ActiveMD5:     ComputeMD5(rawYAML),
		ModRevision:   modRevision,
		HotReloadable: hotReloadable,
		LastReloadMs:  time.Now().UnixMilli(),
		LastError:     "",
	})
	slog.Info("config loaded",
		"dataId", dataID,
		"namespace", configCenterService.namespace,
		"group", activeGroup,
		"source", source,
		"modRevision", modRevision,
		"hotReloadable", hotReloadable,
	)
	return parsed, nil
}

/*
功能: reloadWatchedConfig 响应 Watch 事件重新按优先级求值并热更新配置，解析/校验失败时保留旧值并记录 LastError
*/
func reloadWatchedConfig[T IYamlConfig](configCenterService *ConfigCenterService, dataID string, onUpdate func(*T)) {
	rawYAML, activeGroup, source, modRevision, err := configCenterService.resolveRawConfig(dataID)
	if err != nil {
		configCenterService.recordSnapshotError(dataID, err.Error())
		slog.Error("reload config failed to read source, keeping previous snapshot",
			"dataId", dataID,
			"error", err,
		)
		return
	}

	parsed, err := DecodeAndValidate[T](rawYAML)
	if err != nil {
		configCenterService.recordSnapshotError(dataID, err.Error())
		slog.Error("reload config validation failed, keeping previous snapshot",
			"dataId", dataID,
			"group", activeGroup,
			"source", source,
			"error", err,
		)
		return
	}

	nextMD5 := ComputeMD5(rawYAML)
	if onUpdate != nil {
		onUpdate(parsed)
	}
	configCenterService.storeSnapshot(ConfigSnapshot{
		Namespace:     configCenterService.namespace,
		Group:         activeGroup,
		DataID:        dataID,
		Source:        source,
		ActiveMD5:     nextMD5,
		ModRevision:   modRevision,
		HotReloadable: true,
		LastReloadMs:  time.Now().UnixMilli(),
		LastError:     "",
	})
	slog.Info("config hot-reloaded",
		"dataId", dataID,
		"namespace", configCenterService.namespace,
		"group", activeGroup,
		"source", source,
		"modRevision", modRevision,
		"md5", nextMD5,
	)
}

/*
功能: initMetadata 归一化当前节点的命名空间、分组、专属覆写组与本地兜底目录
*/
func (configCenterService *ConfigCenterService) initMetadata() {
	if configCenterService.appConfig == nil {
		configCenterService.appConfig = config.DefaultConfig()
	}
	configCenterService.appConfig.ConfigCenter.Normalize()

	prefix := strings.TrimRight(strings.TrimSpace(configCenterService.appConfig.Etcd.KeyPrefix), "/")
	if prefix == "" {
		prefix = "/simplegoactor"
	}
	configCenterService.keyPrefix = prefix
	configCenterService.namespace = configCenterService.appConfig.ConfigCenter.Namespace
	configCenterService.defaultGroup = configCenterService.appConfig.ConfigCenter.Group
	configCenterService.overrideGroup = configCenterService.appConfig.ConfigCenter.EffectiveOverrideGroup(configCenterService.appConfig.Node)
	configCenterService.configDir = configCenterService.appConfig.ConfigCenter.ConfigDir
	configCenterService.reqTimeout = time.Duration(configCenterService.appConfig.ConfigCenter.RequestTimeoutSec) * time.Second
	if configCenterService.reqTimeout <= 0 {
		configCenterService.reqTimeout = 5 * time.Second
	}
	if configCenterService.watchCtx == nil {
		configCenterService.watchCtx, configCenterService.watchCancel = context.WithCancel(context.Background())
	}
	if configCenterService.snapshots.Load() == nil {
		emptyMap := make(map[string]ConfigSnapshot)
		configCenterService.snapshots.Store(&emptyMap)
	}
}

/*
功能: hasDistinctOverrideGroup 判断当前节点是否具备区别于默认分组的专属覆写分组
*/
func (configCenterService *ConfigCenterService) hasDistinctOverrideGroup() bool {
	return configCenterService.overrideGroup != "" && configCenterService.overrideGroup != configCenterService.defaultGroup
}

/*
功能: resolveRawConfig 按优先级（etcd overrideGroup > etcd defaultGroup > 外部目录 > embed.FS）获取配置原文
*/
func (configCenterService *ConfigCenterService) resolveRawConfig(dataID string) (string, string, string, int64, error) {
	// 1. 优先尝试从 etcd 读取专属覆写分组（如 game-1001/debug.yml）
	if configCenterService.kvStore != nil && configCenterService.hasDistinctOverrideGroup() {
		overrideKey := BuildConfigKey(configCenterService.keyPrefix, configCenterService.namespace, configCenterService.overrideGroup, dataID)
		getCtx, cancel := context.WithTimeout(context.Background(), configCenterService.reqTimeout)
		overrideResp, err := configCenterService.kvStore.Get(getCtx, overrideKey)
		cancel()
		if err != nil {
			slog.Warn("read override config from etcd failed, falling back", "key", overrideKey, "error", err)
		} else if overrideResp.Found {
			return overrideResp.Value, configCenterService.overrideGroup, ConfigSourceEtcd, overrideResp.ModRevision, nil
		}
	}

	// 2. 次优先从 etcd 读取默认共享分组（DEFAULT_GROUP/{dataId}）
	if configCenterService.kvStore != nil {
		defaultKey := BuildConfigKey(configCenterService.keyPrefix, configCenterService.namespace, configCenterService.defaultGroup, dataID)
		getCtx, cancel := context.WithTimeout(context.Background(), configCenterService.reqTimeout)
		defaultResp, err := configCenterService.kvStore.Get(getCtx, defaultKey)
		cancel()
		if err != nil {
			slog.Warn("read default config from etcd failed, falling back to local", "key", defaultKey, "error", err)
		} else if defaultResp.Found {
			return defaultResp.Value, configCenterService.defaultGroup, ConfigSourceEtcd, defaultResp.ModRevision, nil
		}
	}

	// 3. 远程未配置生效项时，依次回退外部挂载目录与 Go embed.FS 内嵌默认文件
	rawYAML, source, err := readLocalOrEmbedYAML(configCenterService.configDir, dataID)
	if err != nil {
		return "", configCenterService.defaultGroup, "", 0, err
	}
	return rawYAML, configCenterService.defaultGroup, source, 0, nil
}

/*
功能: uploadDefaultTemplateIfAbsent 通过 etcd CAS 事务原子上报 {stem}_default.yml 默认模板
*/
func (configCenterService *ConfigCenterService) uploadDefaultTemplateIfAbsent(dataID string, rawYAML string) {
	if configCenterService.kvStore == nil || IsDefaultTemplateDataID(dataID) {
		return
	}
	templateDataID := DefaultTemplateDataID(dataID)
	templateKey := BuildConfigKey(configCenterService.keyPrefix, configCenterService.namespace, configCenterService.defaultGroup, templateDataID)

	putCtx, cancel := context.WithTimeout(context.Background(), configCenterService.reqTimeout)
	created, err := configCenterService.kvStore.PutIfAbsent(putCtx, templateKey, rawYAML)
	cancel()
	if err != nil {
		slog.Warn("upload default config template to etcd failed", "key", templateKey, "error", err)
		return
	}
	if created {
		slog.Info("uploaded default config template to etcd", "key", templateKey)
	}
}

/*
功能: storeSnapshot 无锁 CAS 更新配置运行态快照映射
*/
func (configCenterService *ConfigCenterService) storeSnapshot(snapshot ConfigSnapshot) {
	for {
		oldPtr := configCenterService.snapshots.Load()
		nextMap := make(map[string]ConfigSnapshot)
		if oldPtr != nil {
			for key, val := range *oldPtr {
				nextMap[key] = val
			}
		}
		nextMap[snapshot.DataID] = snapshot
		if configCenterService.snapshots.CompareAndSwap(oldPtr, &nextMap) {
			return
		}
	}
}

/*
功能: recordSnapshotError 保留原配置快照的生效值并仅更新其 LastError 错误原因
*/
func (configCenterService *ConfigCenterService) recordSnapshotError(dataID string, errMessage string) {
	for {
		oldPtr := configCenterService.snapshots.Load()
		nextMap := make(map[string]ConfigSnapshot)
		if oldPtr != nil {
			for key, val := range *oldPtr {
				nextMap[key] = val
			}
		}
		existing, ok := nextMap[dataID]
		if !ok {
			existing = ConfigSnapshot{
				Namespace:     configCenterService.namespace,
				Group:         configCenterService.defaultGroup,
				DataID:        dataID,
				HotReloadable: true,
			}
		}
		existing.LastError = errMessage
		nextMap[dataID] = existing
		if configCenterService.snapshots.CompareAndSwap(oldPtr, &nextMap) {
			return
		}
	}
}

/*
功能: readLocalOrEmbedYAML 按外部目录优先、embed.FS 兜底顺序读取 YAML 文件原文
*/
func readLocalOrEmbedYAML(configDir string, dataID string) (string, string, error) {
	candidates := make([]string, 0, 3)
	if trimmedDir := strings.TrimSpace(configDir); trimmedDir != "" {
		candidates = append(candidates, filepath.Join(trimmedDir, dataID))
	}
	candidates = append(candidates,
		filepath.Join("config", dataID),
		filepath.Join("..", "config", dataID),
	)
	for _, candidate := range candidates {
		if rawBytes, err := os.ReadFile(candidate); err == nil {
			return string(rawBytes), ConfigSourceLocal, nil
		}
	}

	embeddedBytes, err := configdata.EmbeddedConfigFS.ReadFile(dataID)
	if err != nil {
		return "", "", fmt.Errorf("config %s not found in local dir or embedded fs: %w", dataID, err)
	}
	return string(embeddedBytes), ConfigSourceEmbed, nil
}
