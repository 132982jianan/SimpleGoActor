package configcenter

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"simplegoactor/server/common/config"
	"simplegoactor/server/common/logging"
)

/*
内存 Mock KV 存储（专用于配置中心单测：模拟 etcd 读写、CAS PutIfAbsent 与 Watch 事件推送）
*/
type memoryConfigKVStore struct {
	mu       sync.Mutex
	rev      int64
	data     map[string]KVGetResult
	watchers map[string][]func()
}

func newMemoryConfigKVStore() *memoryConfigKVStore {
	return &memoryConfigKVStore{
		data:     make(map[string]KVGetResult),
		watchers: make(map[string][]func()),
	}
}

func (store *memoryConfigKVStore) Get(_ context.Context, key string) (KVGetResult, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	res, ok := store.data[key]
	if !ok {
		return KVGetResult{Found: false}, nil
	}
	return res, nil
}

func (store *memoryConfigKVStore) PutIfAbsent(_ context.Context, key string, value string) (bool, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, exists := store.data[key]; exists {
		return false, nil
	}
	store.rev++
	store.data[key] = KVGetResult{Found: true, Value: value, ModRevision: store.rev}
	return true, nil
}

func (store *memoryConfigKVStore) WatchKey(_ context.Context, key string, onEvent func()) {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.watchers[key] = append(store.watchers[key], onEvent)
}

func (store *memoryConfigKVStore) PutAndNotify(key string, value string) {
	store.mu.Lock()
	store.rev++
	store.data[key] = KVGetResult{Found: true, Value: value, ModRevision: store.rev}
	callbacks := append([]func(){}, store.watchers[key]...)
	store.mu.Unlock()
	for _, cb := range callbacks {
		cb()
	}
}

func (store *memoryConfigKVStore) DeleteAndNotify(key string) {
	store.mu.Lock()
	delete(store.data, key)
	callbacks := append([]func(){}, store.watchers[key]...)
	store.mu.Unlock()
	for _, cb := range callbacks {
	cb()
	}
}

func TestThreeTierPriorityAndDefaultTemplateUpload(t *testing.T) {
	// 1. 远程 etcd 为空、外部目录不存在 -> 回退到 embed.FS 并 CAS 上报 debug_default.yml
	appConfig := config.DefaultConfig()
	appConfig.Node.Kind = "game"
	appConfig.Node.ID = 1
	appConfig.Node.ServerID = 1
	appConfig.ConfigCenter.ConfigDir = filepath.Join(t.TempDir(), "nonexistent")

	mockKV := newMemoryConfigKVStore()
	cfgCenter := NewConfigCenterServiceForTest(appConfig, mockKV)

	embedDebug, err := Load[config.DebugConfig](cfgCenter)
	if err != nil {
		t.Fatalf("Load embed debug.yml failed: %v", err)
	}
	if !embedDebug.GmAPIEnable || embedDebug.ProtocolDetailLogSize != 1024 {
		t.Fatalf("unexpected embed debug config: %+v", embedDebug)
	}

	templateKey := BuildConfigKey("/simplegoactor", "public", "DEFAULT_GROUP", "debug_default.yml")
	tplRes, _ := mockKV.Get(context.Background(), templateKey)
	if !tplRes.Found || !strings.Contains(tplRes.Value, "gm_api_enable") {
		t.Fatalf("expected debug_default.yml template uploaded via CAS, got: %+v", tplRes)
	}

	// 2. 本地外部目录存在 debug.yml -> 覆盖 embed.FS
	localDir := t.TempDir()
	localYAML := "gm_api_enable: false\ngm_cmd_enable: true\nprotocol_detail_log_enable: true\nprotocol_detail_log_size: 2048\nbattle_debug_log_enable: true\n"
	if writeErr := os.WriteFile(filepath.Join(localDir, "debug.yml"), []byte(localYAML), 0o644); writeErr != nil {
		t.Fatalf("write local debug.yml failed: %v", writeErr)
	}
	appConfig.ConfigCenter.ConfigDir = localDir
	cfgCenterLocal := NewConfigCenterServiceForTest(appConfig, mockKV)

	localDebug, err := Load[config.DebugConfig](cfgCenterLocal)
	if err != nil {
		t.Fatalf("Load local debug.yml failed: %v", err)
	}
	if localDebug.GmAPIEnable || localDebug.ProtocolDetailLogSize != 2048 {
		t.Fatalf("expected local debug.yml to win over embed, got: %+v", localDebug)
	}
	snapshots := cfgCenterLocal.Snapshots()
	if len(snapshots) != 1 || snapshots[0].Source != ConfigSourceLocal {
		t.Fatalf("expected source=local snapshot, got: %+v", snapshots)
	}

	// 3. etcd DEFAULT_GROUP 存在 debug.yml -> 覆盖本地外部目录
	defaultKey := BuildConfigKey("/simplegoactor", "public", "DEFAULT_GROUP", "debug.yml")
	mockKV.PutAndNotify(defaultKey, "gm_api_enable: true\nprotocol_detail_log_size: 4096\n")
	etcdDebug, err := Load[config.DebugConfig](cfgCenterLocal)
	if err != nil {
		t.Fatalf("Load etcd debug.yml failed: %v", err)
	}
	if !etcdDebug.GmAPIEnable || etcdDebug.ProtocolDetailLogSize != 4096 {
		t.Fatalf("expected etcd debug.yml to win over local, got: %+v", etcdDebug)
	}
	snapshots = cfgCenterLocal.Snapshots()
	if len(snapshots) != 1 || snapshots[0].Source != ConfigSourceEtcd || snapshots[0].Group != "DEFAULT_GROUP" {
		t.Fatalf("expected source=etcd group=DEFAULT_GROUP snapshot, got: %+v", snapshots)
	}
}

func TestOverrideGroupWatchAndFallbackOnDelete(t *testing.T) {
	appConfig := config.DefaultConfig()
	appConfig.Node.Kind = "game"
	appConfig.Node.ID = 6
	appConfig.Node.ServerID = 1001
	appConfig.ConfigCenter.ConfigDir = filepath.Join(t.TempDir(), "empty")

	mockKV := newMemoryConfigKVStore()
	defaultKey := BuildConfigKey("/simplegoactor", "public", "DEFAULT_GROUP", "debug.yml")
	overrideKey := BuildConfigKey("/simplegoactor", "public", "game-1001", "debug.yml")
	mockKV.PutAndNotify(defaultKey, "gm_api_enable: true\nbattle_debug_log_enable: false\n")

	cfgCenter := NewConfigCenterServiceForTest(appConfig, mockKV)
	if cfgCenter.OverrideGroup() != "game-1001" {
		t.Fatalf("expected derived overrideGroup=game-1001, got %q", cfgCenter.OverrideGroup())
	}

	runtimeSvc := NewRuntimeConfigServiceForTest(cfgCenter, appConfig)
	if err := runtimeSvc.Init(); err != nil {
		t.Fatalf("runtimeSvc.Init failed: %v", err)
	}
	if runtimeSvc.Debug().BattleDebugLogEnable {
		t.Fatalf("expected initial battle_debug_log_enable=false")
	}

	// 写入 game-1001 专属覆写 -> 立即生效且 snapshot.Group == game-1001
	mockKV.PutAndNotify(overrideKey, "gm_api_enable: false\nbattle_debug_log_enable: true\n")
	if !runtimeSvc.Debug().BattleDebugLogEnable || runtimeSvc.Debug().GmAPIEnable {
		t.Fatalf("expected game-1001 override active, got: %+v", runtimeSvc.Debug())
	}
	var debugSnap ConfigSnapshot
	for _, item := range cfgCenter.Snapshots() {
		if item.DataID == config.DataIDDebug {
			debugSnap = item
		}
	}
	if debugSnap.Group != "game-1001" {
		t.Fatalf("expected snapshot group=game-1001, got %q", debugSnap.Group)
	}

	// 删除 game-1001 专属覆写 -> 自动无缝回落到 DEFAULT_GROUP
	mockKV.DeleteAndNotify(overrideKey)
	if runtimeSvc.Debug().BattleDebugLogEnable || !runtimeSvc.Debug().GmAPIEnable {
		t.Fatalf("expected fallback to DEFAULT_GROUP after override deleted, got: %+v", runtimeSvc.Debug())
	}
	for _, item := range cfgCenter.Snapshots() {
		if item.DataID == config.DataIDDebug {
			debugSnap = item
		}
	}
	if debugSnap.Group != "DEFAULT_GROUP" {
		t.Fatalf("expected snapshot group=DEFAULT_GROUP after fallback, got %q", debugSnap.Group)
	}
}

func TestHotReloadPreservesOldSnapshotOnInvalidYAMLAndSwitchesLogLevel(t *testing.T) {
	appConfig := config.DefaultConfig()
	appConfig.Node.Kind = "portal"
	appConfig.Node.ID = 1
	appConfig.ConfigCenter.ConfigDir = filepath.Join(t.TempDir(), "empty")

	mockKV := newMemoryConfigKVStore()
	logKey := BuildConfigKey("/simplegoactor", "public", "DEFAULT_GROUP", "log.yml")
	mockKV.PutAndNotify(logKey, "level: info\nformat: text\nadd_source: true\n")

	cfgCenter := NewConfigCenterServiceForTest(appConfig, mockKV)
	runtimeSvc := NewRuntimeConfigServiceForTest(cfgCenter, appConfig)
	if err := runtimeSvc.Init(); err != nil {
		t.Fatalf("runtimeSvc.Init failed: %v", err)
	}
	if logging.CurrentLevel() != "info" {
		t.Fatalf("expected initial slog level info, got %q", logging.CurrentLevel())
	}

	// 1. 合法热更：切换为 debug，slog.LevelVar 即刻生效
	mockKV.PutAndNotify(logKey, "level: debug\nformat: text\nadd_source: true\n")
	if logging.CurrentLevel() != "debug" || runtimeSvc.Log().Level != "debug" {
		t.Fatalf("expected dynamic switch to debug, got levelVar=%q cfg=%+v", logging.CurrentLevel(), runtimeSvc.Log())
	}

	// 2. 故意推送拼写错误字段（KnownFields(true) 应拦截并严格保留旧值 debug，同时记录 LastError）
	mockKV.PutAndNotify(logKey, "levell: error\nformat: text\n")
	if logging.CurrentLevel() != "debug" || runtimeSvc.Log().Level != "debug" {
		t.Fatalf("expected invalid YAML to preserve old level=debug, got levelVar=%q cfg=%+v", logging.CurrentLevel(), runtimeSvc.Log())
	}
	var logSnap ConfigSnapshot
	for _, item := range cfgCenter.Snapshots() {
		if item.DataID == config.DataIDLog {
			logSnap = item
		}
	}
	if logSnap.LastError == "" {
		t.Fatalf("expected LastError recorded on bad YAML reload")
	}
}

func TestValidateYAMLContentAndKeyHelpers(t *testing.T) {
	if _, err := ValidateYAMLContent("log.yml", "levell: debug\n", true); err == nil {
		t.Fatalf("expected KnownFields error for levell in log.yml")
	}
	if _, err := ValidateYAMLContent("net.yml", "alliance_shard_count: 3\n", true); err == nil {
		t.Fatalf("expected power-of-two validation error for alliance_shard_count=3")
	}
	if known, err := ValidateYAMLContent("custom_feature.yml", "enabled: true\nthreshold: 10\n", true); err != nil || known {
		t.Fatalf("expected unknown custom YAML to pass generic syntax check, known=%v err=%v", known, err)
	}

	fullKey := BuildConfigKey("/simplegoactor", "public", "DEFAULT_GROUP", "debug.yml")
	ns, grp, dataID, ok := ParseConfigKey("/simplegoactor", fullKey)
	if !ok || ns != "public" || grp != "DEFAULT_GROUP" || dataID != "debug.yml" {
		t.Fatalf("unexpected ParseConfigKey result: ok=%v ns=%q grp=%q dataId=%q", ok, ns, grp, dataID)
	}
	if DefaultTemplateDataID("debug.yml") != "debug_default.yml" || !IsDefaultTemplateDataID("debug_default.yml") {
		t.Fatalf("unexpected default template helper behavior")
	}
	if BaseDataIDFromTemplate("debug_default.yml") != "debug.yml" {
		t.Fatalf("unexpected BaseDataIDFromTemplate result")
	}
}
