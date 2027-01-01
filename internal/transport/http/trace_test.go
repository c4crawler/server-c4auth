package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestTraceIDMiddlewareReuse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(TraceIDMiddleware())
	engine.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, TraceIDFromContext(c.Request.Context()))
	})
	want := "0123456789abcdef0123456789abcdef"
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(TraceIDHeader, want)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if got := rec.Header().Get(TraceIDHeader); got != want {
		t.Fatalf("response trace-id = %q, want %q", got, want)
	}
	if rec.Body.String() != want {
		t.Fatalf("context trace-id = %q, want %q", rec.Body.String(), want)
	}
}

func TestTraceIDMiddlewareGenerate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(TraceIDMiddleware())
	engine.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	cases := []struct {
		name  string
		value string
	}{
		{name: "missing"},
		{name: "short", value: "abc"},
		{name: "uppercase", value: strings.Repeat("A", 32)},
		{name: "invalid_chars", value: strings.Repeat("z", 32)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			if tc.value != "" {
				req.Header.Set(TraceIDHeader, tc.value)
			}
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			got := rec.Header().Get(TraceIDHeader)
			if !isValidTraceID(got) {
				t.Fatalf("generated trace-id invalid: %q", got)
			}
			if tc.value != "" && got == tc.value {
				t.Fatalf("trace-id reused invalid value: %q", got)
			}
		})
	}
}

func TestTraceIDFromEmptyContext(t *testing.T) {
	if got := TraceIDFromContext(context.Background()); got != "" {
		t.Fatalf("trace-id = %q, want empty", got)
	}
}
