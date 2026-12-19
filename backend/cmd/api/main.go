// Command api adalah satu-satunya tempat wiring: config, pool, provider, router, dan shutdown.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ecommerce-core/backend/internal/auth"
	"ecommerce-core/backend/internal/config"
	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/httpapi"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api berhenti dengan error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Subcommand migrate hanya butuh DATABASE_URL, jadi dicek sebelum config.Load.
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		url := os.Getenv("DATABASE_URL")
		if url == "" {
			return errors.New("DATABASE_URL belum diisi")
		}
		if err := db.Migrate(ctx, url); err != nil {
			return err
		}
		slog.Info("migrasi selesai")
		return nil
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := db.Migrate(ctx, cfg.DatabaseURL); err != nil {
		return err
	}
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	verifier := auth.NewClerkVerifier(cfg.ClerkSecretKey, cfg.CORSAllowedOrigins)

	// WIRING: provider dipilih di sini

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpapi.NewRouter(httpapi.Deps{Pool: pool, CORSOrigins: cfg.CORSAllowedOrigins, Verifier: verifier, LowStockThreshold: cfg.LowStockThreshold}),
		ReadHeaderTimeout: 10 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		slog.Info("api berjalan", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutdown dimulai")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
