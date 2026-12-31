package impl

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

type timeoutError struct{}

func (timeoutError) Error() string { return "timeout" }
func (timeoutError) Timeout() bool { return true }

func TestWrapDependencyError(t *testing.T) {
	if err := wrapDependencyError(nil); err != nil {
		t.Fatalf("wrapDependencyError(nil) = %v", err)
	}
	platformErr := apperror.NewNotFoundError("用户不存在", "")
	if got := wrapDependencyError(platformErr); got != platformErr {
		t.Fatalf("wrapDependencyError(platform) = %v, want original", got)
	}
	if got := wrapDependencyError(context.DeadlineExceeded); !errors.Is(got, apperror.ErrDependencyTimeout) {
		t.Fatalf("wrapDependencyError(deadline) = %v", got)
	}
	if got := wrapDependencyError(os.ErrDeadlineExceeded); !errors.Is(got, apperror.ErrDependencyTimeout) {
		t.Fatalf("wrapDependencyError(os deadline) = %v", got)
	}
	if got := wrapDependencyError(timeoutError{}); !errors.Is(got, apperror.ErrDependencyTimeout) {
		t.Fatalf("wrapDependencyError(net timeout) = %v", got)
	}
	if got := wrapDependencyError(errors.New("boom")); !errors.Is(got, apperror.ErrDependency) {
		t.Fatalf("wrapDependencyError(boom) = %v", got)
	}
}

func TestNewPostgresDBConnectionFailure(t *testing.T) {
	cfg := testConfig.PostgreSQL
	cfg.Port = 1
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := NewPostgresDB(ctx, cfg)
	if !errors.Is(err, apperror.ErrDependency) {
		t.Fatalf("NewPostgresDB() error = %v, want DependencyError", err)
	}
}

func TestNewPostgresDBContextTimeout(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	_, err := NewPostgresDB(ctx, testConfig.PostgreSQL)
	if !errors.Is(err, apperror.ErrDependencyTimeout) {
		t.Fatalf("NewPostgresDB() error = %v, want DependencyTimeoutError", err)
	}
}

func TestNewRedisClientConnectionFailure(t *testing.T) {
	cfg := testConfig.Redis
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
	cfg := testConfig.Redis
	cfg.DB = 10
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	_, err := NewRedisClient(ctx, cfg)
	if !errors.Is(err, apperror.ErrDependencyTimeout) {
		t.Fatalf("NewRedisClient() error = %v, want DependencyTimeoutError", err)
	}
}

func TestUserRepoContextTimeout(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	userRepo := NewUserRepo(testDB)
	_, err := userRepo.GetByID(ctx, 1)
	if !errors.Is(err, apperror.ErrDependencyTimeout) {
		t.Fatalf("GetByID() error = %v, want DependencyTimeoutError", err)
	}
}

func TestUserRepoDependencyFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := testDB.BeginTxx(ctx, nil)
	if err != nil {
		t.Fatalf("BeginTxx() error = %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatalf("Rollback() error = %v", err)
	}
	userRepo := NewUserRepo(tx)
	_, err = userRepo.GetByID(ctx, 1)
	if !errors.Is(err, apperror.ErrDependency) {
		t.Fatalf("GetByID() error = %v, want DependencyError", err)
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
	_, _, _, err = cacheRepo.GetUserInfo(ctx, "sk")
	if !errors.Is(err, apperror.ErrDependencyTimeout) {
		t.Fatalf("GetUserInfo() error = %v, want DependencyTimeoutError", err)
	}
}
