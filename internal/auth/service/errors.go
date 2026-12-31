// Package service 实现 auth 模块的业务逻辑。
package service

import (
	"errors"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

func wrapServiceError(err error) error {
	if err == nil {
		return nil
	}
	var appErr *apperror.Error
	if errors.As(err, &appErr) {
		return err
	}
	return apperror.NewInternalError(err.Error())
}
