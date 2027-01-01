package redis

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/c4forge/server-c4auth/internal/platform/config"
	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

func loadTestConfig(t *testing.T) *config.Config {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	dir := filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "..", "configs")
	cfg, err := config.LoadForEnv("dev", dir)
	if err != nil {
		t.Fatalf("LoadForEnv() error = %v", err)
	}
	return cfg
}

func newTestRedis(t *testing.T) (context.Context, *SecretKeyCacheRepo, goredis.UniversalClient) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	t.Cleanup(cancel)
	cfg := loadTestConfig(t).Redis
	cfg.DB = 10
	client, err := NewRedisClient(ctx, cfg)
	if err != nil {
		t.Fatalf("NewRedisClient() error = %v", err)
	}
	if err := client.FlushDB(ctx).Err(); err != nil {
		t.Fatalf("FlushDB() error = %v", err)
	}
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("client.Close() error = %v", err)
		}
	})
	return ctx, NewSecretKeyCacheRepo(client), client
}

func TestSecretKeyCacheSetAndGet(t *testing.T) {
	ctx, cacheRepo, client := newTestRedis(t)
	perms := []string{"c4auth.view_user", "c4auth.add_user"}
	if err := cacheRepo.SetUserInfoAndPerms(ctx, "sk-1", 123, true, perms); err != nil {
		t.Fatalf("SetUserInfoAndPerms() error = %v", err)
	}
	raw, err := client.HGet(ctx, cacheKeyUserInfo, "sk-1").Result()
	if err != nil {
		t.Fatalf("HGet() error = %v", err)
	}
	if raw != "123|1" {
		t.Fatalf("cached user info = %q, want %q", raw, "123|1")
	}
	members, err := client.SMembers(ctx, permsKey("sk-1")).Result()
	if err != nil {
		t.Fatalf("SMembers() error = %v", err)
	}
	sort.Strings(members)
	if !reflect.DeepEqual(members, []string{"c4auth.add_user", "c4auth.view_user"}) {
		t.Fatalf("cached perms = %v", members)
	}
	if ttl := client.TTL(ctx, cacheKeyUserInfo).Val(); ttl != -1 {
		t.Fatalf("user info ttl = %v, want -1", ttl)
	}
	if ttl := client.TTL(ctx, permsKey("sk-1")).Val(); ttl != -1 {
		t.Fatalf("perms ttl = %v, want -1", ttl)
	}

	userID, isActive, err := cacheRepo.GetUserInfo(ctx, "sk-1")
	if err != nil {
		t.Fatalf("GetUserInfo() error = %v", err)
	}
	if userID != 123 || !isActive {
		t.Fatalf("GetUserInfo() = %d, %v", userID, isActive)
	}
}

func TestSecretKeyCacheGetUserInfoWithoutPerms(t *testing.T) {
	ctx, cacheRepo, client := newTestRedis(t)
	if err := client.HSet(ctx, cacheKeyUserInfo, "sk-noperms", "7|1").Err(); err != nil {
		t.Fatalf("HSet() error = %v", err)
	}
	userID, isActive, err := cacheRepo.GetUserInfo(ctx, "sk-noperms")
	if err != nil {
		t.Fatalf("GetUserInfo() error = %v", err)
	}
	if userID != 7 || !isActive {
		t.Fatalf("GetUserInfo() = %d, %v", userID, isActive)
	}
}

func TestSecretKeyCacheMissing(t *testing.T) {
	ctx, cacheRepo, _ := newTestRedis(t)
	userID, isActive, err := cacheRepo.GetUserInfo(ctx, "missing")
	if !errors.Is(err, apperror.ErrNotFound) {
		t.Fatalf("GetUserInfo() error = %v, want NotFoundError", err)
	}
	if userID != 0 || isActive {
		t.Fatalf("GetUserInfo() = %d, %v", userID, isActive)
	}
}

func TestSecretKeyCacheRefreshAndDisable(t *testing.T) {
	ctx, cacheRepo, client := newTestRedis(t)
	if err := cacheRepo.SetUserInfoAndPerms(ctx, "sk-2", 111, true, []string{"c4auth.old1", "c4auth.old2"}); err != nil {
		t.Fatalf("first SetUserInfoAndPerms() error = %v", err)
	}
	if err := cacheRepo.SetUserInfoAndPerms(ctx, "sk-2", 222, true, []string{"c4auth.new1"}); err != nil {
		t.Fatalf("second SetUserInfoAndPerms() error = %v", err)
	}
	raw, err := client.HGet(ctx, cacheKeyUserInfo, "sk-2").Result()
	if err != nil {
		t.Fatalf("HGet() error = %v", err)
	}
	if raw != "222|1" {
		t.Fatalf("cached user info = %q, want %q", raw, "222|1")
	}
	members, err := client.SMembers(ctx, permsKey("sk-2")).Result()
	if err != nil {
		t.Fatalf("SMembers() error = %v", err)
	}
	if !reflect.DeepEqual(members, []string{"c4auth.new1"}) {
		t.Fatalf("cached perms = %v, want only new permission", members)
	}

	if err := cacheRepo.SetUserInfoAndPerms(ctx, "sk-2", 222, false, nil); err != nil {
		t.Fatalf("disable SetUserInfoAndPerms() error = %v", err)
	}
	raw, err = client.HGet(ctx, cacheKeyUserInfo, "sk-2").Result()
	if err != nil {
		t.Fatalf("HGet() error = %v", err)
	}
	if raw != "222|0" {
		t.Fatalf("cached user info = %q, want %q", raw, "222|0")
	}
	members, err = client.SMembers(ctx, permsKey("sk-2")).Result()
	if err != nil {
		t.Fatalf("SMembers() error = %v", err)
	}
	if len(members) != 0 {
		t.Fatalf("cached perms = %v, want empty", members)
	}
	userID, isActive, err := cacheRepo.GetUserInfo(ctx, "sk-2")
	if err != nil {
		t.Fatalf("GetUserInfo() error = %v", err)
	}
	if userID != 222 || isActive {
		t.Fatalf("GetUserInfo() = %d, %v", userID, isActive)
	}
}

func TestSecretKeyCacheMalformedValue(t *testing.T) {
	ctx, cacheRepo, client := newTestRedis(t)
	if err := client.HSet(ctx, cacheKeyUserInfo, "bad", "not-valid").Err(); err != nil {
		t.Fatalf("HSet() error = %v", err)
	}
	_, _, err := cacheRepo.GetUserInfo(ctx, "bad")
	if !errors.Is(err, apperror.ErrDependency) {
		t.Fatalf("GetUserInfo() error = %v, want DependencyError", err)
	}
}

func TestParseUserInfo(t *testing.T) {
	cases := []struct {
		value      string
		wantUserID int64
		wantActive bool
		wantErr    bool
	}{
		{value: "7|1", wantUserID: 7, wantActive: true},
		{value: "8|0", wantUserID: 8, wantActive: false},
		{value: "bad", wantErr: true},
		{value: "x|1", wantErr: true},
		{value: "1|2", wantErr: true},
	}
	for _, tc := range cases {
		userID, active, err := parseUserInfo(tc.value)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("parseUserInfo(%q) expected error", tc.value)
			}
			continue
		}
		if err != nil {
			t.Fatalf("parseUserInfo(%q) error = %v", tc.value, err)
		}
		if userID != tc.wantUserID || active != tc.wantActive {
			t.Fatalf("parseUserInfo(%q) = %d, %v", tc.value, userID, active)
		}
	}
}
