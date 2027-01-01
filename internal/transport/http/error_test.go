package httpserver

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

func TestConvertError(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		code     int
		status   string
		message  string
		notCause string
	}{
		{name: "business", err: apperror.NewBusinessRuleError("业务错误", "cause"), code: http.StatusBadRequest, status: "BusinessRuleError", message: "业务错误"},
		{name: "unauthorized", err: apperror.NewUnauthorizedError("未认证", "cause"), code: http.StatusUnauthorized, status: "UnauthorizedError", message: "未认证"},
		{name: "forbidden", err: apperror.NewForbiddenError("无权限", "cause"), code: http.StatusForbidden, status: "ForbiddenError", message: "无权限"},
		{name: "not_found", err: apperror.NewNotFoundError("不存在", "cause"), code: http.StatusNotFound, status: "NotFoundError", message: "不存在"},
		{name: "validation", err: apperror.NewValidationError("参数错误", "cause"), code: http.StatusUnprocessableEntity, status: "ValidationError", message: "参数错误"},
		{name: "rate_limit", err: apperror.NewRateLimitError("限速", "cause"), code: http.StatusTooManyRequests, status: "RateLimitError", message: "限速"},
		{name: "internal", err: apperror.NewInternalError("secret-cause"), code: http.StatusInternalServerError, status: "InternalError", message: "系统异常", notCause: "secret-cause"},
		{name: "dependency", err: apperror.NewDependencyError("db-cause"), code: http.StatusBadGateway, status: "DependencyError", message: "依赖服务暂不可用", notCause: "db-cause"},
		{name: "dependency_timeout", err: apperror.NewDependencyTimeoutError("timeout-cause"), code: http.StatusGatewayTimeout, status: "DependencyTimeoutError", message: "依赖服务繁忙，请稍后重试", notCause: "timeout-cause"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, body := convertError(tc.err)
			if code != tc.code {
				t.Fatalf("code = %d, want %d", code, tc.code)
			}
			if body.Status != tc.status || body.Message != tc.message {
				t.Fatalf("body = %+v, want %s/%s", body, tc.status, tc.message)
			}
			if tc.notCause != "" && strings.Contains(body.Message, tc.notCause) {
				t.Fatalf("message leaks cause: %q", body.Message)
			}
		})
	}
}

func TestConvertErrorNilAndUnknown(t *testing.T) {
	code, body := convertError(nil)
	if code != http.StatusOK || body.Status != "" || body.Message != "" {
		t.Fatalf("convertError(nil) = %d, %+v", code, body)
	}
	code, body = convertError(errors.New("unknown secret"))
	if code != http.StatusInternalServerError || body.Status != "InternalError" || body.Message != "系统异常" {
		t.Fatalf("convertError(unknown) = %d, %+v", code, body)
	}
	if strings.Contains(body.Message, "unknown secret") {
		t.Fatalf("message leaks cause: %q", body.Message)
	}
	wrapped := errors.Join(errors.New("other"), apperror.NewForbiddenError("无权限", ""))
	code, body = convertError(wrapped)
	if code != http.StatusForbidden || body.Status != "ForbiddenError" {
		t.Fatalf("convertError(wrapped) = %d, %+v", code, body)
	}
}
