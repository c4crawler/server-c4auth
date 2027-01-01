package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/c4forge/server-c4auth/internal/auth/entity"
	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

type mockUserRepo struct {
	getByID           func(ctx context.Context, userID int64) (*entity.User, error)
	getBySecretKey    func(ctx context.Context, secretKey string) (*entity.User, error)
	getAllPermissions func(ctx context.Context, user *entity.User) ([]string, error)
}

func (m *mockUserRepo) GetByID(ctx context.Context, userID int64) (*entity.User, error) {
	if m.getByID == nil {
		return nil, apperror.NewNotFoundError("用户不存在", "")
	}
	return m.getByID(ctx, userID)
}

func (m *mockUserRepo) GetBySecretKey(ctx context.Context, secretKey string) (*entity.User, error) {
	if m.getBySecretKey == nil {
		return nil, apperror.NewNotFoundError("用户不存在", "")
	}
	return m.getBySecretKey(ctx, secretKey)
}

func (m *mockUserRepo) GetAllPermissions(ctx context.Context, user *entity.User) ([]string, error) {
	if m.getAllPermissions == nil {
		return nil, nil
	}
	return m.getAllPermissions(ctx, user)
}

type mockCacheRepo struct {
	getUserInfo         func(ctx context.Context, secretKey string) (int64, bool, error)
	setUserInfoAndPerms func(ctx context.Context, secretKey string, userID int64, isActive bool, perms []string) error
	setCalls            int
	lastSecretKey       string
	lastUserID          int64
	lastActive          bool
	lastPerms           []string
}

func (m *mockCacheRepo) GetUserInfo(ctx context.Context, secretKey string) (int64, bool, error) {
	if m.getUserInfo == nil {
		return 0, false, nil
	}
	return m.getUserInfo(ctx, secretKey)
}

func (m *mockCacheRepo) SetUserInfoAndPerms(ctx context.Context, secretKey string, userID int64, isActive bool, perms []string) error {
	m.setCalls++
	m.lastSecretKey = secretKey
	m.lastUserID = userID
	m.lastActive = isActive
	m.lastPerms = perms
	if m.setUserInfoAndPerms == nil {
		return nil
	}
	return m.setUserInfoAndPerms(ctx, secretKey, userID, isActive, perms)
}

func TestUserServiceGetByID(t *testing.T) {
	joined := time.Now()
	user := &entity.User{ID: 7, Username: "alice", DateJoined: joined}
	svc := NewUserService(&mockUserRepo{
		getByID: func(ctx context.Context, userID int64) (*entity.User, error) {
			if userID != 7 {
				t.Fatalf("userID = %d, want 7", userID)
			}
			return user, nil
		},
	})
	got, err := svc.GetByID(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got != user {
		t.Fatalf("GetByID() = %#v, want %#v", got, user)
	}
}

func TestUserServiceGetByIDErrors(t *testing.T) {
	cases := []struct {
		name    string
		repoErr error
		wantErr error
	}{
		{name: "not_found", repoErr: apperror.NewNotFoundError("用户不存在", ""), wantErr: apperror.ErrNotFound},
		{name: "dependency", repoErr: apperror.NewDependencyError("db down"), wantErr: apperror.ErrDependency},
		{name: "unknown", repoErr: errors.New("raw error"), wantErr: apperror.ErrInternal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewUserService(&mockUserRepo{
				getByID: func(context.Context, int64) (*entity.User, error) {
					return nil, tc.repoErr
				},
			})
			_, err := svc.GetByID(context.Background(), 1)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("GetByID() error = %v, want errors.Is(%v)", err, tc.wantErr)
			}
			var appErr *apperror.Error
			if !errors.As(err, &appErr) {
				t.Fatalf("GetByID() error %v is not platform error", err)
			}
		})
	}
}

func TestAuthServiceHasPermsAllSatisfied(t *testing.T) {
	user := &entity.User{ID: 11, IsActive: true}
	userRepo := &mockUserRepo{
		getBySecretKey: func(ctx context.Context, secretKey string) (*entity.User, error) {
			if secretKey != "sk" {
				t.Fatalf("secretKey = %q", secretKey)
			}
			return user, nil
		},
		getAllPermissions: func(ctx context.Context, got *entity.User) ([]string, error) {
			if got != user {
				t.Fatalf("user = %#v", got)
			}
			return []string{"c4auth.add_user", "c4auth.view_user"}, nil
		},
	}
	cacheRepo := &mockCacheRepo{}
	svc := NewAuthService(userRepo, cacheRepo)
	hasPerms, reason, userID, err := svc.HasPerms(context.Background(), "sk", []string{"c4auth.add_user"})
	if err != nil {
		t.Fatalf("HasPerms() error = %v", err)
	}
	if !hasPerms || reason != "" || userID != 11 {
		t.Fatalf("HasPerms() = %v, %q, %d", hasPerms, reason, userID)
	}
	if cacheRepo.setCalls != 1 || cacheRepo.lastSecretKey != "sk" || cacheRepo.lastUserID != 11 || !cacheRepo.lastActive {
		t.Fatalf("cache call = %+v", cacheRepo)
	}
	if !reflect.DeepEqual(cacheRepo.lastPerms, []string{"c4auth.add_user", "c4auth.view_user"}) {
		t.Fatalf("cache perms = %v", cacheRepo.lastPerms)
	}
}

func TestAuthServiceHasPermsEmptyRequestPerms(t *testing.T) {
	user := &entity.User{ID: 12, IsActive: true}
	svc := NewAuthService(&mockUserRepo{
		getBySecretKey: func(context.Context, string) (*entity.User, error) { return user, nil },
	}, &mockCacheRepo{})
	hasPerms, reason, userID, err := svc.HasPerms(context.Background(), "sk", nil)
	if err != nil || !hasPerms || reason != "" || userID != 12 {
		t.Fatalf("HasPerms() = %v, %q, %d, %v", hasPerms, reason, userID, err)
	}
}

func TestAuthServiceHasPermsDenied(t *testing.T) {
	user := &entity.User{ID: 11, IsActive: true}
	cacheRepo := &mockCacheRepo{}
	svc := NewAuthService(&mockUserRepo{
		getBySecretKey: func(context.Context, string) (*entity.User, error) { return user, nil },
		getAllPermissions: func(context.Context, *entity.User) ([]string, error) {
			return []string{"c4auth.add_user"}, nil
		},
	}, cacheRepo)
	hasPerms, reason, userID, err := svc.HasPerms(context.Background(), "sk", []string{"c4auth.add_user", "c4auth.view_user"})
	if err != nil {
		t.Fatalf("HasPerms() error = %v", err)
	}
	if hasPerms || reason != entity.ReasonPermissionDenied || userID != 11 {
		t.Fatalf("HasPerms() = %v, %q, %d", hasPerms, reason, userID)
	}
	if cacheRepo.setCalls != 1 || !cacheRepo.lastActive {
		t.Fatalf("cache call = %+v", cacheRepo)
	}
}

func TestAuthServiceHasPermsUserNotFound(t *testing.T) {
	cacheRepo := &mockCacheRepo{}
	svc := NewAuthService(&mockUserRepo{
		getBySecretKey: func(context.Context, string) (*entity.User, error) {
			return nil, apperror.NewNotFoundError("用户不存在", "")
		},
	}, cacheRepo)
	hasPerms, reason, userID, err := svc.HasPerms(context.Background(), "missing", []string{"c4auth.add_user"})
	if err != nil {
		t.Fatalf("HasPerms() error = %v", err)
	}
	if hasPerms || reason != entity.ReasonUserNotFound || userID != 0 {
		t.Fatalf("HasPerms() = %v, %q, %d", hasPerms, reason, userID)
	}
	if cacheRepo.setCalls != 0 {
		t.Fatalf("cache should not be written, calls = %d", cacheRepo.setCalls)
	}
}

func TestAuthServiceHasPermsNilUser(t *testing.T) {
	svc := NewAuthService(&mockUserRepo{
		getBySecretKey: func(context.Context, string) (*entity.User, error) { return nil, nil },
	}, &mockCacheRepo{})
	hasPerms, reason, userID, err := svc.HasPerms(context.Background(), "missing", nil)
	if err != nil || hasPerms || reason != entity.ReasonUserNotFound || userID != 0 {
		t.Fatalf("HasPerms() = %v, %q, %d, %v", hasPerms, reason, userID, err)
	}
}

func TestAuthServiceHasPermsDisabled(t *testing.T) {
	user := &entity.User{ID: 15, IsActive: false}
	cacheRepo := &mockCacheRepo{}
	svc := NewAuthService(&mockUserRepo{
		getBySecretKey: func(context.Context, string) (*entity.User, error) { return user, nil },
	}, cacheRepo)
	hasPerms, reason, userID, err := svc.HasPerms(context.Background(), "sk", []string{"c4auth.add_user"})
	if err != nil {
		t.Fatalf("HasPerms() error = %v", err)
	}
	if hasPerms || reason != entity.ReasonUserDisabled || userID != 15 {
		t.Fatalf("HasPerms() = %v, %q, %d", hasPerms, reason, userID)
	}
	if cacheRepo.setCalls != 1 || cacheRepo.lastActive || cacheRepo.lastUserID != 15 || len(cacheRepo.lastPerms) != 0 {
		t.Fatalf("cache call = %+v", cacheRepo)
	}
}

func TestAuthServiceHasPermsErrors(t *testing.T) {
	user := &entity.User{ID: 20, IsActive: true}
	disabledUser := &entity.User{ID: 21, IsActive: false}
	cases := []struct {
		name      string
		userRepo  *mockUserRepo
		cacheRepo *mockCacheRepo
		wantErr   error
	}{
		{
			name: "get_by_secret_key_platform_error",
			userRepo: &mockUserRepo{
				getBySecretKey: func(context.Context, string) (*entity.User, error) {
					return nil, apperror.NewDependencyError("db down")
				},
			},
			cacheRepo: &mockCacheRepo{},
			wantErr:   apperror.ErrDependency,
		},
		{
			name: "get_by_secret_key_unknown_error",
			userRepo: &mockUserRepo{
				getBySecretKey: func(context.Context, string) (*entity.User, error) {
					return nil, errors.New("raw")
				},
			},
			cacheRepo: &mockCacheRepo{},
			wantErr:   apperror.ErrInternal,
		},
		{
			name: "disabled_cache_error",
			userRepo: &mockUserRepo{
				getBySecretKey: func(context.Context, string) (*entity.User, error) { return disabledUser, nil },
			},
			cacheRepo: &mockCacheRepo{
				setUserInfoAndPerms: func(context.Context, string, int64, bool, []string) error {
					return apperror.NewDependencyTimeoutError("timeout")
				},
			},
			wantErr: apperror.ErrDependencyTimeout,
		},
		{
			name: "permissions_error",
			userRepo: &mockUserRepo{
				getBySecretKey: func(context.Context, string) (*entity.User, error) { return user, nil },
				getAllPermissions: func(context.Context, *entity.User) ([]string, error) {
					return nil, apperror.NewDependencyError("db down")
				},
			},
			cacheRepo: &mockCacheRepo{},
			wantErr:   apperror.ErrDependency,
		},
		{
			name: "permissions_unknown_error",
			userRepo: &mockUserRepo{
				getBySecretKey: func(context.Context, string) (*entity.User, error) { return user, nil },
				getAllPermissions: func(context.Context, *entity.User) ([]string, error) {
					return nil, errors.New("raw")
				},
			},
			cacheRepo: &mockCacheRepo{},
			wantErr:   apperror.ErrInternal,
		},
		{
			name: "active_cache_error",
			userRepo: &mockUserRepo{
				getBySecretKey: func(context.Context, string) (*entity.User, error) { return user, nil },
				getAllPermissions: func(context.Context, *entity.User) ([]string, error) {
					return nil, nil
				},
			},
			cacheRepo: &mockCacheRepo{
				setUserInfoAndPerms: func(context.Context, string, int64, bool, []string) error {
					return apperror.NewDependencyError("redis down")
				},
			},
			wantErr: apperror.ErrDependency,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewAuthService(tc.userRepo, tc.cacheRepo)
			_, _, _, err := svc.HasPerms(context.Background(), "sk", []string{"c4auth.add_user"})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("HasPerms() error = %v, want errors.Is(%v)", err, tc.wantErr)
			}
			var appErr *apperror.Error
			if !errors.As(err, &appErr) {
				t.Fatalf("HasPerms() error %v is not platform error", err)
			}
		})
	}
}

func TestAuthServiceVerifySecretKeySuccess(t *testing.T) {
	var gotSecretKey string
	cacheRepo := &mockCacheRepo{
		getUserInfo: func(ctx context.Context, secretKey string) (int64, bool, error) {
			gotSecretKey = secretKey
			return 12, true, nil
		},
	}
	svc := NewAuthService(nil, cacheRepo)
	if err := svc.VerifySecretKey(context.Background(), "sk-valid"); err != nil {
		t.Fatalf("VerifySecretKey() error = %v", err)
	}
	if gotSecretKey != "sk-valid" {
		t.Fatalf("secretKey = %q", gotSecretKey)
	}
}

func TestAuthServiceVerifySecretKeyNotFound(t *testing.T) {
	cacheRepo := &mockCacheRepo{
		getUserInfo: func(context.Context, string) (int64, bool, error) {
			return 0, false, apperror.NewNotFoundError("缓存中不存在该密钥", "")
		},
	}
	svc := NewAuthService(nil, cacheRepo)
	err := svc.VerifySecretKey(context.Background(), "sk-missing")
	if !errors.Is(err, apperror.ErrUnauthorized) {
		t.Fatalf("VerifySecretKey() error = %v, want UnauthorizedError", err)
	}
	var appErr *apperror.Error
	if !errors.As(err, &appErr) || appErr.Type != apperror.TypeUnauthorized {
		t.Fatalf("VerifySecretKey() error = %#v, want platform UnauthorizedError", err)
	}
	if appErr.Message != "未认证" {
		t.Fatalf("message = %q, want 未认证", appErr.Message)
	}
}

func TestAuthServiceVerifySecretKeyDisabled(t *testing.T) {
	cacheRepo := &mockCacheRepo{
		getUserInfo: func(context.Context, string) (int64, bool, error) {
			return 15, false, nil
		},
	}
	svc := NewAuthService(nil, cacheRepo)
	err := svc.VerifySecretKey(context.Background(), "sk-disabled")
	if !errors.Is(err, apperror.ErrForbidden) {
		t.Fatalf("VerifySecretKey() error = %v, want ForbiddenError", err)
	}
	var appErr *apperror.Error
	if !errors.As(err, &appErr) || appErr.Type != apperror.TypeForbidden {
		t.Fatalf("VerifySecretKey() error = %#v, want platform ForbiddenError", err)
	}
}

func TestAuthServiceVerifySecretKeyErrors(t *testing.T) {
	cases := []struct {
		name    string
		repoErr error
		wantErr error
	}{
		{name: "dependency", repoErr: apperror.NewDependencyError("redis down"), wantErr: apperror.ErrDependency},
		{name: "dependency_timeout", repoErr: apperror.NewDependencyTimeoutError("redis timeout"), wantErr: apperror.ErrDependencyTimeout},
		{name: "unknown", repoErr: errors.New("raw error"), wantErr: apperror.ErrInternal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cacheRepo := &mockCacheRepo{
				getUserInfo: func(context.Context, string) (int64, bool, error) {
					return 0, false, tc.repoErr
				},
			}
			svc := NewAuthService(nil, cacheRepo)
			err := svc.VerifySecretKey(context.Background(), "sk")
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("VerifySecretKey() error = %v, want errors.Is(%v)", err, tc.wantErr)
			}
			var appErr *apperror.Error
			if !errors.As(err, &appErr) {
				t.Fatalf("VerifySecretKey() error %v is not platform error", err)
			}
		})
	}
}

func TestWrapServiceErrorNil(t *testing.T) {
	if err := wrapServiceError(nil); err != nil {
		t.Fatalf("wrapServiceError(nil) = %v", err)
	}
}
