package configcenter

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	ConfigSourceEtcd  = "etcd"  //配置来自 etcd 远程配置中心
	ConfigSourceLocal = "local" //配置来自本地外部挂载目录兜底
	ConfigSourceEmbed = "embed" //配置来自二进制 embed.FS 内嵌默认兜底

	defaultTemplateSuffixYml  = "_default.yml"  //自动上报的默认模板 .yml 后缀
	defaultTemplateSuffixYaml = "_default.yaml" //自动上报的默认模板 .yaml 后缀
)

/*
强类型 YAML 配置契约（对标参考版 IConfig），所有托管配置结构体均需实现 DataID 与合法性校验
*/
type IYamlConfig interface {
	DataID() string
	Validate() error
}

/*
可选默认填充接口：反序列化 YAML 前预填充合理默认值，允许配置仅覆写局部字段
*/
type IDefaultApplier interface {
	ApplyDefaults()
}

/*
功能: DecodeAndValidate 使用 KnownFields(true) 严格解析 YAML 原文并执行领域合法性校验
*/
func DecodeAndValidate[T IYamlConfig](rawYAML string) (*T, error) {
	var parsed T
	if applier, ok := any(&parsed).(IDefaultApplier); ok {
		applier.ApplyDefaults()
	}

	trimmed := strings.TrimSpace(rawYAML)
	if trimmed != "" {
		decoder := yaml.NewDecoder(strings.NewReader(rawYAML))
		decoder.KnownFields(true)
		if err := decoder.Decode(&parsed); err != nil && !errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("yaml 解析失败: %w", err)
		}
	}

	if err := parsed.Validate(); err != nil {
		return nil, err
	}
	return &parsed, nil
}

/*
功能: ComputeMD5 计算配置正文字符串的 32 位小写十六进制 MD5 摘要
*/
func ComputeMD5(content string) string {
	sum := md5.Sum([]byte(content))
	return hex.EncodeToString(sum[:])
}

/*
功能: DefaultTemplateDataID 根据生效配置 DataID 推导自动上报的默认模板文件名（如 debug.yml -> debug_default.yml）
*/
func DefaultTemplateDataID(dataID string) string {
	trimmed := strings.TrimSpace(dataID)
	ext := path.Ext(trimmed)
	stem := strings.TrimSuffix(trimmed, ext)
	if ext == "" {
		ext = ".yml"
	}
	return stem + "_default" + ext
}

/*
功能: IsDefaultTemplateDataID 判断指定 DataID 是否为节点自动上报的 *_default.yml 模板文件
*/
func IsDefaultTemplateDataID(dataID string) bool {
	lower := strings.ToLower(strings.TrimSpace(dataID))
	return strings.HasSuffix(lower, defaultTemplateSuffixYml) || strings.HasSuffix(lower, defaultTemplateSuffixYaml)
}

/*
功能: BaseDataIDFromTemplate 将默认模板名还原为对应的生效配置 DataID（如 debug_default.yml -> debug.yml）
*/
func BaseDataIDFromTemplate(templateDataID string) string {
	trimmed := strings.TrimSpace(templateDataID)
	lower := strings.ToLower(trimmed)
	if strings.HasSuffix(lower, defaultTemplateSuffixYml) {
		return trimmed[:len(trimmed)-len(defaultTemplateSuffixYml)] + ".yml"
	}
	if strings.HasSuffix(lower, defaultTemplateSuffixYaml) {
		return trimmed[:len(trimmed)-len(defaultTemplateSuffixYaml)] + ".yaml"
	}
	return trimmed
}

/*
功能: BuildConfigKey 拼装严格 Nacos 三元组规范的 etcd 键路径：{keyPrefix}/config/{namespace}/{group}/{dataId}
*/
func BuildConfigKey(keyPrefix string, namespace string, group string, dataID string) string {
	cleanPrefix := strings.TrimRight(strings.TrimSpace(keyPrefix), "/")
	if cleanPrefix == "" {
		cleanPrefix = "/simplegoactor"
	}
	return fmt.Sprintf("%s/config/%s/%s/%s",
		cleanPrefix,
		strings.TrimSpace(namespace),
		strings.TrimSpace(group),
		strings.TrimSpace(dataID),
	)
}

/*
功能: BuildNamespacePrefix 拼装指定命名空间在 etcd 中的配置目录前缀：{keyPrefix}/config/{namespace}/
*/
func BuildNamespacePrefix(keyPrefix string, namespace string) string {
	cleanPrefix := strings.TrimRight(strings.TrimSpace(keyPrefix), "/")
	if cleanPrefix == "" {
		cleanPrefix = "/simplegoactor"
	}
	return fmt.Sprintf("%s/config/%s/", cleanPrefix, strings.TrimSpace(namespace))
}

/*
功能: ParseConfigKey 从完整 etcd 键路径中解析出 (namespace, group, dataId) 三元组
*/
func ParseConfigKey(keyPrefix string, fullKey string) (string, string, string, bool) {
	cleanPrefix := strings.TrimRight(strings.TrimSpace(keyPrefix), "/")
	if cleanPrefix == "" {
		cleanPrefix = "/simplegoactor"
	}
	basePrefix := cleanPrefix + "/config/"
	if !strings.HasPrefix(fullKey, basePrefix) {
		return "", "", "", false
	}
	remainder := strings.TrimPrefix(fullKey, basePrefix)
	parts := strings.Split(remainder, "/")
	if len(parts) != 3 {
		return "", "", "", false
	}
	namespace := strings.TrimSpace(parts[0])
	group := strings.TrimSpace(parts[1])
	dataID := strings.TrimSpace(parts[2])
	if namespace == "" || group == "" || dataID == "" {
		return "", "", "", false
	}
	return namespace, group, dataID, true
}
