package service

import (
	"context"

	"github.com/c4forge/server-c4auth/internal/auth/entity"
	"github.com/c4forge/server-c4auth/internal/auth/repo"
)

// UserService 用户业务服务。
type UserService struct {
	userRepo repo.UserRepo
}

// NewUserService 创建用户业务服务。
func NewUserService(userRepo repo.UserRepo) *UserService {
	return &UserService{userRepo: userRepo}
}

// GetByID 按用户标识查询用户。
func (s *UserService) GetByID(ctx context.Context, userID int64) (*entity.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, wrapServiceError(err)
	}
	return user, nil
}
