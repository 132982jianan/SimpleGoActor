package config

import (
	"fmt"
	"strings"
)

const (
	DefaultConfigNamespace = "public"        //配置中心默认命名空间
	DefaultConfigGroup     = "DEFAULT_GROUP" //配置中心默认共享分组
)

/*
节点本地引导配置中的配置中心接入参数段（仅由 bootstrap.yaml 与环境变量提供，绝不上报配置中心）
*/
type ConfigCenterBootstrapConfig struct {
	Namespace         string `yaml:"namespace"`           //所属配置中心命名空间（默认 public）
	Group             string `yaml:"group"`               //所属配置中心默认共享分组（默认 DEFAULT_GROUP）
	OverrideGroup     string `yaml:"override_group"`      //可选单节点/单服专属覆写分组（留空自动推导为 {kind}-{serverId}）
	ConfigDir         string `yaml:"config_dir"`          //本地外部兜底 YAML 配置文件目录（默认 config）
	RequestTimeoutSec int    `yaml:"request_timeout_sec"` //单次配置中心 etcd 请求超时秒数（默认 5）
}

/*
功能: Normalize 归一化配置中心引导参数并填充默认值
*/
func (bootstrapConfig *ConfigCenterBootstrapConfig) Normalize() {
	bootstrapConfig.Namespace = strings.TrimSpace(bootstrapConfig.Namespace)
	if bootstrapConfig.Namespace == "" {
		bootstrapConfig.Namespace = DefaultConfigNamespace
	}
	bootstrapConfig.Group = strings.TrimSpace(bootstrapConfig.Group)
	if bootstrapConfig.Group == "" {
		bootstrapConfig.Group = DefaultConfigGroup
	}
	bootstrapConfig.OverrideGroup = strings.TrimSpace(bootstrapConfig.OverrideGroup)
	bootstrapConfig.ConfigDir = strings.TrimSpace(bootstrapConfig.ConfigDir)
	if bootstrapConfig.ConfigDir == "" {
		bootstrapConfig.ConfigDir = "config"
	}
	if bootstrapConfig.RequestTimeoutSec <= 0 {
		bootstrapConfig.RequestTimeoutSec = 5
	}
}

/*
功能: EffectiveOverrideGroup 返回本节点生效的专属覆写分组（未显式指定时自动推导为 {kind}-{serverId}）
*/
func (bootstrapConfig ConfigCenterBootstrapConfig) EffectiveOverrideGroup(nodeConfig NodeConfig) string {
	explicitGroup := strings.TrimSpace(bootstrapConfig.OverrideGroup)
	if explicitGroup != "" {
		return explicitGroup
	}
	nodeKind := strings.ToLower(strings.TrimSpace(nodeConfig.Kind))
	if nodeKind == "" {
		return ""
	}
	return fmt.Sprintf("%s-%d", nodeKind, nodeConfig.EffectiveServerID())
}
