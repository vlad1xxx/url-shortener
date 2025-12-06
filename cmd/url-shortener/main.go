package main

import (
	"context"
	"log"
	"log/slog"
	"os"
	"url-shortener/internal/config"
	"url-shortener/internal/lib/logger/sl"
	"url-shortener/internal/storage/postgres"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	ctx := context.Background()
	envPath := config.ParseCfgPath()
	cfg, err := config.Load(envPath)
	if err != nil {
		log.Fatal(err)
	}

	logger := setupLogger(cfg.Env)

	logger.Info("hi")

	storage, err := postgres.New(ctx, cfg.StoragePath)
	if err != nil {
		logger.Error("failed to init storage", sl.Err(err))
		os.Exit(1)
	}

	id, err := storage.SaveURL(ctx, "https://google.com", "google")
	if err != nil {
		logger.Error("failed to save url", sl.Err(err))
		os.Exit(1)
	}

	logger.Info("saved url", slog.Int64("id", id))

	id, err = storage.SaveURL(ctx, "https://google.com", "google")
	if err != nil {
		logger.Error("failed to save url", sl.Err(err))
		os.Exit(1)
	}

	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)

	// middleware

	// TODO: init router
	// TODO: run server
}

func setupLogger(env string) *slog.Logger {
	switch env {
	case envLocal:
		return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envDev:
		return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envProd:
		return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	default:
		return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}
}
