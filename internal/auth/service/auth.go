package service

import (
	"context"
	"errors"
	"log/slog"

	"github.com/c4forge/server-c4auth/internal/auth/entity"
	"github.com/c4forge/server-c4auth/internal/auth/repo"
	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

// AuthService 鉴权业务服务。
type AuthService struct {
	userRepo  repo.UserRepo
	cacheRepo repo.SecretKeyCacheRepo
}

// NewAuthService 创建鉴权业务服务。
func NewAuthService(userRepo repo.UserRepo, cacheRepo repo.SecretKeyCacheRepo) *AuthService {
	return &AuthService{userRepo: userRepo, cacheRepo: cacheRepo}
}

// VerifySecretKey 通过缓存校验密钥对应状态。
func (s *AuthService) VerifySecretKey(ctx context.Context, secretKey string) error {
	_, isActive, err := s.cacheRepo.GetUserInfo(ctx, secretKey)
	if err != nil {
		if errors.Is(err, apperror.ErrNotFound) {
			return apperror.NewUnauthorizedError("未认证", err.Error())
		}
		return wrapServiceError(err)
	}
	if !isActive {
		return apperror.NewForbiddenError("用户已禁用", "")
	}
	return nil
}

// HasPerms 判断密钥对应用户是否拥有权限列表中的全部权限。
func (s *AuthService) HasPerms(ctx context.Context, secretKey string, perms []string) (bool, string, int64, error) {
	user, err := s.userRepo.GetBySecretKey(ctx, secretKey)
	if err != nil {
		if errors.Is(err, apperror.ErrNotFound) {
			slog.Warn("未知的sk:" + secretKey)
			return false, entity.ReasonUserNotFound, 0, nil
		}
		return false, "", 0, wrapServiceError(err)
	}
	if user == nil {
		slog.Warn("未知的sk:" + secretKey)
		return false, entity.ReasonUserNotFound, 0, nil
	}
	if !user.IsActive {
		if err := s.cacheRepo.SetUserInfoAndPerms(ctx, secretKey, user.ID, false, nil); err != nil {
			return false, "", 0, wrapServiceError(err)
		}
		return false, entity.ReasonUserDisabled, user.ID, nil
	}
	userPerms, err := s.userRepo.GetAllPermissions(ctx, user)
	if err != nil {
		return false, "", 0, wrapServiceError(err)
	}
	if err := s.cacheRepo.SetUserInfoAndPerms(ctx, secretKey, user.ID, true, userPerms); err != nil {
		return false, "", 0, wrapServiceError(err)
	}
	permissionSet := make(map[string]struct{}, len(userPerms))
	for _, permission := range userPerms {
		permissionSet[permission] = struct{}{}
	}
	for _, permission := range perms {
		if _, ok := permissionSet[permission]; !ok {
			return false, entity.ReasonPermissionDenied, user.ID, nil
		}
	}
	return true, "", user.ID, nil
}
