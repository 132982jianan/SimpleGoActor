package logging

import (
	"log/slog"
	"os"
	"strings"
)

/*
功能: InitLogger 初始化全局 slog 结构化日志器，支持文本/JSON 格式与来源文件行号输出
*/
func InitLogger(level string, format string, nodeKind string, nodeID int32) {
	var slogLevel slog.Level
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		slogLevel = slog.LevelDebug
	case "warn", "warning":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}

	handlerOpts := &slog.HandlerOptions{
		Level:     slogLevel,
		AddSource: true,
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
