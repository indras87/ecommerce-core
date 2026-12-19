package main

import (
	"log/slog"
	"os"

	"ecommerce-core/backend/internal/config"
)

func main() {
	if _, err := config.Load(); err != nil {
		slog.Error("config tidak valid", "error", err)
		os.Exit(1)
	}
	slog.Info("config loaded")
}
