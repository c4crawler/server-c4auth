package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
	httpserver "github.com/c4forge/server-c4auth/internal/transport/http"
)

type mockAuthService struct {
	fn     func(ctx context.Context, secretKey string) error
	called int
}

func (m *mockAuthService) VerifySecretKey(ctx context.Context, secretKey string) error {
	m.called++
	if m.fn == nil {
		return nil
	}
	return m.fn(ctx, secretKey)
}

func newTestRouter(svc AuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(httpserver.ErrorMiddleware())
	NewAuthHandler(svc).RegisterRoutes(engine)
	return engine
}

func validKey(totalLen int) string {
	return "sk-" + strings.Repeat("a", totalLen-3)
}

func TestVerifySecretKeySuccess(t *testing.T) {
	var gotKey string
	svc := &mockAuthService{fn: func(ctx context.Context, secretKey string) error {
		gotKey = secretKey
		return nil
	}}
	router := newTestRouter(svc)
	key := validKey(50)
	req := httptest.NewRequest(http.MethodGet, "/api/auth/verification", nil)
	req.Header.Set("Authorization", "Bearer "+key)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("body = %q, want empty", rec.Body.String())
	}
	if contentType := rec.Header().Get("Content-Type"); contentType != "" {
		t.Fatalf("Content-Type = %q, want empty", contentType)
	}
	if gotKey != key || svc.called != 1 {
		t.Fatalf("called = %d, key = %q", svc.called, gotKey)
	}
}

func TestVerifySecretKeyLengthBoundary(t *testing.T) {
	for _, totalLen := range []int{50, 128} {
		svc := &mockAuthService{}
		router := newTestRouter(svc)
		req := httptest.NewRequest(http.MethodGet, "/api/auth/verification", nil)
		req.Header.Set("Authorization", "Bearer "+validKey(totalLen))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("len=%d status = %d, want 200", totalLen, rec.Code)
		}
	}
}

func TestVerifySecretKeyUnauthorizedInput(t *testing.T) {
	cases := []struct {
		name   string
		header string
	}{
		{name: "missing_header"},
		{name: "not_bearer", header: "Basic " + validKey(50)},
		{name: "empty_key", header: "Bearer "},
		{name: "wrong_prefix", header: "Bearer " + strings.Repeat("a", 50)},
		{name: "too_short", header: "Bearer " + validKey(49)},
		{name: "too_long", header: "Bearer " + validKey(129)},
		{name: "contains_space", header: "Bearer " + validKey(50) + " extra"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockAuthService{}
			router := newTestRouter(svc)
			req := httptest.NewRequest(http.MethodGet, "/api/auth/verification", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", rec.Code)
			}
			var body httpserver.ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Status != "UnauthorizedError" || body.Message != "未认证" {
				t.Fatalf("body = %+v", body)
			}
			if svc.called != 0 {
				t.Fatalf("service called = %d, want 0", svc.called)
			}
		})
	}
}

func TestVerifySecretKeyServiceErrors(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantType   string
		wantMsg    string
	}{
		{
			name:       "forbidden",
			err:        apperror.NewForbiddenError("用户已禁用", ""),
			wantStatus: http.StatusForbidden,
			wantType:   "ForbiddenError",
			wantMsg:    "用户已禁用",
		},
		{
			name:       "dependency",
			err:        apperror.NewDependencyError("redis down"),
			wantStatus: http.StatusBadGateway,
			wantType:   "DependencyError",
			wantMsg:    "依赖服务暂不可用",
		},
		{
			name:       "unknown",
			err:        context.Canceled,
			wantStatus: http.StatusInternalServerError,
			wantType:   "InternalError",
			wantMsg:    "系统异常",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockAuthService{fn: func(context.Context, string) error {
				return tc.err
			}}
			router := newTestRouter(svc)
			req := httptest.NewRequest(http.MethodGet, "/api/auth/verification", nil)
			req.Header.Set("Authorization", "Bearer "+validKey(50))
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			var body httpserver.ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Status != tc.wantType || body.Message != tc.wantMsg {
				t.Fatalf("body = %+v, want %s/%s", body, tc.wantType, tc.wantMsg)
			}
		})
	}
}

func TestVerifySecretKeyOnlyGET(t *testing.T) {
	svc := &mockAuthService{}
	router := newTestRouter(svc)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/verification", nil)
	req.Header.Set("Authorization", "Bearer "+validKey(50))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if svc.called != 0 {
		t.Fatalf("service called = %d, want 0", svc.called)
	}
}
