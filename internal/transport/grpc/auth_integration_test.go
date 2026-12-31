package grpcserver

import (
	"context"
	"testing"
	"time"

	googlegrpc "google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	authpb "github.com/c4forge/server-c4auth/proto/auth"

	"github.com/c4forge/server-c4auth/internal/auth/entity"
	"github.com/c4forge/server-c4auth/internal/auth/repo"
	"github.com/c4forge/server-c4auth/internal/auth/server"
	"github.com/c4forge/server-c4auth/internal/auth/service"
	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

type integrationUserRepo struct {
	users map[int64]*entity.User
	perms map[int64][]string
}

var _ repo.UserRepo = (*integrationUserRepo)(nil)

func (r *integrationUserRepo) GetByID(ctx context.Context, userID int64) (*entity.User, error) {
	user, ok := r.users[userID]
	if !ok {
		return nil, apperror.NewNotFoundError("用户不存在", "")
	}
	return user, nil
}

func (r *integrationUserRepo) GetBySecretKey(ctx context.Context, secretKey string) (*entity.User, error) {
	for _, user := range r.users {
		if user.SecretKey == secretKey {
			return user, nil
		}
	}
	return nil, apperror.NewNotFoundError("用户不存在", "")
}

func (r *integrationUserRepo) GetAllPermissions(ctx context.Context, user *entity.User) ([]string, error) {
	return r.perms[user.ID], nil
}

type integrationCacheRepo struct {
	setCalls int
}

var _ repo.SecretKeyCacheRepo = (*integrationCacheRepo)(nil)

func (r *integrationCacheRepo) GetUserInfo(ctx context.Context, secretKey string) (int64, bool, []string, error) {
	return 0, false, nil, nil
}

func (r *integrationCacheRepo) SetUserInfoAndPerms(ctx context.Context, secretKey string, userID int64, isActive bool, perms []string) error {
	r.setCalls++
	return nil
}

func TestAuthServiceOverGRPC(t *testing.T) {
	joined := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	login := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	users := map[int64]*entity.User{
		1: {
			ID: 1, UID: "uid-1", SecretKey: "sk-active", Username: "alice",
			FirstName: "Alice", LastName: "Wang", Email: "alice@example.com",
			IsStaff: true, IsActive: true, DateJoined: joined, LastLogin: &login,
		},
		2: {
			ID: 2, UID: "uid-2", SecretKey: "sk-disabled", Username: "bob",
			IsActive: false, DateJoined: joined,
		},
	}
	userRepo := &integrationUserRepo{
		users: users,
		perms: map[int64][]string{
			1: {"c4auth.add_user", "c4auth.view_user"},
			2: {"c4auth.add_user"},
		},
	}
	cacheRepo := &integrationCacheRepo{}
	userService := service.NewUserService(userRepo)
	authService := service.NewAuthService(userRepo, cacheRepo)
	authServer := server.NewAuthServer(authService, userService)

	srv, _ := startTestServer(t, func(s *googlegrpc.Server) {
		authpb.RegisterAuthServer(s, authServer)
	})
	conn := dialTestServer(t, srv.Addr())
	client := authpb.NewAuthClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	reply, err := client.HasPerms(ctx, &authpb.HasPermsReq{
		SecretKey: "sk-active",
		Perms:     []string{"c4auth.add_user"},
	})
	if err != nil {
		t.Fatalf("HasPerms() error = %v", err)
	}
	if !reply.GetHasPerms() || reply.GetReason() != "" || reply.GetUserId() != 1 {
		t.Fatalf("HasPerms(active) = %+v", reply)
	}

	denied, err := client.HasPerms(ctx, &authpb.HasPermsReq{
		SecretKey: "sk-active",
		Perms:     []string{"c4auth.delete_user"},
	})
	if err != nil {
		t.Fatalf("HasPerms() error = %v", err)
	}
	if denied.GetHasPerms() || denied.GetReason() != entity.ReasonPermissionDenied || denied.GetUserId() != 1 {
		t.Fatalf("HasPerms(denied) = %+v", denied)
	}

	disabled, err := client.HasPerms(ctx, &authpb.HasPermsReq{SecretKey: "sk-disabled"})
	if err != nil {
		t.Fatalf("HasPerms() error = %v", err)
	}
	if disabled.GetHasPerms() || disabled.GetReason() != entity.ReasonUserDisabled || disabled.GetUserId() != 2 {
		t.Fatalf("HasPerms(disabled) = %+v", disabled)
	}

	missing, err := client.HasPerms(ctx, &authpb.HasPermsReq{SecretKey: "missing"})
	if err != nil {
		t.Fatalf("HasPerms() error = %v", err)
	}
	if missing.GetHasPerms() || missing.GetReason() != entity.ReasonUserNotFound || missing.GetUserId() != 0 {
		t.Fatalf("HasPerms(missing) = %+v", missing)
	}

	info, err := client.GetUserInfo(ctx, &authpb.GetUserInfoReq{UserId: 1})
	if err != nil {
		t.Fatalf("GetUserInfo() error = %v", err)
	}
	if info.GetId() != 1 || info.GetUid() != "uid-1" || info.GetUsername() != "alice" {
		t.Fatalf("GetUserInfo() = %+v", info)
	}
	if info.GetFirstName() != "Alice" || info.GetLastName() != "Wang" || info.GetEmail() != "alice@example.com" {
		t.Fatalf("GetUserInfo() profile = %+v", info)
	}
	if !info.GetIsStaff() || !info.GetIsActive() || info.GetIsSuperuser() {
		t.Fatalf("GetUserInfo() flags = %+v", info)
	}
	if info.GetDateJoined() != joined.Unix() || info.GetLastLogin() != login.Unix() {
		t.Fatalf("GetUserInfo() timestamps = %d, %d", info.GetDateJoined(), info.GetLastLogin())
	}

	_, err = client.GetUserInfo(ctx, &authpb.GetUserInfoReq{UserId: 99})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("GetUserInfo(missing) code = %s, err = %v, want NotFound", status.Code(err), err)
	}
	if status.Convert(err).Message() != "用户不存在" {
		t.Fatalf("GetUserInfo(missing) message = %q", status.Convert(err).Message())
	}
	if cacheRepo.setCalls != 3 {
		t.Fatalf("cache set calls = %d, want 3", cacheRepo.setCalls)
	}
}
