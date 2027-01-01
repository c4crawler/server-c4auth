package postgres

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/c4forge/server-c4auth/internal/auth/entity"
	"github.com/c4forge/server-c4auth/internal/auth/repo"
	repoimpl "github.com/c4forge/server-c4auth/internal/auth/repo/impl"
	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

const (
	userColumns = `id, uid::text AS uid, secret_key, username, password, first_name, last_name,
		email, is_superuser, is_staff, is_active, date_joined, last_login`

	getUserByIDQuery        = `SELECT ` + userColumns + ` FROM c4auth_user WHERE id = $1`
	getUserBySecretKeyQuery = `SELECT ` + userColumns + ` FROM c4auth_user WHERE secret_key = $1`
	getAllPermissionsQuery  = `SELECT DISTINCT p.codename, ct.app_label
		FROM auth_permission p
		JOIN django_content_type ct ON ct.id = p.content_type_id`
	getUserDirectPermissionsQuery = `SELECT DISTINCT p.codename, ct.app_label
		FROM c4auth_user_user_permissions up
		JOIN auth_permission p ON p.id = up.permission_id
		JOIN django_content_type ct ON ct.id = p.content_type_id
		WHERE up.user_id = $1`
	getUserGroupPermissionsQuery = `SELECT DISTINCT p.codename, ct.app_label
		FROM c4auth_user_groups ug
		JOIN auth_group_permissions gp ON gp.group_id = ug.group_id
		JOIN auth_permission p ON p.id = gp.permission_id
		JOIN django_content_type ct ON ct.id = p.content_type_id
		WHERE ug.user_id = $1`
)

// UserRepo 基于 SQL 的用户数据访问实现。
type UserRepo struct {
	db sqlx.ExtContext
}

var _ repo.UserRepo = (*UserRepo)(nil)

// NewUserRepo 创建用户数据访问实现。
func NewUserRepo(db sqlx.ExtContext) *UserRepo {
	return &UserRepo{db: db}
}

type userRow struct {
	ID          int64        `db:"id"`
	UID         string       `db:"uid"`
	SecretKey   string       `db:"secret_key"`
	Username    string       `db:"username"`
	Password    string       `db:"password"`
	FirstName   string       `db:"first_name"`
	LastName    string       `db:"last_name"`
	Email       string       `db:"email"`
	IsSuperuser bool         `db:"is_superuser"`
	IsStaff     bool         `db:"is_staff"`
	IsActive    bool         `db:"is_active"`
	DateJoined  time.Time    `db:"date_joined"`
	LastLogin   sql.NullTime `db:"last_login"`
}

func (r userRow) toEntity() *entity.User {
	user := &entity.User{
		ID:          r.ID,
		UID:         r.UID,
		SecretKey:   r.SecretKey,
		Username:    r.Username,
		Password:    r.Password,
		FirstName:   r.FirstName,
		LastName:    r.LastName,
		Email:       r.Email,
		IsSuperuser: r.IsSuperuser,
		IsStaff:     r.IsStaff,
		IsActive:    r.IsActive,
		DateJoined:  r.DateJoined,
	}
	if r.LastLogin.Valid {
		lastLogin := r.LastLogin.Time
		user.LastLogin = &lastLogin
	}
	return user
}

// GetByID 按用户标识查询用户。
func (r *UserRepo) GetByID(ctx context.Context, userID int64) (*entity.User, error) {
	var row userRow
	if err := sqlx.GetContext(ctx, r.db, &row, getUserByIDQuery, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.NewNotFoundError("用户不存在", "")
		}
		return nil, repoimpl.WrapDependencyError(err)
	}
	return row.toEntity(), nil
}

// GetBySecretKey 按密钥查询用户。
func (r *UserRepo) GetBySecretKey(ctx context.Context, secretKey string) (*entity.User, error) {
	var row userRow
	if err := sqlx.GetContext(ctx, r.db, &row, getUserBySecretKeyQuery, secretKey); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.NewNotFoundError("用户不存在", "")
		}
		return nil, repoimpl.WrapDependencyError(err)
	}
	return row.toEntity(), nil
}

type permissionRow struct {
	Codename string `db:"codename"`
	AppLabel string `db:"app_label"`
}

// GetAllPermissions 查询用户拥有的全部权限。
func (r *UserRepo) GetAllPermissions(ctx context.Context, user *entity.User) ([]string, error) {
	if user == nil {
		return nil, apperror.NewInternalError("查询权限时用户为空")
	}
	if user.IsSuperuser {
		return r.queryPermissions(ctx, getAllPermissionsQuery)
	}
	directPerms, err := r.queryPermissions(ctx, getUserDirectPermissionsQuery, user.ID)
	if err != nil {
		return nil, err
	}
	groupPerms, err := r.queryPermissions(ctx, getUserGroupPermissionsQuery, user.ID)
	if err != nil {
		return nil, err
	}
	permissionSet := make(map[string]struct{}, len(directPerms)+len(groupPerms))
	for _, permission := range directPerms {
		permissionSet[permission] = struct{}{}
	}
	for _, permission := range groupPerms {
		permissionSet[permission] = struct{}{}
	}
	permissions := make([]string, 0, len(permissionSet))
	for permission := range permissionSet {
		permissions = append(permissions, permission)
	}
	sort.Strings(permissions)
	return permissions, nil
}

func (r *UserRepo) queryPermissions(ctx context.Context, query string, args ...any) ([]string, error) {
	rows := make([]permissionRow, 0)
	if err := sqlx.SelectContext(ctx, r.db, &rows, query, args...); err != nil {
		return nil, repoimpl.WrapDependencyError(err)
	}
	permissions := make([]string, 0, len(rows))
	for _, row := range rows {
		permissions = append(permissions, permissionName(row.AppLabel, row.Codename))
	}
	sort.Strings(permissions)
	return permissions, nil
}

func permissionName(appLabel, codename string) string {
	return appLabel + entity.PermissionSeparator + codename
}
