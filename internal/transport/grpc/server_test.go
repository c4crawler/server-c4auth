package grpcserver

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	googlegrpc "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
)

func startTestServer(t *testing.T, register func(*googlegrpc.Server)) (*Server, func()) {
	t.Helper()
	srv := NewServer(0, nil, register)
	if err := srv.Start(); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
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
	return srv, stop
}

func dialTestServer(t *testing.T, addr string) *googlegrpc.ClientConn {
	t.Helper()
	conn, err := googlegrpc.NewClient(addr, googlegrpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Errorf("Conn.Close() error = %v", err)
		}
	})
	return conn
}

func TestServerHealthAndGracefulStop(t *testing.T) {
	srv, stop := startTestServer(t, nil)
	addr := srv.Addr()
	conn := dialTestServer(t, addr)
	client := healthpb.NewHealthClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	reply, err := client.Check(ctx, &healthpb.HealthCheckRequest{})
	if err != nil {
		t.Fatalf("Health.Check() error = %v", err)
	}
	if reply.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		t.Fatalf("health status = %s", reply.GetStatus())
	}

	stop()

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("port not released after stop: %v", err)
	}
	if err := listener.Close(); err != nil {
		t.Fatalf("listener.Close() error = %v", err)
	}
}

func TestTraceIDReuse(t *testing.T) {
	srv, _ := startTestServer(t, nil)
	conn := dialTestServer(t, srv.Addr())
	client := healthpb.NewHealthClient(conn)
	want := "0123456789abcdef0123456789abcdef"
	ctx := metadata.AppendToOutgoingContext(context.Background(), TraceIDKey, want)
	var header metadata.MD
	_, err := client.Check(ctx, &healthpb.HealthCheckRequest{}, googlegrpc.Header(&header))
	if err != nil {
		t.Fatalf("Health.Check() error = %v", err)
	}
	values := header.Get(TraceIDKey)
	if len(values) != 1 || values[0] != want {
		t.Fatalf("response trace-id = %v, want %s", values, want)
	}
}

func TestTraceIDGenerateWhenMissingOrInvalid(t *testing.T) {
	srv, _ := startTestServer(t, nil)
	conn := dialTestServer(t, srv.Addr())
	client := healthpb.NewHealthClient(conn)
	cases := []struct {
		name    string
		ctx     context.Context
		invalid string
	}{
		{name: "missing", ctx: context.Background()},
		{name: "invalid_short", ctx: metadata.AppendToOutgoingContext(context.Background(), TraceIDKey, "abc"), invalid: "abc"},
		{name: "invalid_chars", ctx: metadata.AppendToOutgoingContext(context.Background(), TraceIDKey, "ZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZ"), invalid: "ZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZ"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var header metadata.MD
			_, err := client.Check(tc.ctx, &healthpb.HealthCheckRequest{}, googlegrpc.Header(&header))
			if err != nil {
				t.Fatalf("Health.Check() error = %v", err)
			}
			values := header.Get(TraceIDKey)
			if len(values) != 1 {
				t.Fatalf("response trace-id count = %d, want 1", len(values))
			}
			if !isValidTraceID(values[0]) {
				t.Fatalf("generated trace-id invalid: %q", values[0])
			}
			if tc.invalid != "" && values[0] == tc.invalid {
				t.Fatalf("response trace-id reused invalid value: %q", values[0])
			}
		})
	}
}

func TestTraceIDContext(t *testing.T) {
	if got := TraceIDFromContext(context.Background()); got != "" {
		t.Fatalf("empty context trace-id = %q", got)
	}
	if got := TraceIDFromContext(context.WithValue(context.Background(), traceIDContextKey{}, "abc")); got != "abc" {
		t.Fatalf("context trace-id = %q", got)
	}
}
