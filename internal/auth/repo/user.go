// Package repo 定义 auth 模块的数据访问接口。
package repo

import (
	"context"

	"github.com/c4forge/server-c4auth/internal/auth/entity"
)

// UserRepo 用户数据访问接口。
type UserRepo interface {
	GetByID(ctx context.Context, userID int64) (*entity.User, error)
	GetBySecretKey(ctx context.Context, secretKey string) (*entity.User, error)
	GetAllPermissions(ctx context.Context, user *entity.User) ([]string, error)
}
