// Package impl 实现 auth 模块的数据访问。
package impl

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"

	"github.com/c4forge/server-c4auth/internal/auth/entity"
	"github.com/c4forge/server-c4auth/internal/platform/config"
	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

// NewPostgresDB 创建并校验 PostgreSQL 连接。
func NewPostgresDB(ctx context.Context, cfg config.PostgreSQLConfig) (*sqlx.DB, error) {
	dsn := (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.Username, cfg.Password),
		Host:     net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Path:     "/" + cfg.DB,
		RawQuery: "sslmode=disable",
	}).String()
	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		return nil, wrapDependencyError(err)
	}
	if err := db.PingContext(ctx); err != nil {
		if closeErr := db.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
		return nil, wrapDependencyError(err)
	}
	return db, nil
}

// NewRedisClient 创建并校验 Redis 客户端。
func NewRedisClient(ctx context.Context, cfg config.RedisConfig) (redis.UniversalClient, error) {
	client := redis.NewUniversalClient(&redis.UniversalOptions{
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
		return nil, wrapDependencyError(err)
	}
	return client, nil
}

func wrapDependencyError(err error) error {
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

func permissionName(appLabel, codename string) string {
	return appLabel + entity.PermissionSeparator + codename
}
