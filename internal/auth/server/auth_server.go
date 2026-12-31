// Package server 实现 auth 模块的 gRPC 接口。
package server

import (
	"context"
	"time"

	authpb "github.com/c4forge/server-c4auth/proto/auth"

	"github.com/c4forge/server-c4auth/internal/auth/entity"
	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

// AuthService 鉴权业务服务接口。
type AuthService interface {
	HasPerms(ctx context.Context, secretKey string, perms []string) (bool, string, int64, error)
}

// UserService 用户业务服务接口。
type UserService interface {
	GetByID(ctx context.Context, userID int64) (*entity.User, error)
}

// AuthServer auth gRPC 服务实现。
type AuthServer struct {
	authpb.UnimplementedAuthServer
	authService AuthService
	userService UserService
}

// NewAuthServer 创建 auth gRPC 服务实现。
func NewAuthServer(authService AuthService, userService UserService) *AuthServer {
	return &AuthServer{authService: authService, userService: userService}
}

// HasPerms 判断用户是否拥有请求的全部权限。
func (s *AuthServer) HasPerms(ctx context.Context, req *authpb.HasPermsReq) (*authpb.HasPermsReply, error) {
	hasPerms, reason, userID, err := s.authService.HasPerms(ctx, req.GetSecretKey(), req.GetPerms())
	if err != nil {
		return nil, err
	}
	return &authpb.HasPermsReply{
		HasPerms: hasPerms,
		Reason:   reason,
		UserId:   userID,
	}, nil
}

// GetUserInfo 查询用户信息。
func (s *AuthServer) GetUserInfo(ctx context.Context, req *authpb.GetUserInfoReq) (*authpb.UserInfo, error) {
	user, err := s.userService.GetByID(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apperror.NewInternalError("查询到的用户为空")
	}
	return &authpb.UserInfo{
		Id:          user.ID,
		Uid:         user.UID,
		Username:    user.Username,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		Email:       user.Email,
		IsSuperuser: user.IsSuperuser,
		IsStaff:     user.IsStaff,
		IsActive:    user.IsActive,
		DateJoined:  user.DateJoined.Unix(),
		LastLogin:   unixOrZero(user.LastLogin),
	}, nil
}

func unixOrZero(value *time.Time) int64 {
	if value == nil {
		return 0
	}
	return value.Unix()
}
