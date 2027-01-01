// Package handler 实现 auth 模块的 HTTP 接口。
package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

const (
	verificationPath    = "/api/auth/verification"
	authorizationPrefix = "Bearer "
	secretKeyPrefix     = "sk-"
	minSecretKeyLen     = 50
	maxSecretKeyLen     = 128
)

// AuthService 鉴权业务服务接口。
type AuthService interface {
	VerifySecretKey(ctx context.Context, secretKey string) error
}

// AuthHandler auth HTTP 接口处理器。
type AuthHandler struct {
	authService AuthService
}

// NewAuthHandler 创建 auth HTTP 接口处理器。
func NewAuthHandler(authService AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// RegisterRoutes 注册 auth HTTP 路由。
func (h *AuthHandler) RegisterRoutes(engine *gin.Engine) {
	engine.GET(verificationPath, h.VerifySecretKey)
}

// VerifySecretKey 校验请求头中的密钥。
func (h *AuthHandler) VerifySecretKey(c *gin.Context) {
	secretKey, ok := parseAuthorization(c.GetHeader("Authorization"))
	if !ok || !isValidSecretKey(secretKey) {
		if ginErr := c.Error(apperror.NewUnauthorizedError("未认证", "请求头或密钥格式不合法")); ginErr != nil {
			return
		}
		return
	}
	if err := h.authService.VerifySecretKey(c.Request.Context(), secretKey); err != nil {
		if ginErr := c.Error(err); ginErr != nil {
			return
		}
		return
	}
	c.Status(http.StatusOK)
}

func parseAuthorization(header string) (string, bool) {
	if !strings.HasPrefix(header, authorizationPrefix) {
		return "", false
	}
	secretKey := strings.TrimPrefix(header, authorizationPrefix)
	if secretKey == "" || strings.ContainsAny(secretKey, " \t\r\n") {
		return "", false
	}
	return secretKey, true
}

func isValidSecretKey(secretKey string) bool {
	if !strings.HasPrefix(secretKey, secretKeyPrefix) {
		return false
	}
	return len(secretKey) >= minSecretKeyLen && len(secretKey) <= maxSecretKeyLen
}
