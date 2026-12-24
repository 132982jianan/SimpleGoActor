package logging

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// globalLevelVar 全局可热切换的 slog 日志级别原子变量（与 log.yml 配置中心联动）
var globalLevelVar slog.LevelVar

/*
功能: ParseLevel 将字符串日志级别解析为 slog.Level（非法值返回错误）
*/
func ParseLevel(level string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info", "":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("unsupported log level %q (allowed: debug | info | warn | error)", level)
	}
}

/*
功能: InitLogger 初始化全局 slog 结构化日志器，支持 slog.LevelVar 热切换级别与文本/JSON 格式输出
*/
func InitLogger(level string, format string, nodeKind string, nodeID int32) {
	InitLoggerWithOptions(level, format, true, nodeKind, nodeID)
}

/*
功能: InitLoggerWithOptions 按指定级别、格式与来源行号开关初始化全局 slog 结构化日志器
*/
func InitLoggerWithOptions(level string, format string, addSource bool, nodeKind string, nodeID int32) {
	slogLevel, err := ParseLevel(level)
	if err != nil {
		slogLevel = slog.LevelInfo
	}
	globalLevelVar.Set(slogLevel)

	handlerOpts := &slog.HandlerOptions{
		Level:     &globalLevelVar,
		AddSource: addSource,
	}

	var handler slog.Handler
	if strings.EqualFold(strings.TrimSpace(format), "json") {
		handler = slog.NewJSONHandler(os.Stdout, handlerOpts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, handlerOpts)
	}

	logger := slog.New(handler).With(
		"nodeKind", nodeKind,
		"nodeId", nodeID,
	)
	slog.SetDefault(logger)
}

/*
功能: SetLevel 运行期无锁原子热切换全局 slog 日志级别（由配置中心 log.yml Watch 触发）
*/
func SetLevel(level string) error {
	slogLevel, err := ParseLevel(level)
	if err != nil {
		return err
	}
	previous := globalLevelVar.Level()
	globalLevelVar.Set(slogLevel)
	if previous != slogLevel {
		slog.Info("global log level switched dynamically", "from", previous.String(), "to", slogLevel.String())
	}
	return nil
}

/*
功能: CurrentLevel 返回当前全局生效的 slog 日志级别名称
*/
func CurrentLevel() string {
	return strings.ToLower(globalLevelVar.Level().String())
}
