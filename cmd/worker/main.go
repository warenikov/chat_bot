package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/warenikov/chat_bot/internal/config"
	"github.com/warenikov/chat_bot/internal/llm"
	"github.com/warenikov/chat_bot/internal/llm/deepseek"
	"github.com/warenikov/chat_bot/internal/repository/postgres"
	"github.com/warenikov/chat_bot/internal/service"
	"github.com/warenikov/chat_bot/internal/worker"
)

func main() {
	cfg, err := config.Load(os.Getenv("CONFIG_PATH"))
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	logger := newLogger(cfg.App.LogLevel)
	slog.SetDefault(logger)

	slog.Info("worker process starting")

	ctx := context.Background()

	pool, err := postgres.NewPool(ctx, cfg.Postgres)
	if err != nil {
		slog.Error("failed to connect to postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Repositories.
	tenantRepo := postgres.NewTenantRepository(pool)
	userRepo := postgres.NewUserRepository(pool)
	dialogRepo := postgres.NewDialogRepository(pool)

	// LLM factory.
	llmFactory := llm.NewFactory()
	llmFactory.Register("deepseek", deepseek.New)

	// Services.
	userSvc := service.NewUserService(userRepo)

	// Workers.
	tasteWorker := worker.NewTasteProfileWorker(tenantRepo, userRepo, dialogRepo, llmFactory, 10)
	feedbackWorker := worker.NewFeedbackWorker(tenantRepo, userRepo, userSvc)

	scheduler := worker.NewScheduler()

	if err := scheduler.AddJob(cfg.Worker.TasteProfileCron, "taste_profile", tasteWorker.Run); err != nil {
		slog.Error("failed to register taste_profile job", "err", err)
		os.Exit(1)
	}

	if err := scheduler.AddJob(cfg.Worker.FeedbackCheckCron, "feedback", feedbackWorker.Run); err != nil {
		slog.Error("failed to register feedback job", "err", err)
		os.Exit(1)
	}

	scheduler.Start()
	slog.Info("worker scheduler started")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down worker")
	scheduler.Stop()
}

func newLogger(level string) *slog.Logger {
	var l slog.Level
	switch level {
	case "debug":
		l = slog.LevelDebug
	case "warn":
		l = slog.LevelWarn
	case "error":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: l}))
}
