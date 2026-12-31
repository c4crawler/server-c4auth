package server

import (
	"context"
	"errors"
	"testing"
	"time"

	authpb "github.com/c4forge/server-c4auth/proto/auth"

	"github.com/c4forge/server-c4auth/internal/auth/entity"
	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

type mockAuthService struct {
	fn func(ctx context.Context, secretKey string, perms []string) (bool, string, int64, error)
}

func (m *mockAuthService) HasPerms(ctx context.Context, secretKey string, perms []string) (bool, string, int64, error) {
	return m.fn(ctx, secretKey, perms)
}

type mockUserService struct {
	fn func(ctx context.Context, userID int64) (*entity.User, error)
}

func (m *mockUserService) GetByID(ctx context.Context, userID int64) (*entity.User, error) {
	return m.fn(ctx, userID)
}

func TestAuthServerHasPermsSuccess(t *testing.T) {
	var gotSecretKey string
	var gotPerms []string
	svc := &mockAuthService{
		fn: func(ctx context.Context, secretKey string, perms []string) (bool, string, int64, error) {
			gotSecretKey = secretKey
			gotPerms = perms
			return true, "", 42, nil
		},
	}
	srv := NewAuthServer(svc, nil)
	reply, err := srv.HasPerms(context.Background(), &authpb.HasPermsReq{
		SecretKey: "sk",
		Perms:     []string{"c4auth.add_user"},
	})
	if err != nil {
		t.Fatalf("HasPerms() error = %v", err)
	}
	if gotSecretKey != "sk" || len(gotPerms) != 1 || gotPerms[0] != "c4auth.add_user" {
		t.Fatalf("request mapping = %q, %v", gotSecretKey, gotPerms)
	}
	if !reply.GetHasPerms() || reply.GetReason() != "" || reply.GetUserId() != 42 {
		t.Fatalf("reply = %+v", reply)
	}
}

func TestAuthServerHasPermsError(t *testing.T) {
	svc := &mockAuthService{
		fn: func(context.Context, string, []string) (bool, string, int64, error) {
			return false, "", 0, apperror.NewDependencyError("db down")
		},
	}
	srv := NewAuthServer(svc, nil)
	reply, err := srv.HasPerms(context.Background(), &authpb.HasPermsReq{})
	if reply != nil {
		t.Fatalf("reply = %+v, want nil", reply)
	}
	if !errors.Is(err, apperror.ErrDependency) {
		t.Fatalf("HasPerms() error = %v, want DependencyError", err)
	}
}

func TestAuthServerGetUserInfoSuccess(t *testing.T) {
	joined := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	login := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	svc := &mockUserService{
		fn: func(ctx context.Context, userID int64) (*entity.User, error) {
			if userID != 42 {
				t.Fatalf("userID = %d, want 42", userID)
			}
			return &entity.User{
				ID:          42,
				UID:         "uid-42",
				Username:    "alice",
				FirstName:   "Alice",
				LastName:    "Wang",
				Email:       "alice@example.com",
				IsSuperuser: true,
				IsStaff:     true,
				IsActive:    true,
				DateJoined:  joined,
				LastLogin:   &login,
			}, nil
		},
	}
	srv := NewAuthServer(nil, svc)
	info, err := srv.GetUserInfo(context.Background(), &authpb.GetUserInfoReq{UserId: 42})
	if err != nil {
		t.Fatalf("GetUserInfo() error = %v", err)
	}
	if info.GetId() != 42 || info.GetUid() != "uid-42" || info.GetUsername() != "alice" {
		t.Fatalf("info = %+v", info)
	}
	if info.GetFirstName() != "Alice" || info.GetLastName() != "Wang" || info.GetEmail() != "alice@example.com" {
		t.Fatalf("info profile = %+v", info)
	}
	if !info.GetIsSuperuser() || !info.GetIsStaff() || !info.GetIsActive() {
		t.Fatalf("info flags = %+v", info)
	}
	if info.GetDateJoined() != joined.Unix() || info.GetLastLogin() != login.Unix() {
		t.Fatalf("info timestamps = %d, %d", info.GetDateJoined(), info.GetLastLogin())
	}
}

func TestAuthServerGetUserInfoNilLastLogin(t *testing.T) {
	svc := &mockUserService{
		fn: func(context.Context, int64) (*entity.User, error) {
			return &entity.User{ID: 7, DateJoined: time.Unix(100, 0)}, nil
		},
	}
	srv := NewAuthServer(nil, svc)
	info, err := srv.GetUserInfo(context.Background(), &authpb.GetUserInfoReq{UserId: 7})
	if err != nil {
		t.Fatalf("GetUserInfo() error = %v", err)
	}
	if info.GetLastLogin() != 0 {
		t.Fatalf("last_login = %d, want 0", info.GetLastLogin())
	}
}

func TestAuthServerGetUserInfoNotFound(t *testing.T) {
	svc := &mockUserService{
		fn: func(context.Context, int64) (*entity.User, error) {
			return nil, apperror.NewNotFoundError("用户不存在", "")
		},
	}
	srv := NewAuthServer(nil, svc)
	info, err := srv.GetUserInfo(context.Background(), &authpb.GetUserInfoReq{UserId: 999})
	if info != nil {
		t.Fatalf("info = %+v, want nil", info)
	}
	if !errors.Is(err, apperror.ErrNotFound) {
		t.Fatalf("GetUserInfo() error = %v, want NotFoundError", err)
	}
}

func TestAuthServerGetUserInfoNilUser(t *testing.T) {
	svc := &mockUserService{
		fn: func(context.Context, int64) (*entity.User, error) {
			return nil, nil
		},
	}
	srv := NewAuthServer(nil, svc)
	_, err := srv.GetUserInfo(context.Background(), &authpb.GetUserInfoReq{UserId: 1})
	if !errors.Is(err, apperror.ErrInternal) {
		t.Fatalf("GetUserInfo() error = %v, want InternalError", err)
	}
}
