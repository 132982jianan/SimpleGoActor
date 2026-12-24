package configcenter

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"simplegoactor/server/common/config"
)

/*
已知配置 Schema 元信息（供服务端热更校验与 Insight 控制台发布强校验共复用）
*/
type ConfigSchemaInfo struct {
	DataID            string //标准配置文件名（如 log.yml）
	HotReloadable     bool   //是否支持 Watch 运行期无重启热更新
	RequireSuperAdmin bool   //是否属于高危基础设施配置（仅 super_admin 可发布/回滚）
	Description       string //配置用途简要说明
}

/*
功能: ListKnownSchemas 返回全部内置已知配置 Schema 元信息清单
*/
func ListKnownSchemas() []ConfigSchemaInfo {
	return []ConfigSchemaInfo{
		{
			DataID:            config.DataIDMongo,
			HotReloadable:     false,
			RequireSuperAdmin: true,
			Description:       "MongoDB 连接地址、四层分库前缀与超时（需重启生效，仅超管可改）",
		},
		{
			DataID:            config.DataIDNet,
			HotReloadable:     false,
			RequireSuperAdmin: false,
			Description:       "各节点端口基准、端口偏移与联盟服固定分片槽位数（需重启生效）",
		},
		{
			DataID:            config.DataIDInsight,
			HotReloadable:     false,
			RequireSuperAdmin: true,
			Description:       "Insight 后台静态目录、JWT 密钥与初始超管密码（需重启生效，仅超管可改）",
		},
		{
			DataID:            config.DataIDLog,
			HotReloadable:     true,
			RequireSuperAdmin: false,
			Description:       "全集群 slog 日志级别与输出格式（level 联动 slog.LevelVar 秒级热生效）",
		},
		{
			DataID:            config.DataIDDebug,
			HotReloadable:     true,
			RequireSuperAdmin: false,
			Description:       "GM 调试接口开关、GM 命令开关与协议/战斗调试日志（秒级热生效）",
		},
		{
			DataID:            config.DataIDDeploy,
			HotReloadable:     true,
			RequireSuperAdmin: false,
			Description:       "区服命名模板、平台渠道 ID、策划表目录与维护提示语（秒级热生效）",
		},
	}
}

/*
功能: GetSchemaInfo 按 DataID（支持自动剥离 _default 后缀）查找对应的内置 Schema 元信息
*/
func GetSchemaInfo(dataID string) (ConfigSchemaInfo, bool) {
	normalized := strings.ToLower(strings.TrimSpace(BaseDataIDFromTemplate(dataID)))
	for _, info := range ListKnownSchemas() {
		if strings.EqualFold(info.DataID, normalized) {
			return info, true
		}
	}
	return ConfigSchemaInfo{}, false
}

/*
功能: IsHotReloadable 判断指定 DataID 是否属于已知动态热更新配置
*/
func IsHotReloadable(dataID string) bool {
	info, ok := GetSchemaInfo(dataID)
	return ok && info.HotReloadable
}

/*
功能: RequiresSuperAdmin 判断指定 DataID 是否需要超级管理员权限才允许发布或回滚
*/
func RequiresSuperAdmin(dataID string) bool {
	info, ok := GetSchemaInfo(dataID)
	return ok && info.RequireSuperAdmin
}

/*
功能: ValidateYAMLContent 执行通用 YAML 语法校验及已知配置的 KnownFields + Validate 强校验
*/
func ValidateYAMLContent(dataID string, rawYAML string, checkKnownSchema bool) (bool, error) {
	// 1. 通用 YAML 语法解析校验（任意配置文件均须满足合法 YAML 语法）
	var yamlDoc yaml.Node
	if err := yaml.Unmarshal([]byte(rawYAML), &yamlDoc); err != nil {
		return false, fmt.Errorf("YAML 语法错误: %w", err)
	}
	if !checkKnownSchema {
		_, isKnown := GetSchemaInfo(dataID)
		return isKnown, nil
	}

	// 2. 命中已知内置配置时，调用强类型 DecodeAndValidate（含 KnownFields(true) 防拼写错字段）
	normalized := strings.ToLower(strings.TrimSpace(BaseDataIDFromTemplate(dataID)))
	switch normalized {
	case config.DataIDMongo:
		_, err := DecodeAndValidate[config.MongoConfig](rawYAML)
		return true, err
	case config.DataIDNet:
		_, err := DecodeAndValidate[config.NetConfig](rawYAML)
		return true, err
	case config.DataIDInsight:
		_, err := DecodeAndValidate[config.InsightConfig](rawYAML)
		return true, err
	case config.DataIDLog:
		_, err := DecodeAndValidate[config.LogConfig](rawYAML)
		return true, err
	case config.DataIDDebug:
		_, err := DecodeAndValidate[config.DebugConfig](rawYAML)
		return true, err
	case config.DataIDDeploy:
		_, err := DecodeAndValidate[config.DeployConfig](rawYAML)
		return true, err
	default:
		return false, nil
	}
}
