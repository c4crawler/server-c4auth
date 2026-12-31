package impl

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/redis/go-redis/v9"

	"github.com/c4forge/server-c4auth/internal/auth/repo"
)

const (
	cacheKeyUserInfo    = "c4auth:sk2user-info"
	cacheKeyPermsPrefix = "c4auth:sk2perms:"
)

// SecretKeyCacheRepo 基于 Redis 的密钥缓存实现。
type SecretKeyCacheRepo struct {
	client redis.UniversalClient
}

var _ repo.SecretKeyCacheRepo = (*SecretKeyCacheRepo)(nil)

// NewSecretKeyCacheRepo 创建密钥缓存实现。
func NewSecretKeyCacheRepo(client redis.UniversalClient) *SecretKeyCacheRepo {
	return &SecretKeyCacheRepo{client: client}
}

// GetUserInfo 读取密钥对应的用户信息与权限。
func (r *SecretKeyCacheRepo) GetUserInfo(ctx context.Context, secretKey string) (int64, bool, []string, error) {
	value, err := r.client.HGet(ctx, cacheKeyUserInfo, secretKey).Result()
	if errors.Is(err, redis.Nil) {
		return 0, false, nil, nil
	}
	if err != nil {
		return 0, false, nil, wrapDependencyError(err)
	}
	userID, isActive, parseErr := parseUserInfo(value)
	if parseErr != nil {
		return 0, false, nil, wrapDependencyError(parseErr)
	}
	permissions, err := r.client.SMembers(ctx, permsKey(secretKey)).Result()
	if err != nil {
		return 0, false, nil, wrapDependencyError(err)
	}
	sort.Strings(permissions)
	return userID, isActive, permissions, nil
}

// SetUserInfoAndPerms 原子刷新用户信息与权限缓存。
func (r *SecretKeyCacheRepo) SetUserInfoAndPerms(ctx context.Context, secretKey string, userID int64, isActive bool, perms []string) error {
	activeValue := "0"
	if isActive {
		activeValue = "1"
	}
	pipeline := r.client.Pipeline()
	pipeline.HSet(ctx, cacheKeyUserInfo, secretKey, fmt.Sprintf("%d|%s", userID, activeValue))
	pipeline.Del(ctx, permsKey(secretKey))
	if len(perms) > 0 {
		members := make([]any, len(perms))
		for i, permission := range perms {
			members[i] = permission
		}
		pipeline.SAdd(ctx, permsKey(secretKey), members...)
	}
	if _, err := pipeline.Exec(ctx); err != nil {
		return wrapDependencyError(err)
	}
	return nil
}

func permsKey(secretKey string) string {
	return cacheKeyPermsPrefix + secretKey
}

func parseUserInfo(value string) (int64, bool, error) {
	parts := strings.Split(value, "|")
	if len(parts) != 2 {
		return 0, false, errors.New("缓存用户信息格式不正确")
	}
	userID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, false, fmt.Errorf("解析用户标识失败: %w", err)
	}
	var isActive bool
	switch parts[1] {
	case "0":
		isActive = false
	case "1":
		isActive = true
	default:
		return 0, false, errors.New("解析用户可用状态失败")
	}
	return userID, isActive, nil
}
