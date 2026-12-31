package grpcserver

import (
	"errors"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

func TestToStatusError(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		code     codes.Code
		message  string
		notCause string
	}{
		{name: "business", err: apperror.NewBusinessRuleError("业务错误", "cause"), code: codes.FailedPrecondition, message: "业务错误"},
		{name: "unauthorized", err: apperror.NewUnauthorizedError("未认证", "cause"), code: codes.Unauthenticated, message: "未认证"},
		{name: "forbidden", err: apperror.NewForbiddenError("无权限", "cause"), code: codes.PermissionDenied, message: "无权限"},
		{name: "not_found", err: apperror.NewNotFoundError("用户不存在", "cause"), code: codes.NotFound, message: "用户不存在"},
		{name: "validation", err: apperror.NewValidationError("参数错误", "cause"), code: codes.InvalidArgument, message: "参数错误"},
		{name: "rate_limit", err: apperror.NewRateLimitError("限速", "cause"), code: codes.ResourceExhausted, message: "限速"},
		{name: "internal", err: apperror.NewInternalError("secret-cause"), code: codes.Internal, message: "系统异常", notCause: "secret-cause"},
		{name: "dependency", err: apperror.NewDependencyError("db-cause"), code: codes.Unavailable, message: "依赖服务暂不可用", notCause: "db-cause"},
		{name: "dependency_timeout", err: apperror.NewDependencyTimeoutError("timeout-cause"), code: codes.DeadlineExceeded, message: "依赖服务繁忙，请稍后重试", notCause: "timeout-cause"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := toStatusError(tc.err)
			st, ok := status.FromError(got)
			if !ok {
				t.Fatalf("status.FromError(%v) failed", got)
			}
			if st.Code() != tc.code {
				t.Fatalf("code = %s, want %s", st.Code(), tc.code)
			}
			if st.Message() != tc.message {
				t.Fatalf("message = %q, want %q", st.Message(), tc.message)
			}
			if tc.notCause != "" && strings.Contains(st.Message(), tc.notCause) {
				t.Fatalf("message leaks cause: %q", st.Message())
			}
		})
	}
}

func TestToStatusErrorWrapped(t *testing.T) {
	wrapped := errors.New("wrap: " + apperror.NewNotFoundError("用户不存在", "").Error())
	if got := toStatusError(wrapped); status.Code(got) != codes.Internal {
		t.Fatalf("unknown error code = %s", status.Code(got))
	}
	if status.Convert(toStatusError(wrapped)).Message() != "系统异常" {
		t.Fatalf("unknown error message = %q", status.Convert(toStatusError(wrapped)).Message())
	}
	platformWrapped := errors.Join(errors.New("other"), apperror.NewForbiddenError("无权限", ""))
	if status.Code(toStatusError(platformWrapped)) != codes.PermissionDenied {
		t.Fatalf("wrapped platform error code = %s", status.Code(toStatusError(platformWrapped)))
	}
}

func TestToStatusErrorNilAndStatus(t *testing.T) {
	if err := toStatusError(nil); err != nil {
		t.Fatalf("toStatusError(nil) = %v", err)
	}
	existing := status.Error(codes.Canceled, "canceled")
	if got := toStatusError(existing); got != existing {
		t.Fatalf("toStatusError(status) changed error: %v", got)
	}
}
