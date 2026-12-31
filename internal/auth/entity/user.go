// Package entity 定义 auth 模块的业务实体与常量。
package entity

import "time"

// 权限格式与鉴权原因常量。
const (
	PermissionSeparator = "."

	ReasonUserNotFound     = "USER_NOT_FOUND"
	ReasonUserDisabled     = "USER_DISABLED"
	ReasonPermissionDenied = "PERMISSION_DENIED"
)

// User 用户实体。
type User struct {
	ID          int64
	UID         string
	SecretKey   string
	Username    string
	Password    string
	FirstName   string
	LastName    string
	Email       string
	IsSuperuser bool
	IsStaff     bool
	IsActive    bool
	DateJoined  time.Time
	LastLogin   *time.Time
}
