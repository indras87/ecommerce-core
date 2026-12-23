// Command seed mengisi data contoh. Aman dijalankan berulang.
package main

import (
	"context"
	"log/slog"
	"os"

	"ecommerce-core/backend/internal/db"
	"ecommerce-core/backend/internal/seed"
)

func main() {
	ctx := context.Background()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		slog.Error("DATABASE_URL belum diisi")
		os.Exit(1)
	}
	if err := db.Migrate(ctx, dsn); err != nil {
		slog.Error("migrasi gagal", "error", err)
		os.Exit(1)
	}
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		slog.Error("koneksi database gagal", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := seed.Run(ctx, pool); err != nil {
		slog.Error("seed gagal", "error", err)
		os.Exit(1)
	}
	slog.Info("seed selesai")
}
