package grpcserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	googlegrpc "google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

// TraceIDKey 是 trace-id 的 metadata 键名。
const TraceIDKey = "trace-id"

type traceIDContextKey struct{}

// TraceIDFromContext 从上下文中读取 trace-id。
func TraceIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	traceID, _ := ctx.Value(traceIDContextKey{}).(string)
	return traceID
}

// TraceIDInterceptor 处理请求 trace-id 并写入响应 metadata。
func TraceIDInterceptor() googlegrpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *googlegrpc.UnaryServerInfo, handler googlegrpc.UnaryHandler) (any, error) {
		traceID := ""
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if values := md.Get(TraceIDKey); len(values) > 0 && isValidTraceID(values[0]) {
				traceID = values[0]
			}
		}
		if traceID == "" {
			generated, err := newTraceID()
			if err != nil {
				return nil, toStatusError(apperror.NewInternalError("生成 trace-id 失败: " + err.Error()))
			}
			traceID = generated
		}
		ctx = context.WithValue(ctx, traceIDContextKey{}, traceID)
		if err := googlegrpc.SetHeader(ctx, metadata.Pairs(TraceIDKey, traceID)); err != nil {
			return nil, toStatusError(apperror.NewInternalError("设置响应 trace-id 失败: " + err.Error()))
		}
		return handler(ctx, req)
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
