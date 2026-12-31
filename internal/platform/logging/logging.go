// Package logging 提供日志初始化能力。
package logging

import (
	"errors"
	"io"
	"log/slog"
	"strings"
)

// New 按日志级别与格式创建 slog 日志器。
func New(level, format string, output io.Writer) (*slog.Logger, error) {
	if output == nil {
		return nil, errors.New("日志输出不能为空")
	}
	logLevel, err := parseLevel(level)
	if err != nil {
		return nil, err
	}
	opts := &slog.HandlerOptions{Level: logLevel}
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "text":
		return slog.New(slog.NewTextHandler(output, opts)), nil
	case "json":
		return slog.New(slog.NewJSONHandler(output, opts)), nil
	default:
		return nil, errors.New("不支持的日志格式: " + format)
	}
}

func parseLevel(level string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, errors.New("不支持的日志级别: " + level)
	}
}
