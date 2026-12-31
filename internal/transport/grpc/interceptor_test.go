package grpcserver

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	googlegrpc "google.golang.org/grpc"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

func newBufferLogger(buf *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func TestLoggingInterceptorSuccess(t *testing.T) {
	var buf bytes.Buffer
	logger := newBufferLogger(&buf)
	interceptor := LoggingInterceptor(logger)
	ctx := context.WithValue(context.Background(), traceIDContextKey{}, "0123456789abcdef0123456789abcdef")
	info := &googlegrpc.UnaryServerInfo{FullMethod: "/auth.Auth/has_perms"}
	resp, err := interceptor(ctx, "req", info, func(context.Context, any) (any, error) {
		return "resp", nil
	})
	if err != nil || resp != "resp" {
		t.Fatalf("interceptor() = %v, %v", resp, err)
	}
	output := buf.String()
	for _, want := range []string{"msg=grpc", "trace_id=0123456789abcdef0123456789abcdef", "method=/auth.Auth/has_perms", "duration=", "code=OK"} {
		if !strings.Contains(output, want) {
			t.Fatalf("log output missing %q: %s", want, output)
		}
	}
}

func TestLoggingInterceptorError(t *testing.T) {
	var buf bytes.Buffer
	logger := newBufferLogger(&buf)
	interceptor := LoggingInterceptor(logger)
	info := &googlegrpc.UnaryServerInfo{FullMethod: "/auth.Auth/get_user_info"}
	wantErr := apperror.NewNotFoundError("用户不存在", "no row")
	_, err := interceptor(context.Background(), "req", info, func(context.Context, any) (any, error) {
		return nil, wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("interceptor() error = %v", err)
	}
	output := buf.String()
	for _, want := range []string{"level=ERROR", "msg=grpc", "code=NotFound", "no row"} {
		if !strings.Contains(output, want) {
			t.Fatalf("log output missing %q: %s", want, output)
		}
	}
}

func TestRecoveryInterceptorPanic(t *testing.T) {
	var buf bytes.Buffer
	logger := newBufferLogger(&buf)
	interceptor := RecoveryInterceptor(logger)
	info := &googlegrpc.UnaryServerInfo{FullMethod: "/auth.Auth/has_perms"}
	resp, err := interceptor(context.Background(), nil, info, func(context.Context, any) (any, error) {
		panic("boom")
	})
	if resp != nil {
		t.Fatalf("resp = %v, want nil", resp)
	}
	if !errors.Is(err, apperror.ErrInternal) {
		t.Fatalf("err = %v, want internal error", err)
	}
	var appErr *apperror.Error
	if !errors.As(err, &appErr) || appErr.Message != "系统异常" {
		t.Fatalf("err = %#v, want platform internal error", err)
	}
	output := buf.String()
	for _, want := range []string{"grpc panic recovered", "panic=boom", "stack="} {
		if !strings.Contains(output, want) {
			t.Fatalf("log output missing %q: %s", want, output)
		}
	}
}

func TestErrorInterceptor(t *testing.T) {
	interceptor := ErrorInterceptor()
	info := &googlegrpc.UnaryServerInfo{FullMethod: "/auth.Auth/get_user_info"}
	resp, err := interceptor(context.Background(), nil, info, func(context.Context, any) (any, error) {
		return "resp", nil
	})
	if err != nil || resp != "resp" {
		t.Fatalf("success interceptor() = %v, %v", resp, err)
	}
	_, err = interceptor(context.Background(), nil, info, func(context.Context, any) (any, error) {
		return nil, apperror.NewNotFoundError("用户不存在", "")
	})
	if err == nil || !strings.Contains(err.Error(), "rpc error") {
		t.Fatalf("error interceptor() = %v, want grpc status error", err)
	}
}
