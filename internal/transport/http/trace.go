package httpserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/gin-gonic/gin"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

// TraceIDHeader 是 trace-id 的 HTTP 请求与响应头名称。
const TraceIDHeader = "X-Trace-Id"

type traceIDContextKey struct{}

// TraceIDFromContext 从上下文中读取 trace-id。
func TraceIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	traceID, _ := ctx.Value(traceIDContextKey{}).(string)
	return traceID
}

// TraceIDMiddleware 解析或生成 trace-id 并写入响应头与请求上下文。
func TraceIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := c.GetHeader(TraceIDHeader)
		if !isValidTraceID(traceID) {
			generated, err := newTraceID()
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, ErrorResponse{
					Status:  apperror.TypeInternal.String(),
					Message: "系统异常",
				})
				return
			}
			traceID = generated
		}
		c.Header(TraceIDHeader, traceID)
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), traceIDContextKey{}, traceID))
		c.Next()
	}
}

func isValidTraceID(traceID string) bool {
	if len(traceID) != 32 {
		return false
	}
	for i := 0; i < len(traceID); i++ {
		c := traceID[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func newTraceID() (string, error) {
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return hex.EncodeToString(value), nil
}
