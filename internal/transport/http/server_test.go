package httpserver

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func startTestServer(t *testing.T, logger *slog.Logger, register func(*gin.Engine)) (*Server, string, func()) {
	t.Helper()
	srv := NewServer(0, logger, register)
	if err := srv.Start(); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	host, port, err := net.SplitHostPort(srv.Addr())
	if err != nil {
		t.Fatalf("SplitHostPort() error = %v", err)
	}
	if host == "" || host == "::" || host == "0.0.0.0" {
		host = "127.0.0.1"
	}
	baseURL := "http://" + net.JoinHostPort(host, port)
	var once sync.Once
	stop := func() {
		once.Do(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if err := srv.Stop(ctx); err != nil {
				t.Errorf("Stop() error = %v", err)
			}
			select {
			case err, ok := <-srv.Err():
				if ok && err != nil {
					t.Errorf("Serve() error = %v", err)
				}
			case <-time.After(3 * time.Second):
				t.Error("Serve() did not exit")
			}
		})
	}
	t.Cleanup(stop)
	return srv, baseURL, stop
}

func TestServerHealthAndGracefulStop(t *testing.T) {
	srv, baseURL, stop := startTestServer(t, nil, nil)
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(baseURL + "/health")
	if err != nil {
		t.Fatalf("GET /health error = %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("Body.Close() error = %v", err)
		}
	}()
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var body map[string]string
	if err := json.Unmarshal(bodyBytes, &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "OK" {
		t.Fatalf("body = %v", body)
	}
	if contentType := resp.Header.Get("Content-Type"); contentType != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", contentType)
	}

	addr := srv.Addr()
	stop()
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("port not released after stop: %v", err)
	}
	if err := listener.Close(); err != nil {
		t.Fatalf("listener.Close() error = %v", err)
	}
}
