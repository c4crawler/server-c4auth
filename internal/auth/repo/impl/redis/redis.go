// Package redis 实现 auth 模块的 Redis 数据访问。
package redis

import (
	"context"
	"errors"

	goredis "github.com/redis/go-redis/v9"

	repoimpl "github.com/c4forge/server-c4auth/internal/auth/repo/impl"
	"github.com/c4forge/server-c4auth/internal/platform/config"
)

// NewRedisClient 创建并校验 Redis 客户端。
func NewRedisClient(ctx context.Context, cfg config.RedisConfig) (goredis.UniversalClient, error) {
	client := goredis.NewUniversalClient(&goredis.UniversalOptions{
		Addrs:            cfg.Addrs,
		DB:               cfg.DB,
		Password:         cfg.Password,
		MasterName:       cfg.MasterName,
		SentinelPassword: cfg.SentinelPassword,
	})
	if err := client.Ping(ctx).Err(); err != nil {
		if closeErr := client.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
		return nil, repoimpl.WrapDependencyError(err)
	}
	return client, nil
}
