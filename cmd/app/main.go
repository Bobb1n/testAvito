package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	appconfig "testAvito/internal/config"
	"testAvito/internal/repository/postgres"
	httpserver "testAvito/internal/transport/http/server"
	"testAvito/internal/usecase/service"
	"testAvito/pkg/db"
	"testAvito/pkg/logger"

	"go.uber.org/zap"
)

func main() {
	cfg, err := appconfig.ParseConfigFromEnv()
	if err != nil {
		panic("Failed to parse config: " + err.Error())
	}

	appLogger, err := logger.NewLogger(cfg.Environment)
	if err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}
	defer func() {
		if err := appLogger.Sync(); err != nil {
			zap.L().Error("Failed to sync logger", zap.Error(err))
		}
	}()

	zap.L().Info("Starting server",
		zap.Int("port", cfg.Port),
		zap.String("environment", cfg.Environment),
	)

	database, err := db.New(cfg.DB)
	if err != nil {
		zap.L().Fatal("Failed to connect to database", zap.Error(err))
	}

	zap.L().Info("Database connection established")

	teamRepo := postgres.NewTeamRepository(database.Pool)
	userRepo := postgres.NewUserRepository(database.Pool)
	pullRequestRepo := postgres.NewPullRequestRepository(database.Pool)
	statsRepo := postgres.NewStatsRepository(database.Pool)

	teamService := service.NewTeamService(teamRepo, userRepo, pullRequestRepo)
	userService := service.NewUserService(userRepo, pullRequestRepo)
	pullRequestService := service.NewPullRequestService(pullRequestRepo, teamRepo, userRepo)
	statsService := service.NewStatsService(statsRepo)

	httpServer := httpserver.NewServer(cfg.Port, appLogger)

	if err := httpServer.RegisterHandlers(teamService, userService, pullRequestService, statsService); err != nil {
		zap.L().Fatal("Failed to register handlers", zap.Error(err))
	}

	go func() {
		if err := httpServer.Start(); err != nil {
			zap.L().Fatal("HTTP server error", zap.Error(err))
		}
	}()

	zap.L().Info("Server started successfully", zap.Int("port", cfg.Port))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	zap.L().Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Stop(ctx); err != nil {
		zap.L().Error("Error during server shutdown", zap.Error(err))
	}

	database.Close()

	zap.L().Info("Server stopped")
}
