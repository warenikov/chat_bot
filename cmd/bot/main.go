package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/warenikov/chat_bot/internal/bot"
	"github.com/warenikov/chat_bot/internal/config"
	"github.com/warenikov/chat_bot/internal/llm"
	"github.com/warenikov/chat_bot/internal/llm/deepseek"
	"github.com/warenikov/chat_bot/internal/repository/postgres"
	"github.com/warenikov/chat_bot/internal/service"
)

func main() {
	cfg, err := config.Load(os.Getenv("CONFIG_PATH"))
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	logger := newLogger(cfg.App.LogLevel)
	slog.SetDefault(logger)

	slog.Info("bot process starting")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Database pool.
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
	productRepo := postgres.NewProductRepository(pool)

	// LLM factory with DeepSeek adapter registered.
	llmFactory := llm.NewFactory()
	llmFactory.Register("deepseek", deepseek.New)

	// Services.
	userSvc := service.NewUserService(userRepo)
	chatSvc := service.NewChatService(dialogRepo, productRepo)

	// Bot manager.
	manager := bot.NewManager(tenantRepo, userSvc, chatSvc, llmFactory)

	if err := manager.StartAll(ctx); err != nil {
		slog.Error("failed to start bots", "err", err)
		os.Exit(1)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down bot")
	manager.StopAll()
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
