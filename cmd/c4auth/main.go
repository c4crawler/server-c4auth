package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	googlegrpc "google.golang.org/grpc"

	authpb "github.com/c4forge/server-c4auth/proto/auth"

	"github.com/c4forge/server-c4auth/internal/auth/repo/impl"
	"github.com/c4forge/server-c4auth/internal/auth/server"
	"github.com/c4forge/server-c4auth/internal/auth/service"
	"github.com/c4forge/server-c4auth/internal/platform/config"
	"github.com/c4forge/server-c4auth/internal/platform/logging"
	grpcserver "github.com/c4forge/server-c4auth/internal/transport/grpc"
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

	db, err := impl.NewPostgresDB(ctx, cfg.PostgreSQL)
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("关闭 PostgreSQL 连接失败", "err", err)
		}
	}()

	redisClient, err := impl.NewRedisClient(ctx, cfg.Redis)
	if err != nil {
		return err
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			logger.Error("关闭 Redis 连接失败", "err", err)
		}
	}()

	userRepo := impl.NewUserRepo(db)
	cacheRepo := impl.NewSecretKeyCacheRepo(redisClient)
	userService := service.NewUserService(userRepo)
	authService := service.NewAuthService(userRepo, cacheRepo)
	authServer := server.NewAuthServer(authService, userService)
	grpcServer := grpcserver.NewServer(cfg.GRPC.Port, logger, func(s *googlegrpc.Server) {
		authpb.RegisterAuthServer(s, authServer)
	})
	if err := grpcServer.Start(); err != nil {
		return err
	}
	logger.Info("gRPC 服务已启动", "addr", grpcServer.Addr())

	select {
	case <-ctx.Done():
		logger.Info("收到退出信号，开始优雅关闭")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := grpcServer.Stop(shutdownCtx); err != nil {
			return err
		}
		return nil
	case err := <-grpcServer.Err():
		return err
	}
}
