package httpserver

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

// LoggingMiddleware 记录 HTTP 请求日志。
func LoggingMiddleware(logger *slog.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		status := c.Writer.Status()
		args := []any{
			"trace_id", TraceIDFromContext(c.Request.Context()),
			"duration", time.Since(start).String(),
			"protocol", c.Request.Proto,
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", status,
		}
		if status >= http.StatusInternalServerError {
			if len(c.Errors) > 0 {
				args = append(args, "err", c.Errors.Last().Err)
			}
			logger.Error("http", args...)
			return
		}
		logger.Info("http", args...)
	}
}

// RecoveryMiddleware 捕获 HTTP 请求处理中的 panic 并返回内部错误响应。
func RecoveryMiddleware(logger *slog.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				stack := string(debug.Stack())
				logger.Error(
					"http panic recovered",
					"trace_id", TraceIDFromContext(c.Request.Context()),
					"method", c.Request.Method,
					"path", c.Request.URL.Path,
					"panic", fmt.Sprint(recovered),
					"stack", stack,
				)
				if c.Writer.Written() {
					c.Abort()
					return
				}
				writeErrorResponse(c, apperror.NewInternalError("panic: "+fmt.Sprint(recovered)))
			}
		}()
		c.Next()
	}
}
