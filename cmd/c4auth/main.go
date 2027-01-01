package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	googlegrpc "google.golang.org/grpc"

	authpb "github.com/c4forge/server-c4auth/proto/auth"

	"github.com/c4forge/server-c4auth/internal/auth/handler"
	"github.com/c4forge/server-c4auth/internal/auth/repo/impl/postgres"
	"github.com/c4forge/server-c4auth/internal/auth/repo/impl/redis"
	"github.com/c4forge/server-c4auth/internal/auth/server"
	"github.com/c4forge/server-c4auth/internal/auth/service"
	"github.com/c4forge/server-c4auth/internal/platform/config"
	"github.com/c4forge/server-c4auth/internal/platform/logging"
	grpcserver "github.com/c4forge/server-c4auth/internal/transport/grpc"
	httpserver "github.com/c4forge/server-c4auth/internal/transport/http"
)

func main() {
	if err := run(); err != nil {
		slog.Error("服务退出", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger, err := logging.New(cfg.Logging.Level, cfg.Logging.Format, os.Stdout)
	if err != nil {
		return err
	}
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := postgres.NewPostgresDB(ctx, cfg.PostgreSQL)
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("关闭 PostgreSQL 连接失败", "err", err)
		}
	}()

	redisClient, err := redis.NewRedisClient(ctx, cfg.Redis)
	if err != nil {
		return err
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			logger.Error("关闭 Redis 连接失败", "err", err)
		}
	}()

	userRepo := postgres.NewUserRepo(db)
	cacheRepo := redis.NewSecretKeyCacheRepo(redisClient)
	userService := service.NewUserService(userRepo)
	authService := service.NewAuthService(userRepo, cacheRepo)
	authServer := server.NewAuthServer(authService, userService)
	grpcServer := grpcserver.NewServer(cfg.GRPC.Port, logger, func(s *googlegrpc.Server) {
		authpb.RegisterAuthServer(s, authServer)
	})
	authHandler := handler.NewAuthHandler(authService)
	httpServer := httpserver.NewServer(cfg.HTTP.Port, logger, func(engine *gin.Engine) {
		authHandler.RegisterRoutes(engine)
	})

	if err := grpcServer.Start(); err != nil {
		return err
	}
	if err := httpServer.Start(); err != nil {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if stopErr := grpcServer.Stop(shutdownCtx); stopErr != nil {
			return errors.Join(err, stopErr)
		}
		return err
	}
	logger.Info("gRPC 服务已启动", "addr", grpcServer.Addr())
	logger.Info("HTTP 服务已启动", "addr", httpServer.Addr())

	stopServers := func() error {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		grpcErr := grpcServer.Stop(shutdownCtx)
		httpErr := httpServer.Stop(shutdownCtx)
		return errors.Join(grpcErr, httpErr)
	}

	select {
	case <-ctx.Done():
		logger.Info("收到退出信号，开始优雅关闭")
		return stopServers()
	case err := <-grpcServer.Err():
		if err != nil {
			logger.Error("gRPC 服务异常退出", "err", err)
		}
		return errors.Join(err, stopServers())
	case err := <-httpServer.Err():
		if err != nil {
			logger.Error("HTTP 服务异常退出", "err", err)
		}
		return errors.Join(err, stopServers())
	}
}
