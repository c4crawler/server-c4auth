package httpserver

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func newBufferLogger(buf *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

func TestLoggingMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	logger := newBufferLogger(&buf)
	engine := gin.New()
	engine.Use(TraceIDMiddleware(), LoggingMiddleware(logger))
	engine.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	secretKey := "sk-" + strings.Repeat("a", 47)
	traceID := "0123456789abcdef0123456789abcdef"
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+secretKey)
	req.Header.Set(TraceIDHeader, traceID)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	output := buf.String()
	for _, want := range []string{
		"msg=http",
		"trace_id=" + traceID,
		"duration=",
		"protocol=HTTP/1.1",
		"method=GET",
		"path=/test",
		"status=200",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("log output missing %q: %s", want, output)
		}
	}
	for _, forbidden := range []string{secretKey, "Bearer", "Authorization"} {
		if strings.Contains(output, forbidden) {
			t.Fatalf("log output leaks %q: %s", forbidden, output)
		}
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	logger := newBufferLogger(&buf)
	engine := gin.New()
	engine.Use(TraceIDMiddleware(), LoggingMiddleware(logger), RecoveryMiddleware(logger))
	engine.GET("/panic", func(c *gin.Context) {
		panic("boom")
	})
	engine.GET("/ok", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	req.Header.Set(TraceIDHeader, "0123456789abcdef0123456789abcdef")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	var body ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Status != "InternalError" || body.Message != "系统异常" {
		t.Fatalf("body = %+v", body)
	}
	output := buf.String()
	for _, want := range []string{"http panic recovered", "panic=boom", "stack=", "trace_id=0123456789abcdef0123456789abcdef"} {
		if !strings.Contains(output, want) {
			t.Fatalf("log output missing %q: %s", want, output)
		}
	}

	okReq := httptest.NewRequest(http.MethodGet, "/ok", nil)
	okRec := httptest.NewRecorder()
	engine.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("service unavailable after panic: status = %d", okRec.Code)
	}
}
