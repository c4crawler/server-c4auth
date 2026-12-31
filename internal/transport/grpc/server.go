package grpcserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"

	googlegrpc "google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// Server 封装 gRPC 服务及其生命周期。
type Server struct {
	port         int
	logger       *slog.Logger
	grpcServer   *googlegrpc.Server
	healthServer *health.Server
	listener     net.Listener
	errCh        chan error
}

// NewServer 创建 gRPC 服务，装配拦截器与健康检查。
func NewServer(port int, logger *slog.Logger, register func(*googlegrpc.Server)) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	grpcServer := googlegrpc.NewServer(googlegrpc.ChainUnaryInterceptor(
		TraceIDInterceptor(),
		ErrorInterceptor(),
		LoggingInterceptor(logger),
		RecoveryInterceptor(logger),
	))
	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	if register != nil {
		register(grpcServer)
	}
	return &Server{
		port:         port,
		logger:       logger,
		grpcServer:   grpcServer,
		healthServer: healthServer,
	}
}

// Start 启动服务监听。
func (s *Server) Start() error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return fmt.Errorf("监听 gRPC 端口失败: %w", err)
	}
	s.listener = listener
	s.errCh = make(chan error, 1)
	go func() {
		defer close(s.errCh)
		err := s.grpcServer.Serve(listener)
		if err != nil && !errors.Is(err, googlegrpc.ErrServerStopped) {
			s.errCh <- err
			return
		}
		s.errCh <- nil
	}()
	return nil
}

// Addr 返回监听地址。
func (s *Server) Addr() string {
	if s.listener == nil {
		return ""
	}
	return s.listener.Addr().String()
}

// Err 返回服务运行结果通道。
func (s *Server) Err() <-chan error {
	return s.errCh
}

// Stop 优雅关闭服务，超时后强制停止。
func (s *Server) Stop(ctx context.Context) error {
	s.healthServer.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	done := make(chan struct{})
	go func() {
		s.grpcServer.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		s.grpcServer.Stop()
		return ctx.Err()
	}
}
