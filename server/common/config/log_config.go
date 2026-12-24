package config

import (
	"fmt"
	"strings"
)

const DataIDLog = "log.yml" //全局日志级别与输出格式配置文件名

/*
日志输出级别与格式配置（支持热更新：level 联动 slog.LevelVar 全集群秒级生效）
*/
type LogConfig struct {
	Level     string `yaml:"level"`      //日志输出级别（debug/info/warn/error）
	Format    string `yaml:"format"`     //日志输出格式（text/json）
	AddSource bool   `yaml:"add_source"` //是否输出日志来源文件名与行号
}

/*
功能: DataID 返回对应的配置中心 DataID 文件名
*/
func (logConfig LogConfig) DataID() string {
	return DataIDLog
}

/*
功能: ApplyDefaults 在反序列化前填充日志默认配置值
*/
func (logConfig *LogConfig) ApplyDefaults() {
	logConfig.Level = "info"
	logConfig.Format = "text"
	logConfig.AddSource = true
}

/*
功能: Validate 校验日志级别与输出格式枚举值是否合法
*/
func (logConfig LogConfig) Validate() error {
	switch strings.ToLower(strings.TrimSpace(logConfig.Level)) {
	case "debug", "info", "warn", "warning", "error":
	default:
		return fmt.Errorf("log.yml: 非法的 level=%q（允许值: debug | info | warn | error）", logConfig.Level)
	}
	switch strings.ToLower(strings.TrimSpace(logConfig.Format)) {
	case "text", "json":
	default:
		return fmt.Errorf("log.yml: 非法的 format=%q（允许值: text | json）", logConfig.Format)
	}
	return nil
}
