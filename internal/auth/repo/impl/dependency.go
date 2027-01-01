// Package impl 提供 auth 数据访问实现的共享依赖错误处理。
package impl

import (
	"context"
	"errors"
	"os"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

// WrapDependencyError 将依赖库错误包装为平台常用错误。
func WrapDependencyError(err error) error {
	if err == nil {
		return nil
	}
	var appErr *apperror.Error
	if errors.As(err, &appErr) {
		return err
	}
	cause := err.Error()
	if isTimeout(err) {
		return apperror.NewDependencyTimeoutError(cause)
	}
	return apperror.NewDependencyError(cause)
}

func isTimeout(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, os.ErrDeadlineExceeded) {
		return true
	}
	var timeoutErr interface{ Timeout() bool }
	return errors.As(err, &timeoutErr) && timeoutErr.Timeout()
}
