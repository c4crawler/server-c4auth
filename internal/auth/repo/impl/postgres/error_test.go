package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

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
