package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/c4forge/server-c4auth/internal/auth/handler"
	"github.com/c4forge/server-c4auth/internal/auth/repo"
	"github.com/c4forge/server-c4auth/internal/auth/service"
	apperror "github.com/c4forge/server-c4auth/internal/platform/error"
)

type fakeCacheRepo struct {
	users map[string]fakeUserState
}

type fakeUserState struct {
	id       int64
	isActive bool
}

var _ repo.SecretKeyCacheRepo = (*fakeCacheRepo)(nil)

func (r *fakeCacheRepo) GetUserInfo(ctx context.Context, secretKey string) (int64, bool, error) {
	user, ok := r.users[secretKey]
	if !ok {
		return 0, false, apperror.NewNotFoundError("缓存中不存在该密钥", "")
	}
	return user.id, user.isActive, nil
}

func (r *fakeCacheRepo) SetUserInfoAndPerms(ctx context.Context, secretKey string, userID int64, isActive bool, perms []string) error {
	return nil
}

func doHTTPRequest(t *testing.T, client *http.Client, method, url, authorization, traceID string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	if traceID != "" {
		req.Header.Set(TraceIDHeader, traceID)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	t.Cleanup(func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("Body.Close() error = %v", err)
		}
	})
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	return resp, body
}

func TestAuthHTTPIntegration(t *testing.T) {
	validKey := "sk-" + strings.Repeat("a", 47)
	disabledKey := "sk-" + strings.Repeat("b", 47)
	cacheRepo := &fakeCacheRepo{users: map[string]fakeUserState{
		validKey:    {id: 1, isActive: true},
		disabledKey: {id: 2, isActive: false},
	}}
	authService := service.NewAuthService(nil, cacheRepo)
	authHandler := handler.NewAuthHandler(authService)
	var buf bytes.Buffer
	logger := newBufferLogger(&buf)
	_, baseURL, _ := startTestServer(t, logger, func(engine *gin.Engine) {
		authHandler.RegisterRoutes(engine)
	})
	client := &http.Client{Timeout: 3 * time.Second}

	resp, body := doHTTPRequest(t, client, http.MethodGet, baseURL+"/health", "", "")
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"status":"OK"`) {
		t.Fatalf("health response = %d, %s", resp.StatusCode, string(body))
	}

	resp, body = doHTTPRequest(t, client, http.MethodGet, baseURL+"/api/auth/verification", "Bearer "+validKey, "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("verification status = %d, body = %s", resp.StatusCode, string(body))
	}
	if len(body) != 0 {
		t.Fatalf("verification body = %q, want empty", string(body))
	}
	if contentType := resp.Header.Get("Content-Type"); contentType != "" {
		t.Fatalf("Content-Type = %q, want empty", contentType)
	}
	traceID := resp.Header.Get(TraceIDHeader)
	if !isValidTraceID(traceID) {
		t.Fatalf("response trace-id invalid: %q", traceID)
	}

	reusedTraceID := "0123456789abcdef0123456789abcdef"
	resp, body = doHTTPRequest(t, client, http.MethodGet, baseURL+"/api/auth/verification", "Bearer "+validKey, reusedTraceID)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("verification status = %d, body = %s", resp.StatusCode, string(body))
	}
	if got := resp.Header.Get(TraceIDHeader); got != reusedTraceID {
		t.Fatalf("response trace-id = %q, want %q", got, reusedTraceID)
	}

	resp, body = doHTTPRequest(t, client, http.MethodGet, baseURL+"/api/auth/verification", "Bearer "+disabledKey, "")
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("disabled status = %d, body = %s", resp.StatusCode, string(body))
	}
	var errorBody ErrorResponse
	if err := json.Unmarshal(body, &errorBody); err != nil {
		t.Fatalf("decode disabled response: %v", err)
	}
	if errorBody.Status != "ForbiddenError" || errorBody.Message != "用户已禁用" {
		t.Fatalf("disabled body = %+v", errorBody)
	}

	resp, body = doHTTPRequest(t, client, http.MethodGet, baseURL+"/api/auth/verification", "", "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing header status = %d, body = %s", resp.StatusCode, string(body))
	}
	if err := json.Unmarshal(body, &errorBody); err != nil {
		t.Fatalf("decode unauthorized response: %v", err)
	}
	if errorBody.Status != "UnauthorizedError" || errorBody.Message != "未认证" {
		t.Fatalf("missing header body = %+v", errorBody)
	}

	logOutput := buf.String()
	for _, want := range []string{"msg=http", "trace_id=" + reusedTraceID, "method=GET", "path=/api/auth/verification", "status=200", "protocol=HTTP/1.1", "duration="} {
		if !strings.Contains(logOutput, want) {
			t.Fatalf("log output missing %q: %s", want, logOutput)
		}
	}
	for _, forbidden := range []string{validKey, disabledKey, "Bearer", "Authorization"} {
		if strings.Contains(logOutput, forbidden) {
			t.Fatalf("log output leaks %q: %s", forbidden, logOutput)
		}
	}
}
