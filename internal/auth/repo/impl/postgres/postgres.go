// Package postgres 实现 auth 模块的 PostgreSQL 数据访问。
package postgres

import (
	"context"
	"errors"
	"net"
	"net/url"
	"strconv"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"

	repoimpl "github.com/c4forge/server-c4auth/internal/auth/repo/impl"
	"github.com/c4forge/server-c4auth/internal/platform/config"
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
		return nil, repoimpl.WrapDependencyError(err)
	}
	if err := db.PingContext(ctx); err != nil {
		if closeErr := db.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
		return nil, repoimpl.WrapDependencyError(err)
	}
	return db, nil
}
