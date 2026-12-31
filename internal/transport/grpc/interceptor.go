package grpcserver

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"
	"time"

	googlegrpc "google.golang.org/grpc"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

// LoggingInterceptor 记录 gRPC 请求日志。
func LoggingInterceptor(logger *slog.Logger) googlegrpc.UnaryServerInterceptor {
	if logger == nil {
		logger = slog.Default()
	}
	return func(ctx context.Context, req any, info *googlegrpc.UnaryServerInfo, handler googlegrpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		args := []any{
			"trace_id", TraceIDFromContext(ctx),
			"method", info.FullMethod,
			"duration", time.Since(start).String(),
			"code", grpcCode(err).String(),
		}
		if err != nil {
			args = append(args, "err", err)
			logger.Error("grpc", args...)
		} else {
			logger.Info("grpc", args...)
		}
		return resp, err
	}
}

// RecoveryInterceptor 捕获请求处理中的 panic 并返回内部错误。
func RecoveryInterceptor(logger *slog.Logger) googlegrpc.UnaryServerInterceptor {
	if logger == nil {
		logger = slog.Default()
	}
	return func(ctx context.Context, req any, info *googlegrpc.UnaryServerInfo, handler googlegrpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				stack := string(debug.Stack())
				logger.Error(
					"grpc panic recovered",
					"trace_id", TraceIDFromContext(ctx),
					"method", info.FullMethod,
					"panic", fmt.Sprint(recovered),
					"stack", stack,
				)
				resp = nil
				err = apperror.NewInternalError("panic: " + fmt.Sprint(recovered))
			}
		}()
		return handler(ctx, req)
	}
}
