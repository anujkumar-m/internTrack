package main

import (
	"log/slog"
	"os"

	"interntrack-backend/config"
	"interntrack-backend/internal/routes"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("Configuration error", "error", err)
		os.Exit(1)
	}

	db, err := config.ConnectDatabase(cfg)
	if err != nil {
		slog.Error("Database connection error", "error", err)
		os.Exit(1)
	}

	router := routes.SetupRouter(db, cfg)

	addr := ":" + cfg.AppPort
	slog.Info("Starting InternTrack API server", "addr", addr, "env", cfg.AppEnv)

	if err := router.Run(addr); err != nil {
		slog.Error("Server failed to start", "error", err)
		os.Exit(1)
	}
}
