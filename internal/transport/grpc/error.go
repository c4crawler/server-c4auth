package grpcserver

import (
	"context"
	"errors"

	googlegrpc "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

func toStatusError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	return status.Error(grpcCode(err), errorMessage(err))
}

func grpcCode(err error) codes.Code {
	if err == nil {
		return codes.OK
	}
	if st, ok := status.FromError(err); ok {
		return st.Code()
	}
	var appErr *apperror.Error
	if errors.As(err, &appErr) {
		switch appErr.Type {
		case apperror.TypeBusinessRule:
			return codes.FailedPrecondition
		case apperror.TypeUnauthorized:
			return codes.Unauthenticated
		case apperror.TypeForbidden:
			return codes.PermissionDenied
		case apperror.TypeNotFound:
			return codes.NotFound
		case apperror.TypeValidation:
			return codes.InvalidArgument
		case apperror.TypeRateLimit:
			return codes.ResourceExhausted
		case apperror.TypeInternal:
			return codes.Internal
		case apperror.TypeDependency:
			return codes.Unavailable
		case apperror.TypeDependencyTimeout:
			return codes.DeadlineExceeded
		default:
			return codes.Internal
		}
	}
	return codes.Internal
}

func errorMessage(err error) string {
	var appErr *apperror.Error
	if errors.As(err, &appErr) {
		if appErr.Message != "" {
			return appErr.Message
		}
		return "系统异常"
	}
	if st, ok := status.FromError(err); ok {
		return st.Message()
	}
	return "系统异常"
}

// ErrorInterceptor 将业务错误转换为 gRPC 状态错误。
func ErrorInterceptor() googlegrpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *googlegrpc.UnaryServerInfo, handler googlegrpc.UnaryHandler) (any, error) {
		resp, err := handler(ctx, req)
		if err != nil {
			return resp, toStatusError(err)
		}
		return resp, nil
	}
}
