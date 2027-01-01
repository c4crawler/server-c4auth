package postgres

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/c4forge/server-c4auth/internal/auth/entity"
	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

func TestUserRepoGetByID(t *testing.T) {
	ctx, tx, userRepo := newTestTx(t)
	login := time.Date(2025, 6, 7, 8, 9, 10, 0, time.UTC)
	insertUser(t, ctx, tx, 101, "alice", "sk-alice", false, true, &login)

	user, err := userRepo.GetByID(ctx, 101)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if user.ID != 101 || user.UID != "00000000-0000-0000-0000-000000000101" {
		t.Fatalf("user id/uid = %d/%s", user.ID, user.UID)
	}
	if user.SecretKey != "sk-alice" || user.Username != "alice" || user.Password != "pass-hash" {
		t.Fatalf("user credentials = %+v", user)
	}
	if user.FirstName != "First" || user.LastName != "Last" || user.Email != "alice@example.com" {
		t.Fatalf("user profile = %+v", user)
	}
	if user.IsSuperuser || user.IsStaff || !user.IsActive {
		t.Fatalf("user flags = %+v", user)
	}
	if !user.DateJoined.Equal(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)) {
		t.Fatalf("date_joined = %s", user.DateJoined)
	}
	if user.LastLogin == nil || !user.LastLogin.Equal(login) {
		t.Fatalf("last_login = %v", user.LastLogin)
	}
}

func TestUserRepoGetByIDNotFound(t *testing.T) {
	ctx, _, userRepo := newTestTx(t)
	_, err := userRepo.GetByID(ctx, 9999)
	if !errors.Is(err, apperror.ErrNotFound) {
		t.Fatalf("GetByID() error = %v, want NotFound", err)
	}
}

func TestUserRepoGetBySecretKey(t *testing.T) {
	ctx, tx, userRepo := newTestTx(t)
	insertUser(t, ctx, tx, 102, "bob", "sk-bob", true, false, nil)

	user, err := userRepo.GetBySecretKey(ctx, "sk-bob")
	if err != nil {
		t.Fatalf("GetBySecretKey() error = %v", err)
	}
	if user.ID != 102 || user.Username != "bob" || !user.IsSuperuser || user.IsActive {
		t.Fatalf("user = %+v", user)
	}
	if user.LastLogin != nil {
		t.Fatalf("last_login = %v, want nil", user.LastLogin)
	}
}

func TestUserRepoGetBySecretKeyNotFound(t *testing.T) {
	ctx, _, userRepo := newTestTx(t)
	_, err := userRepo.GetBySecretKey(ctx, "missing")
	if !errors.Is(err, apperror.ErrNotFound) {
		t.Fatalf("GetBySecretKey() error = %v, want NotFound", err)
	}
}

func TestUserRepoGetAllPermissionsSuperuser(t *testing.T) {
	ctx, tx, userRepo := newTestTx(t)
	insertUser(t, ctx, tx, 201, "root", "sk-root", true, true, nil)
	insertContentType(t, ctx, tx, 1, "c4auth", "user")
	insertContentType(t, ctx, tx, 2, "c4admin", "user")
	insertPermission(t, ctx, tx, 1, 1, "add_user")
	insertPermission(t, ctx, tx, 2, 2, "view_user")

	perms, err := userRepo.GetAllPermissions(ctx, &entity.User{ID: 201, IsSuperuser: true})
	if err != nil {
		t.Fatalf("GetAllPermissions() error = %v", err)
	}
	want := []string{"c4admin.view_user", "c4auth.add_user"}
	if !reflect.DeepEqual(perms, want) {
		t.Fatalf("perms = %v, want %v", perms, want)
	}
}

func TestUserRepoGetAllPermissionsNormalUserUnion(t *testing.T) {
	ctx, tx, userRepo := newTestTx(t)
	insertUser(t, ctx, tx, 202, "carol", "sk-carol", false, true, nil)
	insertContentType(t, ctx, tx, 1, "c4auth", "user")
	insertContentType(t, ctx, tx, 2, "c4admin", "user")
	insertPermission(t, ctx, tx, 1, 1, "add_user")
	insertPermission(t, ctx, tx, 2, 1, "change_user")
	insertPermission(t, ctx, tx, 3, 2, "view_user")
	insertGroup(t, ctx, tx, 1, "staff")
	assignUserPermission(t, ctx, tx, 202, 1)
	assignUserPermission(t, ctx, tx, 202, 2)
	assignUserGroup(t, ctx, tx, 202, 1)
	assignGroupPermission(t, ctx, tx, 1, 2)
	assignGroupPermission(t, ctx, tx, 1, 3)

	perms, err := userRepo.GetAllPermissions(ctx, &entity.User{ID: 202, IsSuperuser: false})
	if err != nil {
		t.Fatalf("GetAllPermissions() error = %v", err)
	}
	want := []string{"c4admin.view_user", "c4auth.add_user", "c4auth.change_user"}
	if !reflect.DeepEqual(perms, want) {
		t.Fatalf("perms = %v, want %v", perms, want)
	}
}

func TestUserRepoGetAllPermissionsEmpty(t *testing.T) {
	ctx, tx, userRepo := newTestTx(t)
	insertUser(t, ctx, tx, 203, "dave", "sk-dave", false, true, nil)
	perms, err := userRepo.GetAllPermissions(ctx, &entity.User{ID: 203})
	if err != nil {
		t.Fatalf("GetAllPermissions() error = %v", err)
	}
	if len(perms) != 0 {
		t.Fatalf("perms = %v, want empty", perms)
	}
}

func TestUserRepoGetAllPermissionsNilUser(t *testing.T) {
	ctx, _, userRepo := newTestTx(t)
	_, err := userRepo.GetAllPermissions(ctx, nil)
	if !errors.Is(err, apperror.ErrInternal) {
		t.Fatalf("GetAllPermissions() error = %v, want Internal", err)
	}
}
