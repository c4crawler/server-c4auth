// Package httpserver 实现 HTTP 传输层服务、中间件与错误转换。
package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Server 封装 HTTP 服务及其生命周期。
type Server struct {
	port       int
	logger     *slog.Logger
	engine     *gin.Engine
	httpServer *http.Server
	listener   net.Listener
	errCh      chan error
}

// NewServer 创建 HTTP 服务，装配中间件与健康检查。
func NewServer(port int, logger *slog.Logger, register func(*gin.Engine)) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	gin.SetMode(gin.ReleaseMode)
	engine := gin.New()
	engine.Use(
		TraceIDMiddleware(),
		LoggingMiddleware(logger),
		RecoveryMiddleware(logger),
		ErrorMiddleware(),
	)
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "OK"})
	})
	if register != nil {
		register(engine)
	}
	return &Server{
		port:   port,
		logger: logger,
		engine: engine,
	}
}

// Start 启动服务监听。
func (s *Server) Start() error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return fmt.Errorf("监听 HTTP 端口失败: %w", err)
	}
	s.listener = listener
	s.httpServer = &http.Server{Handler: s.engine}
	s.errCh = make(chan error, 1)
	go func() {
		defer close(s.errCh)
		err := s.httpServer.Serve(listener)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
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

// Stop 优雅关闭服务，超时后强制关闭。
func (s *Server) Stop(ctx context.Context) error {
	if s.httpServer == nil {
		return nil
	}
	if err := s.httpServer.Shutdown(ctx); err != nil {
		if closeErr := s.httpServer.Close(); closeErr != nil {
			return errors.Join(err, closeErr)
		}
		return err
	}
	return nil
}
