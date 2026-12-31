package repo

import "context"

// SecretKeyCacheRepo 密钥缓存数据访问接口。
type SecretKeyCacheRepo interface {
	GetUserInfo(ctx context.Context, secretKey string) (userID int64, isActive bool, perms []string, err error)
	SetUserInfoAndPerms(ctx context.Context, secretKey string, userID int64, isActive bool, perms []string) error
}
