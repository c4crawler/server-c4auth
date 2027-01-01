package redis

import (
	"context"
	"errors"
	"testing"
	"time"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

func TestNewRedisClientConnectionFailure(t *testing.T) {
	cfg := loadTestConfig(t).Redis
	cfg.Addrs = []string{"127.0.0.1:1"}
	cfg.MasterName = ""
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := NewRedisClient(ctx, cfg)
	if !errors.Is(err, apperror.ErrDependency) {
		t.Fatalf("NewRedisClient() error = %v, want DependencyError", err)
	}
}

func TestNewRedisClientContextTimeout(t *testing.T) {
	cfg := loadTestConfig(t).Redis
	cfg.DB = 10
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	_, err := NewRedisClient(ctx, cfg)
	if !errors.Is(err, apperror.ErrDependencyTimeout) {
		t.Fatalf("NewRedisClient() error = %v, want DependencyTimeoutError", err)
	}
}

func TestSecretKeyCacheContextTimeout(t *testing.T) {
	_, cacheRepo, _ := newTestRedis(t)
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	err := cacheRepo.SetUserInfoAndPerms(ctx, "sk", 1, true, []string{"c4auth.add_user"})
	if !errors.Is(err, apperror.ErrDependencyTimeout) {
		t.Fatalf("SetUserInfoAndPerms() error = %v, want DependencyTimeoutError", err)
	}
	_, _, err = cacheRepo.GetUserInfo(ctx, "sk")
	if !errors.Is(err, apperror.ErrDependencyTimeout) {
		t.Fatalf("GetUserInfo() error = %v, want DependencyTimeoutError", err)
	}
}
