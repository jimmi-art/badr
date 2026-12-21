// Package cmd holds one file per CLI command.
package cmd

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"badr/boot"
	"badr/internal/adapters/config"
	database "badr/internal/adapters/out/postgres"
)

// RunAPI starts the HTTP server and shuts it down gracefully on SIGINT/SIGTERM.
func RunAPI() {
	cfg, err := config.NewAPIConfig()
	if err != nil {
		slog.Error("failed to load API config", "error", err)
		os.Exit(1)
	}

	dbCfg, err := config.NewDatabaseConfig()
	if err != nil {
		slog.Error("failed to load database config", "error", err)
		os.Exit(1)
	}
	db, err := database.NewDatabase(dbCfg)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}

	app := boot.APIBoot(db)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		slog.Info("shutting down API server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := app.ShutdownWithContext(shutdownCtx); err != nil {
			slog.Error("error shutting down API server", "error", err)
		}
	}()

	addr := ":" + cfg.Port
	slog.Info("Badr listening", "addr", addr)
	if err := app.Listen(addr); err != nil {
		slog.Error("failed to start API server", "error", err)
		os.Exit(1)
	}
}
